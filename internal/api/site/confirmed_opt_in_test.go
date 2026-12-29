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
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// verifiedFrom is an address on Acme's verified Sending domain (SendingDomainVerified).
const verifiedFrom = "hello@mail.acme.com"

func acmeRevision(t *testing.T, env *testhelper.TestEnv) siteapi.Revision {
	t.Helper()
	return siteapi.Revision(env.WorkspaceRevision(t.Context(), t, fixtures.AcmeID))
}

func setUpConfirmationEmail(t *testing.T, c *siteapi.Client, in siteapi.SiteUpdateConfirmationEmailInput) (*siteapi.SiteConfirmationEmail, error) {
	t.Helper()
	return setUpConfirmationEmailIn(t, c, fixtures.AcmeID, in)
}

func setUpConfirmationEmailIn(t *testing.T, c *siteapi.Client, workspaceID int64, in siteapi.SiteUpdateConfirmationEmailInput) (*siteapi.SiteConfirmationEmail, error) {
	t.Helper()
	// test writes: the confirmation email setup is the operation under test: every caller asserts what it saves or refuses, the Unicode sender included
	saved, err := c.SiteWorkspacesSetConfirmedOptIn(t.Context(),
		&siteapi.SiteSetConfirmedOptInInput{ConfirmationEmail: siteapi.NewOptSiteUpdateConfirmationEmailInput(in)},
		siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
	if err != nil {
		return nil, err
	}
	return &saved.ConfirmationEmail, nil
}

func setConfirmedOptIn(t *testing.T, c *siteapi.Client, enabled bool) (*siteapi.SiteConfirmedOptInResource, error) {
	t.Helper()
	return setConfirmedOptInIn(t, c, fixtures.AcmeID, enabled)
}

func setConfirmedOptInIn(t *testing.T, c *siteapi.Client, workspaceID int64, enabled bool) (*siteapi.SiteConfirmedOptInResource, error) {
	t.Helper()
	// test writes: the confirmed opt-in switch is the operation under test: every caller asserts the Workspace it answers with and what it grandfathers or keeps
	return c.SiteWorkspacesSetConfirmedOptIn(t.Context(),
		&siteapi.SiteSetConfirmedOptInInput{Enabled: enabled},
		siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
}

// emailAudienceOf is the Contacts an email Broadcast of the Workspace reaches now.
func emailAudienceOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	s := env.DB.Scoped(workspaceID)
	audience, err := eligibility.BroadcastAudience(channels.Email, 0, 0, false)
	require.NoError(t, err)
	ids, err := s.Contact().Query().Where(audience).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestTheConfirmationEmailReadsAsTheDefaultsNamingTheWorkspaceUntilSetUp(t *testing.T) {
	env := testhelper.Setup(t)

	read, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesGetConfirmedOptIn(t.Context(),
		siteapi.SiteWorkspacesGetConfirmedOptInParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	got := read.ConfirmationEmail

	assert.Empty(t, got.FromEmail, "not set up")
	assert.Empty(t, got.FromName)
	assert.Equal(t, fixtures.AcmeName, got.Defaults.FromName)
	assert.Contains(t, got.Defaults.Subject, fixtures.AcmeName)
	assert.Contains(t, got.Defaults.Intro, fixtures.AcmeName)
	assert.Empty(t, got.ButtonLabel)
	assert.Empty(t, got.Closing)
	assert.Equal(t, "Confirm my address", got.Defaults.ButtonLabel)
	assert.Contains(t, got.Defaults.Closing, fixtures.AcmeName)
}

func TestAnAdminSetsUpTheConfirmationEmailAndABlankTextGoesBackToItsDefault(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	saved, err := setUpConfirmationEmail(t, admin, siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: verifiedFrom, FromName: siteapi.NewOptString("  Acme news "),
		Subject: siteapi.NewOptString("Please confirm"), Intro: siteapi.NewOptString(" "),
	})
	require.NoError(t, err)

	assert.Equal(t, verifiedFrom, saved.FromEmail)
	assert.Equal(t, "Acme news", saved.FromName)
	assert.Equal(t, "Please confirm", saved.Subject)
	assert.Empty(t, saved.Intro, "a blank intro is the default")
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entryActions := auditActions(entries)
	assert.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, entryActions)
}

func TestClearingTheButtonLabelAndClosingLineBringsTheirDefaultsBack(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	set, err := setUpConfirmationEmail(t, admin, siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: verifiedFrom, ButtonLabel: siteapi.NewOptString("  Да, подписаться "), Closing: siteapi.NewOptString("Не вы? "),
	})
	require.NoError(t, err)
	cleared, err := setUpConfirmationEmail(t, admin, siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: verifiedFrom, ButtonLabel: siteapi.NewOptString(" "),
	})
	require.NoError(t, err)

	assert.Equal(t, "Да, подписаться", set.ButtonLabel)
	assert.Equal(t, "Не вы?", set.Closing)
	assert.Empty(t, cleared.ButtonLabel)
	assert.Empty(t, cleared.Closing)
}

func TestAConfirmationFromOutsideAVerifiedSendingDomainIsRefusedOnSave(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, from := range []string{"hello@news.acme.com", "hello@elsewhere.example"} {
		_, err := setUpConfirmationEmail(t, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: siteapi.EmailAddress(from)})

		refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, map[string]string(refused.Fields), "fromEmail", from)
	}
	got, err := owner.SiteWorkspacesGetConfirmedOptIn(t.Context(),
		siteapi.SiteWorkspacesGetConfirmedOptInParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Empty(t, got.ConfirmationEmail.FromEmail)
}

// grandfatheredOfAcme are the addresses of Acme's grandfathered Confirmations.
func grandfatheredOfAcme(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return grandfatheredOf(t, env, fixtures.AcmeID)
}

// grandfatheredOf are the addresses of the Workspace's grandfathered Confirmations.
func grandfatheredOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	destinations, err := env.Unscoped.Confirmation.Query().
		Where(confirmation.WorkspaceID(workspaceID), confirmation.ProvenanceEQ(provenance.Grandfathered)).
		Select(confirmation.FieldDestination).Strings(t.Context())
	require.NoError(t, err)
	return destinations
}

func TestTurningConfirmedOptInOnWithoutTheConfirmationEmailIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	before := grandfatheredOfAcme(t, env)

	_, err := setConfirmedOptIn(t, env.SiteActor(t, fixtures.OwnerJohnEmail), true)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	after := grandfatheredOfAcme(t, env)
	assert.NotEmpty(t, testhelper.SiteMessage(refused))
	assert.ElementsMatch(t, before, after, "nothing is grandfathered")
	entries := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, entries)
}

func TestAMemberCannotTurnConfirmedOptInOnNorSetUpItsEmail(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, switched := setConfirmedOptIn(t, member, true)
	_, saved := setUpConfirmationEmail(t, member, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom})

	testhelper.SiteRefusal(t, switched, http.StatusForbidden)
	testhelper.SiteRefusal(t, saved, http.StatusForbidden)
}

// Turning the policy on grandfathers the list mailable then (ADR 0013): every Contact a Broadcast
// reached before still receives it, its Confirmation recorded as history that starts no Automation
// and reaches no webhook, and the switch is one Audit entry carrying their number.
func TestTurningConfirmedOptInOnGrandfathersTheMailableListAsHistory(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OptinOwnerOlgaEmail)
	before := emailAudienceOf(t, env, fixtures.OptinID)
	require.NotEmpty(t, before)
	// historyOf are the addresses of Optin's email.confirmed Events stored as history.
	historyOf := func() []string {
		stored, err := env.Unscoped.Event.Query().
			Where(event.WorkspaceID(fixtures.OptinID), event.Action(systemevent.EmailConfirmed), event.Not(events.Live())).
			All(t.Context())
		require.NoError(t, err)
		return lo.Map(stored, func(e *ent.Event, _ int) string { return lo.FromPtr(e.Email).String() })
	}
	grandfatheredBefore, historyBefore := grandfatheredOf(t, env, fixtures.OptinID), historyOf()

	ws, err := setConfirmedOptInIn(t, owner, fixtures.OptinID, true)
	require.NoError(t, err)

	after := emailAudienceOf(t, env, fixtures.OptinID)
	grandfathered := lo.Without(grandfatheredOf(t, env, fixtures.OptinID), grandfatheredBefore...)
	history := lo.Without(historyOf(), historyBefore...)
	assert.True(t, ws.Enabled)
	assert.ElementsMatch(t, before, after, "the next Broadcast reaches the same audience")
	// The mailable list: the four plain Contacts and the one opted out of Broadcasts alone; the
	// confirmed one holds a Confirmation already and the one that left entirely is not mailable.
	require.ElementsMatch(t, []string{
		fixtures.ContactOptinPlainAnnaEmail, fixtures.ContactOptinPlainBenEmail, fixtures.ContactOptinPlainCleoEmail,
		fixtures.ContactOptinPlainDevEmail, fixtures.ContactOptinBroadcastOptOutEmail,
	}, grandfathered, "the mailable list is grandfathered")
	assert.ElementsMatch(t, grandfathered, history, "each Confirmation has its Event, as history")

	for _, row := range env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()) {
		assert.NotEqual(t, systemevent.EmailConfirmed, row.Action, "no Automation starts")
	}
	for _, queued := range env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()) {
		assert.NotEqual(t, systemevent.EmailConfirmed, queued.Name, "no webhook endpoint receives it")
	}
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	enrolled, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationOptinOnEmailConfirmedID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, enrolled, "the Automation triggered by email.confirmed enrolls nobody")

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	switches := lo.Map(entries, func(e *events.AuditEntry, _ int) any { return e.Diff["require_confirmed_opt_in"] })
	require.Equal(t, []any{map[string]any{"from": false, "to": true}}, switches, "the switch alone: the email was set up already")
	diff, err := json.Marshal(entries[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"require_confirmed_opt_in":{"from":false,"to":true},"confirmations_recorded":5}`, string(diff))
}

// SqConfirmer requires confirmed opt-in already, with its confirmation email set up.
func TestAContactCreatedAfterConfirmedOptInIsUnconfirmed(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)

	// test writes: a Contact created while the policy is on is the operation under test.
	created, err := owner.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("late.comer@example.org")}, siteapi.SiteContactsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)})
	require.NoError(t, err)

	decision, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.SqConfirmerID),
		eligibility.CheckInput{Channel: channels.Email, Destination: "late.comer@example.org", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	audience := emailAudienceOf(t, env, fixtures.SqConfirmerID)
	assert.Equal(t, skipreason.NoConfirmation, decision.Reason)
	assert.NotContains(t, audience, testhelper.Key(created.ID))
}

// Turning it on while it is on grandfathers nobody who came since; turning it off keeps every
// Confirmation, and is one Audit entry with none recorded.
func TestASwitchToTheStateTheWorkspaceIsInChangesNothingAndOffKeepsTheConfirmations(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	confirmationIDs := func() []int64 {
		ids, err := env.Unscoped.Confirmation.Query().Where(confirmation.WorkspaceID(fixtures.SqConfirmerID)).IDs(t.Context())
		require.NoError(t, err)
		return ids
	}
	confirmed := confirmationIDs()
	require.NotEmpty(t, confirmed, "the Workspace holds a Confirmation")

	again, err := setConfirmedOptInIn(t, owner, fixtures.SqConfirmerID, true)
	require.NoError(t, err)
	afterAgain := confirmationIDs()
	off, err := setConfirmedOptInIn(t, owner, fixtures.SqConfirmerID, false)
	require.NoError(t, err)
	afterOff := confirmationIDs()

	assert.True(t, again.Enabled)
	assert.ElementsMatch(t, confirmed, afterAgain, "nobody who came since is grandfathered")
	assert.False(t, off.Enabled)
	assert.ElementsMatch(t, confirmed, afterOff, "off keeps every Confirmation")

	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry),
		func(e *events.AuditEntry, _ int) bool { return e.Action == auditaction.WorkspaceUpdate })
	switches := lo.Map(entries, func(e *events.AuditEntry, _ int) any { return e.Diff["require_confirmed_opt_in"] })
	require.Equal(t, []any{map[string]any{"from": true, "to": false}}, switches,
		"off alone: the repeat of on is not recorded")
	diff, err := json.Marshal(entries[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"require_confirmed_opt_in":{"from":true,"to":false},"confirmations_recorded":0}`, string(diff))
}
