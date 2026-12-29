package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func listIntegrations(t *testing.T, c *siteapi.Client) []siteapi.SiteIntegrationResource {
	t.Helper()
	list, err := c.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	return list
}

func integrationIDs(items []siteapi.SiteIntegrationResource) []int64 {
	return lo.Map(items, func(i siteapi.SiteIntegrationResource, _ int) int64 { return testhelper.Key(i.ID) })
}

func deleteIntegration(t *testing.T, c *siteapi.Client, id int64) error {
	t.Helper()
	return deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), id)
}

// deleteIntegrationOf deletes the Integration id of the Workspace as c: nil, or the refusal.
func deleteIntegrationOf(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, id int64) error {
	t.Helper()
	// test writes: the Integration delete is the operation under test: every caller asserts its refusal while live work uses it or the archive when only history does
	return c.SiteIntegrationsDelete(t.Context(), siteapi.SiteIntegrationsDeleteParams{WorkspaceID: ws, IntegrationID: idStr(id)})
}

// A deleted Integration is discarded, not removed physically (ADR 0049): it leaves the list for
// good and stays readable by id, marked deleted. Deleting it again changes nothing.
func TestSiteIntegrationsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.IntegrationAcmeSesID)

	deleteErr := deleteIntegration(t, c, id)
	require.NoError(t, deleteErr)

	listed := integrationIDs(listIntegrations(t, c))
	assert.NotContains(t, listed, id)
	assert.NotContains(t, listed, int64(fixtures.IntegrationAcmeArchivedID))
	assert.Contains(t, listed, int64(fixtures.IntegrationAcmeDefaultID))

	opened, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: idStr(id)})
	require.NoError(t, err)
	assert.False(t, opened.DiscardedAt.IsNull())

	againErr := deleteIntegration(t, c, id)
	require.NoError(t, againErr, "deleting it again changes nothing")
	testhelper.SiteRefusal(t, deleteIntegration(t, c, 999999), http.StatusNotFound)
}

// Deleting the default Integration clears its default flag: the channel is left with no default
// until someone picks one. Umbrella has no live Broadcast or Automation, so nothing refuses the
// delete. Sam is the Umbrella admin whose Second factor satisfies its Two-factor requirement.
func TestSiteIntegrationsDeletingTheDefaultLeavesTheChannelWithout(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	ctx := t.Context()
	id := idStr(fixtures.IntegrationUmbrellaDefaultID)
	const workspace = fixtures.UmbrellaID

	err := c.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspace), IntegrationID: id})
	require.NoError(t, err)

	deleted, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspace), IntegrationID: id})
	require.NoError(t, err)
	assert.False(t, deleted.IsDefault)

	list, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspace)})
	require.NoError(t, err)
	defaults := lo.Filter(list, func(i siteapi.SiteIntegrationResource, _ int) bool { return i.IsDefault })
	assert.Empty(t, defaults)
}

// A deleted Integration is read, never changed (ADR 0100): an edit, a promotion to the default and
// a new hook key answer 404, and Get still answers.
func TestSiteIntegrationsDeletedOneIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := idStr(fixtures.IntegrationAcmeArchivedID)
	path := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id}

	_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed")}, path)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(true)}, path)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	_, err = rotateIntegrationKey(ctx, t, c, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	row, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id})
	require.NoError(t, err)
	assert.Equal(t, "Old relay (archived)", row.Name, "the refused edit left it as it was")
}

// A sent Broadcast's report keeps naming the Integration it went through after that Integration
// is deleted, and the Integration is still readable by id.
func TestSiteSentBroadcastStillNamesItsDeletedIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	b, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentViaArchivedIntegrationID)})
	require.NoError(t, err)
	id, named := b.IntegrationID.Get()
	require.True(t, named)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeArchivedID), id)

	row, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id})
	require.NoError(t, err)
	assert.Equal(t, "Old relay (archived)", row.Name)
	assert.False(t, row.DiscardedAt.IsNull())
}

// The delete is recorded in the Audit log with its actor.
func TestSiteIntegrationsDeleteIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	deleteErr := deleteIntegration(t, c, fixtures.IntegrationAcmeSesID)
	require.NoError(t, deleteErr)

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	assert.Equal(t, []auditaction.Action{"integration.discard"}, actions)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
}

// Deleting, like every other write, needs an Owner or an Admin.
func TestSiteIntegrationsDeleteNeedsAnOwnerOrAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	testhelper.SiteRefusal(t, deleteIntegration(t, member, fixtures.IntegrationAcmeSesID), http.StatusForbidden)
}

// A stored empty definition means no Steps to Publish and Needs attention. Removal must make
// the same decision: this Automation does not need the disabled Integration nothing names.
func TestAnEmptyStoredDefinitionAllowsPublishingAndRemovingItsUnusedIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.MeridianID)
	c := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	_, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(idStr(fixtures.AutomationMeridianEmptyID))))}, siteapi.SiteAutomationsPublishParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.MeridianID), AutomationID: idStr(fixtures.AutomationMeridianEmptyID),
	})
	require.NoError(t, err)
	items := attentionOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.MeridianID))
	_, needsAttention := testhelper.AttentionItemAbout(items, siteapi.AttentionKindAutomationCannotSend, fixtures.AutomationMeridianEmptyID)
	assert.False(t, needsAttention, "no Step sends through the disabled Integration")

	require.NoError(t, testhelper.Module[*integrationdeletion.UseCase](env).Delete(ctx, s, fixtures.IntegrationMeridianDisabledID), "an empty stored definition must not disagree with Publish")
	deleted, err := testhelper.Module[*integrations.Module](env).Get(ctx, s, fixtures.IntegrationMeridianDisabledID)
	require.NoError(t, err)
	assert.NotNil(t, deleted.DiscardedAt)
}
