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

// Turning the rule on verifies nobody (ADR 0428) and needs no confirmation email: Acme has none set up,
// and its next Broadcast reaches only the addresses verified already. The change is one Audit entry.
func TestAnAdminTurnsTheVerifiedAddressRuleOnAndNobodyBecomesVerified(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	before, verified := emailAudienceOf(t, env, fixtures.AcmeID), verifiedOf(t, env, fixtures.AcmeID)
	confirmations := env.DB.Scoped(fixtures.AcmeID).Confirmation().Query().IDsX(t.Context())

	set, err := setVerifiedAddressRule(t, admin, fixtures.AcmeID, true)
	require.NoError(t, err)

	after, verifiedAfter := emailAudienceOf(t, env, fixtures.AcmeID), verifiedOf(t, env, fixtures.AcmeID)
	confirmationsAfter := env.DB.Scoped(fixtures.AcmeID).Confirmation().Query().IDsX(t.Context())
	verifications := env.QueuedMessages(t, systemevent.EmailVerified)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.True(t, set.RequireVerifiedAddress)
	assert.Contains(t, before, int64(fixtures.ContactEmmaID), "an unverified address is reached until then")
	assert.Equal(t, []int64{fixtures.ContactPaymentFailedID}, after)
	assert.ElementsMatch(t, verified, verifiedAfter, "nobody is verified by it")
	assert.ElementsMatch(t, confirmations, confirmationsAfter, "and no consent is recorded")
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

	_, err := setVerifiedAddressRule(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmeID, false)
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
	_, refused := setVerifiedAddressRule(t, member, fixtures.AcmeID, true)

	assert.False(t, read.RequireVerifiedAddress)
	testhelper.SiteRefusal(t, refused, http.StatusForbidden)
	assert.False(t, env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).RequireVerifiedAddress)
}
