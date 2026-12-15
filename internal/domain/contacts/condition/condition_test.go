package condition_test

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// validate compiles a condition for the Acme Workspace.
func validate(t *testing.T, env *testhelper.TestEnv, def string) error {
	t.Helper()
	_, err := condition.New(time.Now).Compile(t.Context(), env.DB.Scoped(fixtures.AcmeID), testhelper.SegmentCondition(t, def))
	return err
}

// emailsIn returns, in email order, the emails of the Workspace's Contacts matching g.
func emailsIn(t *testing.T, env *testhelper.TestEnv, ws int64, g conditiontree.Segment) []string {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(ws)
	p, err := condition.New(time.Now).Compile(ctx, s, g)
	require.NoError(t, err)
	emails, err := s.Contact().Query().Where(p).Order(contact.ByEmail()).Select(contact.FieldEmail).Strings(ctx)
	require.NoError(t, err)
	return emails
}

func TestCompileEvaluatesAgainstContacts(t *testing.T) {
	env := testhelper.Setup(t)
	const ann, bob, cara = fixtures.MassiveAnnEmail, fixtures.MassiveBobEmail, fixtures.MassiveCaraEmail
	match := func(g conditiontree.Group) []string {
		return emailsIn(t, env, fixtures.MassiveID, conditiontree.Segment{Group: g})
	}

	// Empty group matches everyone.
	assert.Equal(t, []string{ann, bob, cara}, match(groupOf(conditiontree.And, false)))

	// plan = pro -> Ann + Cara
	assert.Equal(t, []string{ann, cara}, match(opsGroup(customField("plan", text("eq", "pro")))))

	// and: first_name=Ann AND plan=pro -> just Ann
	assert.Equal(t, []string{ann}, match(opsGroup(attribute("first_name", text("eq", "Ann")), customField("plan", text("eq", "pro")))))

	// or: first_name=Ann OR first_name=Bob
	assert.Equal(t, []string{ann, bob}, match(groupOf(conditiontree.Or, false,
		attribute("first_name", text("eq", "Ann")), attribute("first_name", text("eq", "Bob")))))

	// plan is set -> all have it
	assert.Equal(t, []string{ann, bob, cara}, match(opsGroup(customField("plan", presence("set")))))

	// not: NOT(plan=pro) -> only Bob (free)
	assert.Equal(t, []string{bob}, match(groupOf(conditiontree.And, true, customField("plan", text("eq", "pro")))))
}

// Massive's Events: Ann did page_view 2, 3 and 20 days ago and purchase 40 days ago; one
// page_view is anonymous; Bob opened an email once by hand and twice by software, Cara twice by hand.
func TestEventConditions(t *testing.T) {
	env := testhelper.Setup(t)
	const ann, bob, cara = fixtures.MassiveAnnEmail, fixtures.MassiveBobEmail, fixtures.MassiveCaraEmail

	for name, tc := range map[string]struct {
		leaf leaf
		want []string
	}{
		"performed ever":                            {eventLeaf("page_view", "atLeast", 1, 0), []string{ann}},
		"performed within 7 days":                   {eventLeaf("page_view", "atLeast", 1, 7), []string{ann}},
		"performed long ago, not within the window": {eventLeaf("purchase", "atLeast", 1, 7), nil},
		"performed once ever":                       {eventLeaf("purchase", "atLeast", 1, 0), []string{ann}},
		"at least as many as there are":             {eventLeaf("page_view", "atLeast", 3, 0), []string{ann}},
		"at least more than there are":              {eventLeaf("page_view", "atLeast", 4, 0), nil},
		"at least two within a week":                {eventLeaf("page_view", "atLeast", 2, 7), []string{ann}},
		"the third is older than the week":          {eventLeaf("page_view", "atLeast", 3, 7), nil},
		// An anonymous page_view (no Contact yet) must not hide Bob and Cara: a NOT IN over a NULL
		// contact_id would match nobody.
		"not performed":                  {eventLeaf("page_view", "atMost", 0, 0), []string{bob, cara}},
		"at most fewer than Ann has":     {eventLeaf("page_view", "atMost", 2, 0), []string{bob, cara}},
		"at most as many as in a week":   {eventLeaf("page_view", "atMost", 2, 7), []string{ann, bob, cara}},
		"a window past any Event":        {eventLeaf("page_view", "atLeast", 3, math.MaxInt32), []string{ann}},
		"software opens are not counted": {eventLeaf(systemevent.EmailOpened, "atLeast", 2, 0), []string{cara}},
		"at most one human open":         {eventLeaf(systemevent.EmailOpened, "atMost", 1, 0), []string{ann, bob}},
	} {
		got := emailsIn(t, env, fixtures.MassiveID, segmentOf(tc.leaf))
		assert.ElementsMatch(t, tc.want, got, name)
	}
}

// An event leaf composes with the other leaves and groups of the tree.
func TestEventConditionsCompose(t *testing.T) {
	env := testhelper.Setup(t)

	exactlyOne := segmentOf(eventLeaf(systemevent.EmailOpened, "atLeast", 1, 0), eventLeaf(systemevent.EmailOpened, "atMost", 1, 0))
	got := emailsIn(t, env, fixtures.MassiveID, exactlyOne)

	assert.Equal(t, []string{fixtures.MassiveBobEmail}, got, "exactly once is a group of atLeast and atMost")
}

// Fixtures: tag "vip" is on contacts 1 and 3, "newsletter" on contact 1, "unused" on
// nobody. Membership is live: applying or removing a Tag moves a Contact at once.
func TestTagConditions(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The anchor contacts 1-3 are the only ones the fixtures tag.
	count := func(g conditiontree.Segment) int {
		p, err := condition.New(time.Now).Compile(ctx, env.DB.Scoped(fixtures.AcmeID), g)
		require.NoError(t, err)
		n, err := env.Unscoped.Contact.Query().
			Where(contact.WorkspaceID(fixtures.AcmeID), contact.IDIn(fixtures.ContactAliceID, fixtures.ContactBobID, fixtures.ContactCarolID), p).
			Count(ctx)
		require.NoError(t, err)
		return n
	}
	has := func(name string) conditiontree.Segment { return segmentOf(tagLeaf(name, "has")) }

	assert.Equal(t, 2, count(has("vip")))
	assert.Equal(t, 2, count(has(" VIP ")), "a Tag is named whatever the case (tagname)")
	assert.True(t, condition.NamesTag(has("VIP").Group, "vip"), "a Condition naming the Tag in another case names it")
	assert.Equal(t, 1, count(has("newsletter")))
	assert.Equal(t, 0, count(has("unused")), "an existing Tag nobody has matches no one")
	assert.Equal(t, 0, count(has("never-created")))
	assert.Equal(t, 1, count(segmentOf(tagLeaf("vip", "doesNotHave"))), "contact 2")

	// Composes with other leaves: vip AND newsletter -> contact 1 only.
	assert.Equal(t, 1, count(segmentOf(tagLeaf("vip", "has"), tagLeaf("newsletter", "has"))))

	// Live: tagging contact 2 adds it to the audience.
	// test writes: tagging is the step under test: the audience must follow it live
	_, err := testhelper.Module[*contacts.Module](env).ApplyTag(ctx, env.DB.Scoped(fixtures.AcmeID), 2, "vip")
	require.NoError(t, err)
	assert.Equal(t, 3, count(has("vip")))

	// A same-named Tag in another workspace never matches here.
	assert.Equal(t, 0, count(has(fixtures.TagGlobexName)))
}

func TestValidate(t *testing.T) {
	env := testhelper.Setup(t)
	err := validate(t, env, `{"kind":"group","combinator":"or","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"contains","value":"x"}}]}`)
	require.NoError(t, err)

	// nested group
	err = validate(t, env, `{"kind":"group","combinator":"and","entries":[{"kind":"group","combinator":"or","entries":[{"kind":"attribute","attribute":"first_name","test":{"kind":"text","operator":"eq","value":"Ann"}}]}]}`)
	require.NoError(t, err)
}

// Fixtures: Liam (100) has a Binding of his own, Emma (101) only one of her phone Visitor's, Alice (1)
// none; Globex's Contact has one in its own Workspace. A chat bound, `telegram isNot none`, is a
// Binding of the Contact, never a Visitor's (ADR 0171), and `telegram is none` is the complement, live.
func TestTelegramConditions(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const liam, emma, alice = fixtures.ContactLiamID, 101, fixtures.ContactAliceID

	bound, unbound := channelState("telegram", "isNot", "none"), channelState("telegram", "is", "none")
	matching := func(l leaf) []int64 {
		g := segmentOf(l)
		p, err := condition.New(time.Now).Compile(ctx, env.DB.Scoped(fixtures.AcmeID), g)
		require.NoError(t, err)
		ids, err := env.Unscoped.Contact.Query().
			Where(contact.WorkspaceID(fixtures.AcmeID), contact.IDIn(liam, emma, alice), p).
			IDs(ctx)
		require.NoError(t, err)
		return ids
	}

	assert.ElementsMatch(t, []int64{liam}, matching(bound), "a chat of Emma's Visitor is not Emma's")
	assert.ElementsMatch(t, []int64{emma, alice}, matching(unbound))

	// Live: unbinding Liam moves him to the complement.
	// test writes: the unbinding is the transition: the condition reads bindings live, so Liam leaves the first result and joins the second
	env.Unscoped.Binding.DeleteOneID(fixtures.BindingLiamID).ExecX(ctx)
	assert.Empty(t, matching(bound))
	assert.ElementsMatch(t, []int64{liam, emma, alice}, matching(unbound))

	validateErr := validate(t, env, `{"kind":"group","combinator":"and","entries":[{"kind":"channelState","channel":"telegram","operator":"isNot","states":["none"]}]}`)
	require.NoError(t, validateErr)
}

// `sms is may_receive` selects the Contacts that can be texted: a phone with an SMS Confirmation, no SMS
// opt-out and no Suppression, Send-eligibility on sms read live. Fixtures (the eligibility matrix of
// Tyrell, confirmed opt-in off, and Lumon, on): "clean" has a phone and no Confirmation,
// "unsubscribed from everything" a phone with a Confirmation and an SMS opt-out, "confirmed" a phone
// with a Confirmation; the others have no phone. Lumon's email gate changes nothing on sms.
func TestSMSConditions(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	textable, untextable := channelState("sms", "is", "may_receive"), channelState("sms", "isNot", "may_receive")
	matching := func(ws int64, l leaf) []int64 {
		t.Helper()
		g := segmentOf(l)
		s := env.DB.Scoped(ws)
		p, err := condition.New(time.Now).Compile(ctx, s, g)
		require.NoError(t, err)
		ids, err := s.Contact().Query().Where(p).IDs(ctx)
		require.NoError(t, err)
		return ids
	}
	everyone := func(ws int64) []int64 {
		t.Helper()
		ids, err := env.DB.Scoped(ws).Contact().Query().IDs(ctx)
		require.NoError(t, err)
		return ids
	}

	for _, ws := range []struct {
		id                                int64
		clean, unsubEverything, confirmed int64
		phoneless                         []int64
	}{
		{fixtures.TyrellID, fixtures.TyrellMatrixCleanID, fixtures.TyrellMatrixUnsubEverythingID, fixtures.TyrellMatrixConfirmedID,
			[]int64{fixtures.TyrellMatrixSuppressedID, fixtures.TyrellMatrixUnsubBroadcastsID, fixtures.TyrellMatrixConfirmedSuppressedID}},
		{fixtures.LumonID, fixtures.LumonMatrixCleanID, fixtures.LumonMatrixUnsubEverythingID, fixtures.LumonMatrixConfirmedID,
			[]int64{fixtures.LumonMatrixSuppressedID, fixtures.LumonMatrixUnsubBroadcastsID, fixtures.LumonMatrixConfirmedSuppressedID}},
	} {
		has, hasNot := matching(ws.id, textable), matching(ws.id, untextable)
		assert.Equal(t, []int64{ws.confirmed}, has, "workspace %d", ws.id)
		assert.Subset(t, hasNot, append([]int64{ws.clean, ws.unsubEverything}, ws.phoneless...), "workspace %d", ws.id)
		assert.ElementsMatch(t, everyone(ws.id), append(has, hasNot...), "the complement, workspace %d", ws.id)
	}

	// Live: confirming the clean phone moves it in, opting the confirmed one out moves it out.
	tyrell := env.DB.Scoped(fixtures.TyrellID)
	// test writes: confirming the phone is the step under test: the audience must follow it live
	_, err := testhelper.Module[*confirmations.Module](env).ConfirmContactSMS(ctx, tyrell, fixtures.TyrellMatrixCleanID,
		confirmations.Evidence{Wording: "Text me offers.", Source: "test", Brand: "Tyrell"})
	require.NoError(t, err)
	// test writes: the opt-out is the step under test: the audience must follow it live
	_, err = testhelper.Module[*channelstop.Module](env).SMSUnsubscribe(ctx, tyrell, channelstop.HandStop{
		Destination: fixtures.TyrellMatrixConfirmedPhone, Source: sendingsource.Everything(), Via: events.UnsubscribedByManual,
	})
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.TyrellMatrixCleanID}, matching(fixtures.TyrellID, textable))
	assert.Contains(t, matching(fixtures.TyrellID, untextable), int64(fixtures.TyrellMatrixConfirmedID))

	validateErr := validate(t, env, `{"kind":"group","combinator":"and","entries":[{"kind":"channelState","channel":"sms","operator":"isNot","states":["may_receive"]}]}`)
	require.NoError(t, validateErr)
}
