package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func setVerifiedAddressRule(t *testing.T, c *siteapi.Client, workspaceID int64, on bool) (*siteapi.SiteVerifiedAddressRuleResource, error) {
	t.Helper()
	// test writes: the switch is the operation under test: every caller asserts what it changes or refuses
	return c.SiteWorkspacesSetVerifiedAddressRule(t.Context(), &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: on},
		siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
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

// verifiedOf is the Contacts of the Workspace whose address something verified.
func verifiedOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	rows, err := env.DB.Scoped(workspaceID).Contact().Query().All(t.Context())
	require.NoError(t, err)
	return lo.FilterMap(rows, func(c *ent.Contact, _ int) (int64, bool) { return c.ID, c.EmailVerifiedAt != nil })
}

// Turning the rule on verifies nobody (ADR 0428) and needs no confirmation email where no live form asks
// for an email: FormsMessage has none set up, and its next Broadcast reaches only the address verified
// already. The change is one Audit entry.
func TestAnOwnerTurnsTheVerifiedAddressRuleOnAndNobodyBecomesVerified(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	before := emailAudienceOf(t, env, fixtures.FormsMessageID)

	set, err := setVerifiedAddressRule(t, owner, fixtures.FormsMessageID, true)
	require.NoError(t, err)

	after, verified := emailAudienceOf(t, env, fixtures.FormsMessageID), verifiedOf(t, env, fixtures.FormsMessageID)
	confirmations := env.DB.Scoped(fixtures.FormsMessageID).Confirmation().Query().IDsX(t.Context())
	verifications := env.QueuedMessages(t, systemevent.EmailVerified)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.True(t, set.RequireVerifiedAddress)
	assert.ElementsMatch(t, []int64{fixtures.ContactFormsMessageVerifiedID, fixtures.ContactFormsMessageUnverifiedID}, before)
	assert.Equal(t, []int64{fixtures.ContactFormsMessageVerifiedID}, after)
	assert.Equal(t, []int64{fixtures.ContactFormsMessageVerifiedID}, verified, "nobody is verified by it")
	assert.Empty(t, confirmations, "and no consent is recorded")
	assert.Empty(t, verifications)
	assert.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, auditActions(entries))
	assert.Equal(t, map[string]any{"from": false, "to": true}, entries[0].Diff["require_verified_address"])
}

// Off, an address its server says is not verified is mailed as before.
func TestTurningTheVerifiedAddressRuleOffHoldsNobodyBackForIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	before := emailAudienceOf(t, env, fixtures.VantageID)

	set, err := setVerifiedAddressRule(t, owner, fixtures.VantageID, false)
	require.NoError(t, err)

	after := emailAudienceOf(t, env, fixtures.VantageID)
	assert.False(t, set.RequireVerifiedAddress)
	assert.ElementsMatch(t, []int64{fixtures.VantageReachableID, fixtures.VantageOptedOutAutomationID}, before)
	assert.ElementsMatch(t, []int64{fixtures.VantageReachableID, fixtures.VantageOptedOutAutomationID, fixtures.VantageUnconfirmedID}, after)
}

func TestSettingTheVerifiedAddressRuleItHasRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := setVerifiedAddressRule(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmeID, true)
	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)

	assert.Empty(t, entries)
}

func TestAMemberReadsTheVerifiedAddressRuleAndCannotChangeIt(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	read, err := member.SiteWorkspacesGetVerifiedAddressRule(t.Context(),
		siteapi.SiteWorkspacesGetVerifiedAddressRuleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	_, refused := setVerifiedAddressRule(t, member, fixtures.AcmeID, false)

	assert.True(t, read.RequireVerifiedAddress)
	testhelper.SiteRefusal(t, refused, http.StatusForbidden)
	assert.True(t, env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).RequireVerifiedAddress)
}

// heldBackItem is the item of the rule an upgrade left off, if the Workspace has one.
func heldBackItem(t *testing.T, c *siteapi.Client, workspaceID int64) (siteapi.SiteAttentionItem, bool) {
	t.Helper()
	return lo.Find(attentionOf(t, c, testhelper.EID[siteapi.EntityID](workspaceID)), func(i siteapi.SiteAttentionItem) bool {
		return i.Kind == siteapi.AttentionKindVerifiedAddressRuleHeldBack
	})
}

// A Workspace whose rule the upgrade left off, FormsHeldBack, reads it in Needs attention and beside the
// switch until someone decides: the confirmation email is the first step and the switch the second.
func TestAWorkspaceTheUpgradeHeldBackIsToldUntilItTurnsTheRuleOn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteWorkspacesGetVerifiedAddressRuleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.FormsHeldBackID)}

	told, found := heldBackItem(t, owner, fixtures.FormsHeldBackID)
	read, err := owner.SiteWorkspacesGetVerifiedAddressRule(t.Context(), params)
	require.NoError(t, err)
	_, err = setUpConfirmationEmailIn(t, owner, fixtures.FormsHeldBackID, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: "hello@formsheldback.test"})
	require.NoError(t, err)
	_, foundWithEmail := heldBackItem(t, owner, fixtures.FormsHeldBackID)
	decided, err := setVerifiedAddressRule(t, owner, fixtures.FormsHeldBackID, true)
	require.NoError(t, err)
	_, foundWithRule := heldBackItem(t, owner, fixtures.FormsHeldBackID)

	assert.True(t, found)
	assert.Equal(t, siteapi.AttentionSeverityNotice, told.Severity)
	assert.False(t, read.RequireVerifiedAddress)
	assert.False(t, read.HeldBackAt.Null)
	assert.True(t, foundWithEmail, "the switch is the second step")
	assert.True(t, decided.RequireVerifiedAddress)
	assert.True(t, decided.HeldBackAt.Null)
	assert.False(t, foundWithRule)
}

// A save that keeps the rule off is a decision too.
func TestAWorkspaceTheUpgradeHeldBackMayKeepTheRuleOff(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)

	_, before := heldBackItem(t, owner, fixtures.FormsHeldBackID)
	decided, err := setVerifiedAddressRule(t, owner, fixtures.FormsHeldBackID, false)
	require.NoError(t, err)
	_, after := heldBackItem(t, owner, fixtures.FormsHeldBackID)

	assert.True(t, before)
	assert.False(t, decided.RequireVerifiedAddress)
	assert.True(t, decided.HeldBackAt.Null)
	assert.False(t, after)
}

// A Workspace that turned the rule off itself is told nothing, nor is one with the rule on: FormsMessage and
// FormsReady have it off without the mark of the upgrade, FormsUnset has the mark and the rule on.
func TestAWorkspaceThatTurnedTheRuleOffItselfOrHasItOnIsNotTold(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)

	for _, id := range []int64{fixtures.FormsMessageID, fixtures.FormsReadyID, fixtures.FormsUnsetID} {
		_, found := heldBackItem(t, owner, id)
		assert.False(t, found, id)
	}
}
