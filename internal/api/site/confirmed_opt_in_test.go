package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// verifiedFrom is an address on Acme's verified Sending domain (SendingDomainVerified).
const verifiedFrom = "hello@mail.acme.com"

func acmeRevision(t *testing.T, env *testhelper.TestEnv) siteapi.Revision {
	t.Helper()
	return siteapi.Revision(env.WorkspaceRevision(t.Context(), t, string(fixtures.AcmePublicID)))
}

func setUpConfirmationEmail(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, in siteapi.SiteUpdateConfirmationEmailInput) (*siteapi.SiteConfirmationEmailResource, error) {
	t.Helper()
	in.Revision = acmeRevision(t, env)
	return c.SiteWorkspacesUpdateConfirmationEmail(t.Context(), &in,
		siteapi.SiteWorkspacesUpdateConfirmationEmailParams{WorkspaceId: fixtures.AcmePublicID})
}

func setConfirmedOptIn(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, enabled bool) (*siteapi.SiteWorkspaceResource, error) {
	t.Helper()
	return c.SiteWorkspacesSetConfirmedOptIn(t.Context(),
		&siteapi.SiteSetConfirmedOptInInput{Revision: acmeRevision(t, env), Enabled: enabled},
		siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceId: fixtures.AcmePublicID})
}

// acmeEmailAudience is the Contacts an email Broadcast of Acme reaches now.
func acmeEmailAudience(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	s := env.DB.Scoped(fixtures.AcmeID)
	audience, err := eligibility.BroadcastAudience(channels.Email, 0)
	require.NoError(t, err)
	ids, err := s.Contact().Query().Where(audience).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestTheConfirmationEmailReadsAsTheDefaultsNamingTheWorkspaceUntilSetUp(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesGetConfirmationEmail(t.Context(),
		siteapi.SiteWorkspacesGetConfirmationEmailParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)

	assert.True(t, got.FromEmail.Null, "not set up")
	assert.True(t, got.FromName.Null)
	assert.Equal(t, fixtures.AcmeName, got.Defaults.FromName)
	assert.Contains(t, got.Defaults.Subject, fixtures.AcmeName)
	assert.Contains(t, got.Defaults.Intro, fixtures.AcmeName)
}

func TestAnAdminSetsUpTheConfirmationEmailAndABlankTextGoesBackToItsDefault(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	saved, err := setUpConfirmationEmail(t, env, admin, siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: verifiedFrom, FromName: siteapi.NewOptString("  Acme news "),
		Subject: siteapi.NewOptString("Please confirm"), Intro: siteapi.NewOptString(" "),
	})
	require.NoError(t, err)

	assert.Equal(t, siteapi.EmailAddress(verifiedFrom), saved.FromEmail.Value)
	assert.Equal(t, "Acme news", saved.FromName.Value)
	assert.Equal(t, "Please confirm", saved.Subject.Value)
	assert.True(t, saved.Intro.Null, "a blank intro is the default")
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entryActions := auditActions(entries)
	assert.Equal(t, []string{events.ActionWorkspaceUpdate}, entryActions)
}

func TestAConfirmationFromOutsideAVerifiedSendingDomainIsRefusedOnSave(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, from := range []string{"hello@news.acme.com", "hello@elsewhere.example"} {
		_, err := setUpConfirmationEmail(t, env, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: siteapi.EmailAddress(from)})

		refused := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
		assert.Contains(t, refused.Errors.Value, "fromEmail", from)
	}
	got, err := owner.SiteWorkspacesGetConfirmationEmail(t.Context(),
		siteapi.SiteWorkspacesGetConfirmationEmailParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
	assert.True(t, got.FromEmail.Null)
}

// grandfatheredOfAcme are the addresses of Acme's grandfathered Confirmations.
func grandfatheredOfAcme(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	destinations, err := env.DB.Confirmation.Query().
		Where(confirmation.WorkspaceID(fixtures.AcmeID), confirmation.ProvenanceEQ(confirmation.ProvenanceGrandfathered)).
		Select(confirmation.FieldDestination).Strings(t.Context())
	require.NoError(t, err)
	return destinations
}

// acmeMailableUnconfirmed are the addresses Acme can mail marketing to and holds no Confirmation
// of, the 32 that turning Confirmed opt-in on grandfathers: Liam is left out, already confirmed
// (confirmations.yml), and Bob and Owen are in, opted out of Broadcasts only (unsubscribes.yml).
var acmeMailableUnconfirmed = []string{
	"alice@example.com", "bob@example.com", "carol@example.com",
	"emma.sql@codebasics.dev", "noah.js@codebasics.dev", "ava.devops@codebasics.dev",
	"sophia.python@codebasics.dev", "mason.sql@codebasics.dev", "isabella.js@codebasics.dev",
	"lucas.devops@codebasics.dev", "logan.python@codebasics.dev", "amelia.sql@codebasics.dev",
	"jacob.js@codebasics.dev", "harper.devops@codebasics.dev", "evelyn.python@codebasics.dev",
	"daniel.sql@codebasics.dev", "abigail.js@codebasics.dev", "matthew.devops@codebasics.dev",
	"henry.python@codebasics.dev", "sebastian.js@codebasics.dev", "grace.devops@codebasics.dev",
	"chloe.python@codebasics.dev", "owen.sql@codebasics.dev", "zoe.js@codebasics.dev",
	"leo.devops@codebasics.dev", "nora.data@codebasics.dev", "hold.demo@codebasics.dev",
	"lifted@codebasics.dev", "paid.early@codebasics.dev", "payment.failed@codebasics.dev",
	"texter@example.com", "export.heavy@example.com",
}

func TestTurningConfirmedOptInOnWithoutTheConfirmationEmailIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	before := grandfatheredOfAcme(t, env)

	_, err := setConfirmedOptIn(t, env, env.SiteActor(t, fixtures.OwnerJohnEmail), true)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	after := grandfatheredOfAcme(t, env)
	assert.Equal(t, siteapi.ProblemCodeConfirmationEmailRequired, refused.Code.Value)
	assert.ElementsMatch(t, before, after, "nothing is grandfathered")
	entries := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, entries)
}

func TestAMemberCannotTurnConfirmedOptInOnNorSetUpItsEmail(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, switched := setConfirmedOptIn(t, env, member, true)
	_, saved := setUpConfirmationEmail(t, env, member, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom})

	testhelper.SiteRefusal(t, switched, http.StatusForbidden)
	testhelper.SiteRefusal(t, saved, http.StatusForbidden)
}

// Turning the policy on grandfathers the list mailable then (ADR 0013): every Contact a Broadcast
// reached before still receives it, its Confirmation recorded as history that starts no Automation
// and reaches no webhook, and the switch is one Audit entry carrying their number.
func TestTurningConfirmedOptInOnGrandfathersTheMailableListAsHistory(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := setUpConfirmationEmail(t, env, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom})
	require.NoError(t, err)
	before := acmeEmailAudience(t, env)
	require.NotEmpty(t, before)
	// historyOf are the addresses of Acme's marketing.confirmed Events stored as history.
	historyOf := func() []string {
		stored, err := env.DB.Event.Query().
			Where(event.WorkspaceID(fixtures.AcmeID), event.Action(systemevent.MarketingConfirmed), event.Not(events.Live())).
			All(t.Context())
		require.NoError(t, err)
		return lo.Map(stored, func(e *ent.Event, _ int) string { return lo.FromPtr(e.Email) })
	}
	grandfatheredBefore, historyBefore := grandfatheredOfAcme(t, env), historyOf()

	ws, err := setConfirmedOptIn(t, env, owner, true)
	require.NoError(t, err)

	after := acmeEmailAudience(t, env)
	grandfathered := lo.Without(grandfatheredOfAcme(t, env), grandfatheredBefore...)
	history := lo.Without(historyOf(), historyBefore...)
	assert.True(t, ws.RequireConfirmedOptIn)
	assert.ElementsMatch(t, before, after, "the next Broadcast reaches the same audience")
	require.ElementsMatch(t, acmeMailableUnconfirmed, grandfathered, "the mailable list is grandfathered")
	assert.ElementsMatch(t, grandfathered, history, "each Confirmation has its Event, as history")

	for _, args := range env.JobsOf(t, jobs.EvaluateTriggerArgs{}.Kind()) {
		assert.NotEqual(t, systemevent.MarketingConfirmed, args["action"], "no Automation starts")
	}
	for _, queued := range env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()) {
		assert.NotEqual(t, systemevent.MarketingConfirmed, queued.Name, "no webhook endpoint receives it")
	}
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	enrolled, err := env.DB.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationOnMarketingConfirmedID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, enrolled, "the Automation triggered by marketing.confirmed enrolls nobody")

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	switches := lo.Map(entries, func(e *events.AuditEntry, _ int) any { return e.Diff["require_confirmed_opt_in"] })
	require.Equal(t, []any{nil, map[string]any{"from": false, "to": true}}, switches, "the email's set-up and the switch")
	diff, err := json.Marshal(entries[1].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"require_confirmed_opt_in":{"from":false,"to":true},"confirmations_recorded":32}`, string(diff))
}

func TestAContactCreatedAfterConfirmedOptInIsUnconfirmed(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := setUpConfirmationEmail(t, env, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom})
	require.NoError(t, err)
	_, err = setConfirmedOptIn(t, env, owner, true)
	require.NoError(t, err)

	created, err := owner.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptNilEmailAddress("late.comer@example.org"),
	}, siteapi.SiteContactsCreateParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)

	decision, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		eligibility.CheckInput{Channel: channels.Email, Destination: "late.comer@example.org", Mode: eligibility.Marketing(eligibility.SourceBroadcasts)})
	require.NoError(t, err)
	audience := acmeEmailAudience(t, env)
	assert.Equal(t, skipreason.Unconfirmed, decision.Reason)
	assert.NotContains(t, audience, int64(created.ID))
}

// Turning it on while it is on grandfathers nobody who came since; turning it off keeps every
// Confirmation, and is one Audit entry with none recorded.
func TestASwitchToTheStateTheWorkspaceIsInChangesNothingAndOffKeepsTheConfirmations(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := setUpConfirmationEmail(t, env, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom})
	require.NoError(t, err)
	_, err = setConfirmedOptIn(t, env, owner, true)
	require.NoError(t, err)
	confirmationIDs := func() []int64 {
		ids, err := env.DB.Confirmation.Query().Where(confirmation.WorkspaceID(fixtures.AcmeID)).IDs(t.Context())
		require.NoError(t, err)
		return ids
	}
	confirmed := confirmationIDs()
	_, err = owner.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptNilEmailAddress("late.comer@example.org"),
	}, siteapi.SiteContactsCreateParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)

	again, err := setConfirmedOptIn(t, env, owner, true)
	require.NoError(t, err)
	afterAgain := confirmationIDs()
	off, err := setConfirmedOptIn(t, env, owner, false)
	require.NoError(t, err)
	afterOff := confirmationIDs()

	assert.True(t, again.RequireConfirmedOptIn)
	assert.ElementsMatch(t, confirmed, afterAgain, "nobody who came since is grandfathered")
	assert.False(t, off.RequireConfirmedOptIn)
	assert.ElementsMatch(t, confirmed, afterOff, "off keeps every Confirmation")

	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry),
		func(e *events.AuditEntry, _ int) bool { return e.Action == events.ActionWorkspaceUpdate })
	switches := lo.Map(entries, func(e *events.AuditEntry, _ int) any { return e.Diff["require_confirmed_opt_in"] })
	require.Equal(t, []any{nil, map[string]any{"from": false, "to": true}, map[string]any{"from": true, "to": false}}, switches,
		"the set-up, on and off: the repeat is not recorded")
	diff, err := json.Marshal(entries[2].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"require_confirmed_opt_in":{"from":true,"to":false},"confirmations_recorded":0}`, string(diff))
}

func TestTurningConfirmedOptInOnNamesTheRevisionItWasMadeOn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := setUpConfirmationEmail(t, env, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom})
	require.NoError(t, err)

	_, err = owner.SiteWorkspacesSetConfirmedOptIn(t.Context(),
		&siteapi.SiteSetConfirmedOptInInput{Revision: acmeRevision(t, env) - 1, Enabled: true},
		siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceId: fixtures.AcmePublicID})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
}
