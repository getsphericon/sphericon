package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

func integrationIDs(items []siteapi.SiteIntegrationResource) []int64 {
	return lo.Map(items, func(i siteapi.SiteIntegrationResource, _ int) int64 { return testhelper.Key(i.ID) })
}

// deleteIntegrationOf deletes the Integration id of the Workspace as c: nil, or the refusal.
func deleteIntegrationOf(t *testing.T, c *siteapi.Client, ws siteapi.EntityID, id int64) error {
	t.Helper()
	// test writes: the Integration delete is the operation under test: every caller asserts its refusal while live work uses it or the archive when only history does
	return c.SiteIntegrationsDelete(t.Context(), siteapi.SiteIntegrationsDeleteParams{WorkspaceID: ws, IntegrationID: idStr(id)})
}

// A deleted Integration is discarded, not removed (ADR 0049), and the delete is recorded in the
// Audit log with its actor.
func TestSiteIntegrationsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierPostmarkID)}

	err := cora.SiteIntegrationsDelete(t.Context(), params)

	require.NoError(t, err)
	deleted, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierPostmarkID)
	require.NoError(t, err)
	assert.NotNil(t, deleted.DiscardedAt)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := auditActions(entries)
	assert.Equal(t, []auditaction.Action{"integration.discard"}, actions)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
}

// The list holds the Workspace's kept senders by id, without the deleted ones.
func TestSiteIntegrationsList(t *testing.T) {
	env := testhelper.Setup(t)
	pam := env.SiteActor(t, fixtures.PapermillOwnerEmail)
	params := siteapi.SiteIntegrationsListParams{WorkspaceID: eid(fixtures.PapermillID)}

	senders, err := pam.SiteIntegrationsList(t.Context(), params)

	require.NoError(t, err)
	ids := integrationIDs(senders)
	assert.Equal(t, []int64{fixtures.IntegrationPapermillPaperID, fixtures.IntegrationPapermillJournalID, fixtures.IntegrationPapermillInboxID}, ids)
}

// A deleted one stays readable by its id, marked deleted.
func TestSiteIntegrationsGetOfADeletedOne(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierDeletedID)}

	deleted, err := cora.SiteIntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.IntegrationCourierDeletedName, deleted.Name)
	assert.False(t, deleted.DiscardedAt.IsNull())
}

func TestSiteIntegrationsDeleteAgainChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierDeletedID)}

	err := cora.SiteIntegrationsDelete(t.Context(), params)

	require.NoError(t, err)
	deleted, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierDeletedID)
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), deleted.DiscardedAt.UTC())
}

func TestSiteIntegrationsDeleteRefusesAnotherWorkspacesOne(t *testing.T) {
	env := testhelper.Setup(t)
	pam := env.SiteActor(t, fixtures.PapermillOwnerEmail)
	params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.PapermillID), IntegrationID: eid(fixtures.IntegrationCourierPostmarkID)}

	err := pam.SiteIntegrationsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	kept, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierPostmarkID)
	require.NoError(t, err)
	assert.Nil(t, kept.DiscardedAt)
}

// Deleting the default leaves its Channel with no default until someone picks one.
func TestSiteIntegrationsDeletingTheDefaultLeavesTheChannelWithout(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierDefaultID)}

	err := cora.SiteIntegrationsDelete(t.Context(), params)

	require.NoError(t, err)
	deleted, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierDefaultID)
	require.NoError(t, err)
	assert.False(t, deleted.IsDefault)
	defaults := courierEmailDefaults(t, env)
	assert.Empty(t, defaults)
}

// A deleted Integration is read, never changed (ADR 0100).
func TestSiteIntegrationsDeletedOneIsReadOnly(t *testing.T) {
	workspace, id := eid(fixtures.CourierID), eid(fixtures.IntegrationCourierDeletedID)
	for name, change := range map[string]func(context.Context, *siteapi.Client) error{
		"rename": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Renamed")}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: id})
			return err
		},
		"make the default": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(true)}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: id})
			return err
		},
		"rotate the key": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsCreateKeyRotation(ctx, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: workspace, IntegrationID: id})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)

			err := change(t.Context(), cora)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierDeletedID)
			require.NoError(t, err)
			assert.Equal(t, fixtures.IntegrationCourierDeletedName, stored.Name)
			assert.False(t, stored.IsDefault)
			assert.Equal(t, fixtures.IntegrationCourierDeletedIngestKey, stored.IngestKey)
		})
	}
}

// A sent Broadcast's report keeps naming the Integration it went through after that Integration
// is deleted.
func TestSiteSentBroadcastStillNamesItsDeletedIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSentViaArchivedIntegrationID)}

	broadcast, err := john.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeArchivedID)), broadcast.IntegrationID)
}

// An empty stored definition means no Steps to Publish, Needs attention and removal alike: the
// Automation can be published, needs no attention and does not hold the disabled Integration, which
// it does not name. Publish judges only a version it makes live, so the empty one here is a draft.
func TestAnEmptyStoredDefinitionPublishes(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.DrafteryOwnerDoraEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.DrafteryID), AutomationID: eid(fixtures.AutomationDrafteryOnConfirmedID)}
	revision := env.AutomationRevision(t.Context(), t, fixtures.AutomationDrafteryOnConfirmedID)
	form := &siteapi.RevisionInput{Revision: siteapi.Revision(revision)}

	published, err := dora.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.AutomationDrafteryOnConfirmedID), published.ID)
	stored, err := env.Unscoped.Automation.Get(t.Context(), fixtures.AutomationDrafteryOnConfirmedID)
	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateActive, stored.ActivityState)
	version, err := env.Unscoped.AutomationVersion.Get(t.Context(), fixtures.AutomationDrafteryOnConfirmedVersionID)
	require.NoError(t, err)
	assert.Equal(t, definitionstate.PublicationStateLive, version.PublicationState)
}

func TestAnEmptyStoredDefinitionNeedsNoAttention(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.MeridianID)}

	attention, err := mona.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	_, needsAttention := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindAutomationCannotSend, fixtures.AutomationMeridianEmptyID)
	assert.False(t, needsAttention)
}

func TestAnEmptyStoredDefinitionHoldsNoIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.MeridianID), IntegrationID: eid(fixtures.IntegrationMeridianDisabledID)}

	err := mona.SiteIntegrationsDelete(t.Context(), params)

	require.NoError(t, err)
	deleted, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationMeridianDisabledID)
	require.NoError(t, err)
	assert.NotNil(t, deleted.DiscardedAt)
}
