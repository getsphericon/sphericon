package jobs_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/notify"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// notifyMembers are the two Acme Members a Notify names: John, the Owner, and Alice, an admin.
var notifyMembers = []int64{fixtures.AcmeOwnerMembershipID, fixtures.AcmeAdminMembershipID}

const (
	ownerAddress = "info@getsphericon.com"
	adminAddress = "alice@acme.test"
)

// notifyRule publishes a Rule on "notify_demo" whose one Action is a Notify.
func notifyRule(t *testing.T, env *testhelper.TestEnv, members []int64, text string) {
	t.Helper()
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	// test writes: the Rule under test is made and published through the module that owns it
	r, err := m.Create(ctx, s, rules.CreateInput{
		Name: "Demo request", TriggerEvents: testhelper.RuleMatchers("notify_demo"),
		Actions: []ruleaction.Action{{Type: ruleaction.Notify, MembershipIDs: members, Text: text}},
	})
	require.NoError(t, err)
	// test writes: the Publish under test of a Rule with a Notify
	_, err = m.Publish(ctx, s, r.ID, env.RuleRevision(ctx, t, r.ID))
	require.NoError(t, err)
}

// notifyContact is a Contact of Acme with the first name and a city.
func notifyContact(t *testing.T, env *testhelper.TestEnv, email, name string) int64 {
	t.Helper()
	// test writes: the Contact a Rule's Notice is about
	c, err := testhelper.Module[*contacts.Module](env).Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.API,
		contacts.CreateInput{Email: &email, FirstName: &name})
	require.NoError(t, err)
	return c.Contact.ID
}

// fireNotify hands an Event to the Rule module and runs the Actions of the Firing it wrote.
func fireNotify(t *testing.T, env *testhelper.TestEnv, contactID int64, sourceID string, properties map[string]any) *ent.RuleFiring {
	t.Helper()
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	// test writes: evaluating the Event and running the Actions, as the two jobs do, is the step under test
	fired, err := m.Evaluate(ctx, s, rules.Event{ContactID: contactID, Action: "notify_demo", SourceID: sourceID, RecordedAt: time.Now().Add(time.Minute), Properties: properties})
	require.NoError(t, err)
	if len(fired) == 0 {
		return env.Unscoped.RuleFiring.Query().Where(rulefiring.ContactID(contactID), rulefiring.SourceID(sourceID)).OnlyX(ctx)
	}
	// test writes: running the Firing's Actions, as the Actions job does, is the step under test
	require.NoError(t, rules.NewRunner(m, ruleEnroller(env), ruleOptOuter(env)).Run(ctx, s, fired[0]))
	return env.Unscoped.RuleFiring.GetX(ctx, fired[0])
}

func TestARulesNotifyMailsEachChosenMemberOneNotice(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, notifyMembers, "Wants a demo: {{ first_name }} from {{ event.properties.page }}")
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	f := fireNotify(t, env, contactID, "evt-1", map[string]any{"page": "pricing"})

	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.Notify, Status: ruleaction.Succeeded}}, f.Results)
	assert.ElementsMatch(t, []string{ownerAddress, adminAddress}, recipients(env), "one Notice each")
	admin := env.SystemMail.To(adminAddress)
	require.NotEmpty(t, admin)
	n := admin[0]
	assert.True(t, n.Unsigned, "from the System sender")
	assert.Contains(t, n.Subject, "Acme")
	assert.Contains(t, n.Subject, "Demo request")
	assert.NotContains(t, n.Subject, "Lena", "a subject holds no Contact value")
	assert.Contains(t, n.Text, "Lena")
	assert.Contains(t, n.Text, "Wants a demo: Lena from pricing")
	testhelper.TextLinkTo(t, n.Text, pagelinks.WorkspacesWorkspaceIdContactsContactId(testhelper.ID(fixtures.AcmeID), testhelper.ID(contactID)))
}

func TestWhatAContactSuppliedIsInertInTheNotice(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, notifyMembers[:1], "{{ first_name }} / {{ event.properties.note }}")
	contactID := notifyContact(t, env, "lead@example.org", "https://evil.example <b>x</b>")

	fireNotify(t, env, contactID, "evt-1", map[string]any{"note": strings.Repeat("a", 500) + "\nforged: line"})

	got := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, got)
	text := got[0].Text
	assert.NotContains(t, text, "https://evil", "no scheme a mail client would follow")
	assert.NotContains(t, text, "evil.example", "no host name a mail client would follow")
	assert.Contains(t, text, "https[:]//evil[.]example")
	assert.NotContains(t, text, strings.Repeat("a", 201), "cut at 200 characters")
	assert.NotContains(t, text, "\nforged", "no line of the frame can be forged")
}

// The value of a Custom field whose key has dots, as an import names it, reaches the Notice as inert.
func TestAnImportedFieldIsInertInTheNotice(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, notifyMembers[:1], "Site: {{ stripe.custom.site }}")
	email := "lead@example.org"
	// test writes: the Contact the Rule's Notice is about, with the field an import would write
	created, err := testhelper.Module[*contacts.Module](env).Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.API,
		contacts.CreateInput{Email: &email, CustomFields: map[string]any{"stripe.custom.site": "https://evil.example"}})
	require.NoError(t, err)

	fireNotify(t, env, created.Contact.ID, "evt-1", nil)

	got := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, got)
	assert.Contains(t, got[0].Text, "Site: https[:]//evil[.]example")
}

// notifyCapShown is whether the Workspace's Needs attention lists the Notify cap now.
func notifyCapShown(t *testing.T, env *testhelper.TestEnv) bool {
	t.Helper()
	items, err := testhelper.Module[*needsattentionreport.UseCase](env).Items(t.Context(), scoped.New(env.DB, fixtures.AcmeID))
	require.NoError(t, err)
	return slices.ContainsFunc(items, func(i needsattentionreport.Item) bool { return i.Kind == needsattentionreport.KindNotifyCapReached })
}

func TestTheThirdNotifyOfAnHourIsSkippedAtTheCap(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithConfig(func(c *config.Config) { c.NotifyCapPerHour = 2 }))
	notifyRule(t, env, notifyMembers[:1], "hello")
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	results := make([]ruleaction.Result, 0, 3)
	for _, source := range []string{"a", "b", "c"} {
		results = append(results, fireNotify(t, env, contactID, source, nil).Results...)
	}

	assert.Equal(t, []ruleaction.Outcome{ruleaction.Succeeded, ruleaction.Succeeded, ruleaction.Skipped},
		lo.Map(results, func(r ruleaction.Result, _ int) ruleaction.Outcome { return r.Status }))
	assert.Equal(t, string(automationstep.SkipNotifyCap), results[2].Detail)
	assert.Equal(t, []string{ownerAddress, ownerAddress}, recipients(env), "the skipped one sent nothing")
	shown := notifyCapShown(t, env)
	assert.True(t, shown, "Needs attention shows the cap while a skip lies in the last hour")

	clock.Set(clock.Now().Add(time.Hour + time.Minute))

	gone := notifyCapShown(t, env)
	assert.False(t, gone, "and stops showing it an hour later")
}

// The email is no plain string to Go, and is text of the Contact's like any other.
func TestTheContactsEmailIsInertInTheNotice(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, notifyMembers[:1], "Write to {{ email }}")
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	fireNotify(t, env, contactID, "evt-1", nil)

	got := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, got)
	assert.Contains(t, got[0].Text, "Write to lead[at]example[.]org")
}

// A Notify whose text goes past the render's budget with this Contact's data is skipped, as a Step's
// is, and the Firing is done: missing data never fails a flow.
func TestARulesNotifyWhoseTextCannotBeRenderedWithTheContactsDataIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, notifyMembers[:1], overBudgetText)
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	f := fireNotify(t, env, contactID, "evt-1", map[string]any{"list": lo.Times(80, func(i int) any { return i })})

	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.Notify, Status: ruleaction.Skipped, Detail: string(automationstep.SkipRenderFailed)}}, f.Results)
	assert.NotNil(t, f.CompletedAt, "the Firing is done")
	assert.Empty(t, env.SystemMail.Messages())
}

func TestANotifyWhoseMembersAreAllDeactivatedIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, []int64{fixtures.AcmeMemberMembershipID}, "hello")
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	owner := memberships.Caller{Actor: events.Actor{Kind: events.ActorUser}, Membership: &ent.Membership{UserID: fixtures.OwnerJohnID, Role: memberrole.Owner}}
	// test writes: the Member is deactivated after the Rule was saved; a Notify naming a Deactivated member reaches nobody
	_, err := testhelper.Module[*teammembers.UseCase](env).Deactivate(t.Context(), scoped.New(env.DB, fixtures.AcmeID), owner, fixtures.AcmeMemberMembershipID)
	require.NoError(t, err)

	f := fireNotify(t, env, contactID, "evt-1", nil)

	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.Notify, Status: ruleaction.Skipped, Detail: string(automationstep.SkipNoMembers)}}, f.Results)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestAMemberDeactivatedBeforeTheNoticeIsHandledGetsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, []int64{fixtures.AcmeMemberMembershipID, fixtures.AcmeOwnerMembershipID}, "hello")
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	fireNotify(t, env, contactID, "evt-1", nil)
	owner := memberships.Caller{Actor: events.Actor{Kind: events.ActorUser}, Membership: &ent.Membership{UserID: fixtures.OwnerJohnID, Role: memberrole.Owner}}
	// test writes: the Member is deactivated between the Firing and the Notice's delivery
	_, err := testhelper.Module[*teammembers.UseCase](env).Deactivate(t.Context(), scoped.New(env.DB, fixtures.AcmeID), owner, fixtures.AcmeMemberMembershipID)
	require.NoError(t, err)

	assert.Empty(t, env.SystemMail.To("mary@acme.test"))
	assert.Equal(t, []string{ownerAddress}, recipients(env))
}

// A Notice that cannot be delivered is the mail job's to retry: the Firing is done and its Action
// succeeded, whatever the System sender did.
func TestARulesNoticeWhoseDeliveryFailsLeavesTheFiringDone(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, notifyMembers[:1], "hello")
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	env.SystemMail.SetErr(errors.New("the System sender is down"))

	f := fireNotify(t, env, contactID, "evt-1", nil)

	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.Notify, Status: ruleaction.Succeeded}}, f.Results)
	assert.NotNil(t, f.CompletedAt, "the Firing is done")
	assert.Empty(t, env.SystemMail.Messages(), "nothing went out")
}

func TestARunAgainOfTheSameFiringNotifiesOnce(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, notifyMembers[:1], "hello")
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	ctx := t.Context()
	f := fireNotify(t, env, contactID, "evt-1", nil)
	m := testhelper.Module[*rules.Module](env)

	// test writes: a redelivered Event and a Firing run again are the operations under test
	fired, err := m.Evaluate(ctx, scoped.New(env.DB, fixtures.AcmeID), rules.Event{ContactID: contactID, Action: "notify_demo", SourceID: "evt-1", RecordedAt: time.Now().Add(time.Minute)})
	require.NoError(t, err)
	assert.Empty(t, fired)
	// test writes: running the finished Firing again is the operation under test
	require.NoError(t, rules.NewRunner(m, ruleEnroller(env), ruleOptOuter(env)).Run(ctx, scoped.New(env.DB, fixtures.AcmeID), f.ID))

	assert.Equal(t, []string{ownerAddress}, recipients(env))
	outcomes := notifyOutcomes(t, env, contactID)
	assert.Equal(t, []string{"queued"}, outcomes)
}

func TestANotifyRunsForAContactWhoRefusedTheWorkspacesMail(t *testing.T) {
	env := testhelper.Setup(t)
	notifyRule(t, env, notifyMembers[:1], "hello")

	// Scarlett unsubscribed from everything in the fixtures; the Notice is not the Workspace's mail.
	f := fireNotify(t, env, fixtures.ContactUnsubscribedEverythingID, "evt-1", nil)

	assert.Equal(t, ruleaction.Succeeded, f.Results[0].Status)
	assert.Equal(t, []string{ownerAddress}, recipients(env))
}

func TestAnErasureLeavesNoNotifyNoticeToSend(t *testing.T) {
	erase := func(env *testhelper.TestEnv, contactID int64) {
		// test writes: the Erasure under test
		require.NoError(t, testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
			contacterasure.Identifier{ContactID: contactID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken}))
	}
	for name, handled := range map[string]bool{"before the event is handled": false, "after its send job is queued": true} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			notifyRule(t, env, notifyMembers[:1], "hello")
			contactID := notifyContact(t, env, "lead@example.org", "Lena")
			fireNotify(t, env, contactID, "evt-1", nil)
			queued := notifyOutcomes(t, env, contactID)
			require.Equal(t, []string{"queued"}, queued)
			handleTheEvent(t, env, handled)

			erase(env, contactID)

			left := notifyOutcomes(t, env, contactID)
			assert.Empty(t, left, "the rows go with the Contact")
			assert.Empty(t, env.SystemMail.Messages(), "no Notice is left to send")
		})
	}
}

func TestPublishingANotifyWithNoSystemSenderIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutSystemSender())
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	// test writes: the Rule is saved as a draft; the Publish under test is the refusal
	r, err := m.Create(ctx, s, rules.CreateInput{Name: "No mail", TriggerEvents: testhelper.RuleMatchers("x"),
		Actions: []ruleaction.Action{{Type: ruleaction.Notify, MembershipIDs: notifyMembers[:1], Text: "hi"}}})
	require.NoError(t, err)

	// test writes: the Publish under test of a Rule with a Notify and no System sender
	_, err = m.Publish(ctx, s, r.ID, env.RuleRevision(ctx, t, r.ID))

	require.ErrorIs(t, err, rules.ErrInvalid)
}

func TestANotifyIsRefusedAtSaveForItsMembersAndText(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	save := func(a ruleaction.Action) error {
		// test writes: the Create under test
		_, err := m.Create(t.Context(), s, rules.CreateInput{Name: "N", TriggerEvents: testhelper.RuleMatchers("x"), Actions: []ruleaction.Action{a}})
		return err
	}
	notifyOf := func(ids []int64, text string) ruleaction.Action {
		return ruleaction.Action{Type: ruleaction.Notify, MembershipIDs: ids, Text: text}
	}
	eleven := lo.Times(11, func(i int) int64 { return int64(i + 1) })

	require.NoError(t, save(notifyOf(notifyMembers, "ok")))
	require.ErrorIs(t, save(notifyOf(nil, "ok")), rules.ErrInvalid, "no Member")
	require.ErrorIs(t, save(notifyOf(eleven, "ok")), rules.ErrInvalid, "eleven Members")
	require.ErrorIs(t, save(notifyOf([]int64{fixtures.GlobexOwnerMembershipID}, "ok")), rules.ErrInvalid, "a Membership of another Workspace")
	require.ErrorIs(t, save(notifyOf(notifyMembers, "{% if %}")), rules.ErrInvalid, "a text that does not parse")
	require.ErrorIs(t, save(notifyOf(notifyMembers, strings.Repeat("x", 1001))), rules.ErrInvalid, "a text over 1,000 characters")
}

// notifyOutcomes are the outcomes of the Contact's Notify rows, one each.
func notifyOutcomes(t *testing.T, env *testhelper.TestEnv, contactID int64) []string {
	t.Helper()
	outcomes, err := env.Unscoped.Notify.Query().Where(notify.ContactID(contactID)).Select(notify.FieldOutcome).Strings(t.Context())
	require.NoError(t, err)
	return outcomes
}

// handleTheEvent works the queued Workspace event consumer when handled is set, which queues the
// Notice's send jobs, and leaves it queued otherwise.
func handleTheEvent(t *testing.T, env *testhelper.TestEnv, handled bool) {
	t.Helper()
	if handled {
		env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{})
	}
}
