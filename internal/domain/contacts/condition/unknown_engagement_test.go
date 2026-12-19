package condition_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
)

// The Contacts of the engagement scenarios. Massive: Ann opened no email, Bob one by hand (and two
// by software), Cara two by hand; each has an email address. Duff: Tara is in two Telegram chats
// and Otis in one, and neither has an email address. Krusty: Kim and Cora have a phone each.
const (
	ann, bob, cara = fixtures.MassiveAnnID, fixtures.MassiveBobID, fixtures.MassiveCaraID
	tara, otis     = fixtures.ContactDuffTwoChatsID, fixtures.ContactDuffOneChatID
	kim, cora      = fixtures.ContactKrustyTexterID, fixtures.ContactKrustyConfirmedID
	nina, noel     = fixtures.TrackOffNinaID, fixtures.TrackOffNoelID
)

// verdicts is what a Condition makes of some Contacts of a Workspace: the ones it matches, and the
// ones it leaves out because an engagement count is unknown for them (ADR 0123).
type verdicts struct {
	matched, leftOut []int64
}

// tb is what judge needs of a test: a *testing.T or a *rapid.T.
type tb interface {
	Helper()
	require.TestingT
}

// judge compiles g for the Workspace ws and reads which of the Contacts among it matches and which
// it leaves out for unknown engagement.
func judge(t tb, env *testhelper.TestEnv, ws int64, g conditiontree.Segment, among ...int64) verdicts {
	t.Helper()
	ctx := context.Background()
	s := env.DB.Scoped(ws)
	m := condition.New(time.Now)
	matches, err := m.Compile(ctx, s, g)
	require.NoError(t, err)
	unknown, err := m.LeftOut(ctx, s, g)
	require.NoError(t, err)
	matched, err := s.Contact().Query().Where(contact.IDIn(among...), matches).Order(contact.ByID()).IDs(ctx)
	require.NoError(t, err)
	leftOut, err := s.Contact().Query().Where(contact.IDIn(among...), unknown).Order(contact.ByID()).IDs(ctx)
	require.NoError(t, err)
	return verdicts{matched: lo.Ternary(len(matched) == 0, nil, matched), leftOut: lo.Ternary(len(leftOut) == 0, nil, leftOut)}
}

// An email engagement count is unknown, in either direction and under a negation, for a Contact
// whose address refused tracking: Ann and Bob refused, Cara is tracked and keeps her answer.
func TestAnEmailEngagementCountIsUnknownForARefusedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ws, ann, bob, cara := int64(fixtures.MassiveRefusedID), int64(fixtures.MassiveRefusedAnnID), int64(fixtures.MassiveRefusedBobID), int64(fixtures.MassiveRefusedCaraID)
	opened := func(op string, times int) leaf { return eventLeaf(systemevent.EmailOpened, op, times, 90) }

	atMostTwo := judge(t, env, ws, segmentOf(opened("atMost", 2)), ann, bob, cara)
	atMostNone := judge(t, env, ws, segmentOf(opened("atMost", 0)), ann, bob, cara)
	notAtMostNone := judge(t, env, ws, segmentOf(negated(opened("atMost", 0))), ann, bob, cara)
	atLeastOne := judge(t, env, ws, segmentOf(opened("atLeast", 1)), ann, bob, cara)
	notAtLeastOne := judge(t, env, ws, segmentOf(negated(opened("atLeast", 1))), ann, bob, cara)
	clicked := judge(t, env, ws, segmentOf(clickLeaf("email", "atMost", 0, 0)), ann, bob, cara)

	assert.Equal(t, verdicts{matched: []int64{cara}, leftOut: []int64{ann, bob}}, atMostTwo, "everyone opened at most twice, but only Cara is known to")
	assert.Equal(t, verdicts{leftOut: []int64{ann, bob}}, atMostNone, "Ann opened nothing seen, which is not none")
	assert.Equal(t, verdicts{matched: []int64{cara}, leftOut: []int64{ann, bob}}, notAtMostNone)
	assert.Equal(t, verdicts{matched: []int64{cara}, leftOut: []int64{ann, bob}}, atLeastOne, "Bob's open is not seen either")
	assert.Equal(t, verdicts{leftOut: []int64{ann, bob}}, notAtLeastOne, "a negation does not put them back")
	assert.Equal(t, verdicts{matched: []int64{cara}, leftOut: []int64{ann, bob}}, clicked, "a click is engagement too, and Cara clicked nothing")
}

// Under a dont_track default an address is tracked only where it granted: Cara did, Ann and Bob
// recorded nothing.
func TestAnEmailEngagementCountIsUnknownUnderDontTrackWithoutAGrant(t *testing.T) {
	env := testhelper.Setup(t)
	ws, ann, bob, cara := int64(fixtures.MassiveCaraGrantedID), int64(fixtures.MassiveCaraGrantedAnnID), int64(fixtures.MassiveCaraGrantedBobID), int64(fixtures.MassiveCaraGrantedCaraID)
	before := judge(t, env, ws, segmentOf(eventLeaf(systemevent.EmailOpened, "atMost", 1, 0)), ann, bob, cara)
	massive := env.DB.Scoped(ws)
	w, err := massive.Workspace(t.Context())
	require.NoError(t, err)
	// test writes: the turn of the default is the operation under test: the counts are read before and after it
	_, err = testhelper.Module[*workspaces.Module](env).SetEngagementTrackingDefault(t.Context(), massive, new(w.Revision), trackingdecision.DontTrack)
	require.NoError(t, err)

	atMostOne := judge(t, env, ws, segmentOf(eventLeaf(systemevent.EmailOpened, "atMost", 1, 0)), ann, bob, cara)
	notAtMostOne := judge(t, env, ws, segmentOf(negated(eventLeaf(systemevent.EmailOpened, "atMost", 1, 0))), ann, bob, cara)

	assert.Equal(t, verdicts{matched: []int64{ann, bob}}, before, "the default tracks until it is turned")
	assert.Equal(t, verdicts{leftOut: []int64{ann, bob}}, atMostOne)
	assert.Equal(t, verdicts{matched: []int64{cara}, leftOut: []int64{ann, bob}}, notAtMostOne, "Cara's grant keeps her known")
}

// A Contact with no address keeps the two-valued answer of an email count, whatever the default:
// nothing was sent there to be tracked. Nina and Noel of TrackOff, a dont_track Workspace, have no email address.
func TestAnEmailEngagementCountStaysKnownForAContactWithNoAddress(t *testing.T) {
	env := testhelper.Setup(t)

	none := judge(t, env, fixtures.TrackOffID, segmentOf(eventLeaf(systemevent.EmailOpened, "atMost", 0, 90)), nina, noel)
	some := judge(t, env, fixtures.TrackOffID, segmentOf(negated(eventLeaf(systemevent.EmailOpened, "atMost", 0, 90))), nina, noel)

	assert.Equal(t, verdicts{matched: []int64{nina, noel}}, none)
	assert.Equal(t, verdicts{}, some)
}

// A Telegram click count is unknown when any of the Contact's chats is not tracked: Tara refused in
// one of her two chats, Otis in none of his.
func TestATelegramEngagementCountIsUnknownWhenAnyChatIsNotTracked(t *testing.T) {
	env := testhelper.Setup(t)
	tara, otis := int64(fixtures.ContactTgOneDeniedTaraID), int64(fixtures.ContactTgOneDeniedOtisID)

	none := judge(t, env, fixtures.TgOneDeniedID, segmentOf(clickLeaf("telegram", "atMost", 0, 0)), tara, otis)
	some := judge(t, env, fixtures.TgOneDeniedID, segmentOf(negated(clickLeaf("telegram", "atMost", 0, 0))), tara, otis)

	assert.Equal(t, verdicts{matched: []int64{otis}, leftOut: []int64{tara}}, none)
	assert.Equal(t, verdicts{leftOut: []int64{tara}}, some)
}

// An SMS click count is unknown for a Contact whose phone refused tracking: Kim refused, Cora did
// not.
func TestAnSMSEngagementCountIsUnknownForARefusedPhone(t *testing.T) {
	env := testhelper.Setup(t)
	kim, cora := int64(fixtures.KrustyRefusedKimID), int64(fixtures.KrustyRefusedCoraID)

	none := judge(t, env, fixtures.KrustyRefusedID, segmentOf(clickLeaf("sms", "atMost", 0, 0)), kim, cora)
	some := judge(t, env, fixtures.KrustyRefusedID, segmentOf(negated(clickLeaf("sms", "atMost", 0, 0))), kim, cora)
	email := judge(t, env, fixtures.KrustyRefusedID, segmentOf(eventLeaf(systemevent.EmailOpened, "atMost", 0, 0)), kim, cora)

	assert.Equal(t, verdicts{matched: []int64{cora}, leftOut: []int64{kim}}, none)
	assert.Equal(t, verdicts{leftOut: []int64{kim}}, some)
	assert.Equal(t, verdicts{matched: []int64{kim, cora}}, email, "the phone's refusal is not the address's")
}

// Unknown passes through a group by Kleene's rules: a test that holds decides an OR, one that fails
// decides an AND, and only engagement makes a Contact left out. Ann refused tracking.
func TestAnUnknownEngagementCountComposesByKleenesRules(t *testing.T) {
	env := testhelper.Setup(t)
	ws, ann, bob, cara := int64(fixtures.MassiveAnnRefusedID), int64(fixtures.MassiveAnnRefusedAnnID), int64(fixtures.MassiveAnnRefusedBobID), int64(fixtures.MassiveAnnRefusedCaraID)
	opened := eventLeaf(systemevent.EmailOpened, "atLeast", 1, 0)
	isAnn, isBob := attribute("first_name", text("eq", "Ann")), attribute("first_name", text("eq", "Bob"))

	annOrOpened := judge(t, env, ws, segmentOf(groupOf(conditiontree.Or, false, isAnn, opened)), ann, bob, cara)
	bobOrOpened := judge(t, env, ws, segmentOf(groupOf(conditiontree.Or, false, isBob, opened)), ann, bob, cara)
	annAndOpened := judge(t, env, ws, segmentOf(isAnn, opened), ann, bob, cara)
	bobAndOpened := judge(t, env, ws, segmentOf(isBob, opened), ann, bob, cara)

	assert.Equal(t, verdicts{matched: []int64{ann, bob, cara}}, annOrOpened, "Ann's name holds, so her unknown opens do not matter")
	assert.Equal(t, verdicts{matched: []int64{bob, cara}, leftOut: []int64{ann}}, bobOrOpened)
	assert.Equal(t, verdicts{leftOut: []int64{ann}}, annAndOpened)
	assert.Equal(t, verdicts{matched: []int64{bob}}, bobAndOpened, "Ann is not Bob, so her unknown opens do not matter")
}

// A test of a field that reads no value is not engagement: Tara and Otis have no address, so
// `email neq` is no answer for them, and the Condition leaves nobody out for engagement although
// it matches nobody.
func TestATestOfAnEmptyFieldLeavesNobodyOutForEngagement(t *testing.T) {
	env := testhelper.Setup(t)
	notThatAddress := attribute("email", text("neq", "x@example.com"))
	clicked := clickLeaf("telegram", "atMost", 0, 0)

	got := judge(t, env, fixtures.DuffID, segmentOf(notThatAddress, clicked), tara, otis)

	assert.Equal(t, verdicts{}, got)
}

// Whatever the tree, a Contact is matched exactly when Kleene's logic over its leaves is true, and
// left out exactly when it is unknown. Ann and Bob refused tracking, Cara is tracked.
func TestUnknownEngagementFollowsKleenesLogicAtAnyDepth(t *testing.T) {
	env := testhelper.Setup(t)
	ann, bob, cara := int64(fixtures.MassiveRefusedAnnID), int64(fixtures.MassiveRefusedBobID), int64(fixtures.MassiveRefusedCaraID)
	everyone := []int64{ann, bob, cara}

	rapid.Check(t, func(rt *rapid.T) {
		g := kleeneTree(rt, 0)

		got := judge(rt, env, fixtures.MassiveRefusedID, conditiontree.Segment{Group: g.group()}, everyone...)

		assert.Equal(rt, g.expected(everyone), got)
	})
}

func clickLeaf(channel, operator string, times, withinDays int) leaf {
	entry := eventLeaf(systemevent.MessageClicked, operator, times, withinDays)
	entry["selection"].(leaf)["channels"] = []string{channel}
	return entry
}
