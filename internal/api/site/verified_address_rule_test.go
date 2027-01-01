package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// emailAudienceOf is the Contacts an email Broadcast of the Workspace reaches now.
func emailAudienceOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	audience, err := eligibility.BroadcastAudience(channels.Email, 0, 0, false)
	require.NoError(t, err)
	ids, err := scoped.New(env.DB, workspaceID).Contact().Query().Where(audience).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// verifiedOf is the Contacts of the Workspace whose address something verified.
func verifiedOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	rows, err := scoped.New(env.DB, workspaceID).Contact().Query().All(t.Context())
	require.NoError(t, err)
	return lo.FilterMap(rows, func(c *ent.Contact, _ int) (int64, bool) { return c.ID, c.EmailVerifiedAt != nil })
}

// Turning the rule on verifies nobody (ADR 0428) and needs no confirmation email where no live form asks
// for an email: FormsMessage has none set up, and of its two Contacts the next Broadcast reaches only the
// one whose address was verified already. The change is one Audit entry.
func TestAnOwnerTurnsTheVerifiedAddressRuleOnAndNobodyBecomesVerified(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: eid(fixtures.FormsMessageID)}
	form := &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: true}

	rule, err := owner.SiteWorkspacesSetVerifiedAddressRule(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, rule.RequireVerifiedAddress)
	workspace := scoped.New(env.DB, fixtures.FormsMessageID)
	unverified, err := eligibility.New().Check(t.Context(), workspace, eligibility.CheckInput{
		Channel: channels.Email, Destination: fixtures.ContactFormsMessageUnverifiedEmail, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.AddressNotVerified}, unverified)
	audience, verified := emailAudienceOf(t, env, fixtures.FormsMessageID), verifiedOf(t, env, fixtures.FormsMessageID)
	assert.Equal(t, []int64{fixtures.ContactFormsMessageVerifiedID}, audience)
	assert.Equal(t, []int64{fixtures.ContactFormsMessageVerifiedID}, verified, "nobody is verified by it")
	confirmations, err := workspace.Confirmation().Query().IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, confirmations, "and no consent is recorded")
	verifications := env.QueuedMessages(t, systemevent.EmailVerified)
	assert.Empty(t, verifications)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, actions)
	assert.Equal(t, map[string]any{"from": false, "to": true}, entries[0].Diff["require_verified_address"])
}

// Off, an address nothing verified is mailed: Vantage's unconfirmed Contact joins the two that were reached
// with the rule on.
func TestTurningTheVerifiedAddressRuleOffHoldsNobodyBackForIt(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: eid(fixtures.VantageID)}
	form := &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: false}

	rule, err := vera.SiteWorkspacesSetVerifiedAddressRule(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, rule.RequireVerifiedAddress)
	audience := emailAudienceOf(t, env, fixtures.VantageID)
	assert.ElementsMatch(t, []int64{fixtures.VantageReachableID, fixtures.VantageOptedOutAutomationID, fixtures.VantageUnconfirmedID}, audience)
}

func TestSettingTheVerifiedAddressRuleItHasRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: true}

	rule, err := john.SiteWorkspacesSetVerifiedAddressRule(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, rule.RequireVerifiedAddress)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Empty(t, entries)
}

func TestAMemberReadsTheVerifiedAddressRule(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesGetVerifiedAddressRuleParams{WorkspaceID: eid(fixtures.AcmeID)}

	rule, err := mary.SiteWorkspacesGetVerifiedAddressRule(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, rule.RequireVerifiedAddress)
	assert.True(t, rule.HeldBackAt.Null)
}

func TestAMemberCannotChangeTheVerifiedAddressRule(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: false}

	_, err := mary.SiteWorkspacesSetVerifiedAddressRule(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	workspace, err := env.DB.Workspace.Get(t.Context(), fixtures.AcmeID)
	require.NoError(t, err)
	assert.True(t, workspace.RequireVerifiedAddress)
}

// A Workspace whose rule the upgrade left off reads it beside the switch until someone decides.
func TestAWorkspaceTheUpgradeHeldBackReadsItBesideTheSwitch(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteWorkspacesGetVerifiedAddressRuleParams{WorkspaceID: eid(fixtures.FormsHeldBackID)}

	rule, err := owner.SiteWorkspacesGetVerifiedAddressRule(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, rule.RequireVerifiedAddress)
	heldBackAt := time.Time(rule.HeldBackAt.Value).UTC()
	assert.Equal(t, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), heldBackAt)
}

// Needs attention tells a Workspace the upgrade held back, FormsHeldBack, and still does once its
// confirmation email is set up, as Heldready's is: the email is the first step and the switch the second. A
// Workspace that turned the rule off itself is told nothing, nor is one with the rule on: FormsMessage and
// FormsReady have it off without the mark of the upgrade, FormsUnset has the mark and the rule on.
func TestOnlyAWorkspaceTheUpgradeHeldBackIsToldToTurnTheRuleOn(t *testing.T) {
	told := []siteapi.AttentionSeverity{siteapi.AttentionSeverityNotice}
	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		want        []siteapi.AttentionSeverity
	}{
		"held back": {fixtures.SqOwnerEmail, fixtures.FormsHeldBackID, told},
		"held back, with the confirmation email set up": {fixtures.ForktonOwnerFernEmail, fixtures.HeldreadyID, told},
		"off by its own choice":                         {fixtures.SqOwnerEmail, fixtures.FormsMessageID, []siteapi.AttentionSeverity{}},
		"off, with the confirmation email set up":       {fixtures.SqOwnerEmail, fixtures.FormsReadyID, []siteapi.AttentionSeverity{}},
		"on, with the mark left":                        {fixtures.SqOwnerEmail, fixtures.FormsUnsetID, []siteapi.AttentionSeverity{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(tc.workspaceID)}

			attention, err := owner.SiteAttentionGet(t.Context(), params)

			require.NoError(t, err)
			heldBack := lo.FilterMap(attention.Items, func(i siteapi.SiteAttentionItem, _ int) (siteapi.AttentionSeverity, bool) {
				return i.Severity, i.Kind == siteapi.AttentionKindVerifiedAddressRuleHeldBack
			})
			assert.Equal(t, tc.want, heldBack)
		})
	}
}

// Turning the rule on decides what the upgrade left open, and so does a save that keeps it off: the mark
// Needs attention reads is gone.
func TestSettingTheVerifiedAddressRuleTheUpgradeHeldBackDecidesIt(t *testing.T) {
	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		on          bool
	}{
		"turned on": {fixtures.ForktonOwnerFernEmail, fixtures.HeldreadyID, true},
		"kept off":  {fixtures.SqOwnerEmail, fixtures.FormsHeldBackID, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: eid(tc.workspaceID)}
			form := &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: tc.on}

			rule, err := owner.SiteWorkspacesSetVerifiedAddressRule(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.on, rule.RequireVerifiedAddress)
			assert.True(t, rule.HeldBackAt.Null)
		})
	}
}
