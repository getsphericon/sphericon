//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/getsphericon/integrations/examples/examplecdp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

func TestEventSourceRecoversWhenItsExecutorReturns(t *testing.T) {
	w := env.NewWorkspace(t)
	platform := examplecdp.ID
	entry := w.eventSourceCatalog(platform)
	require.Equal(t, "Example CDP", entry.DisplayName)
	require.True(t, entry.DataSource.Value.ReceiveEvents.IsSet())
	require.Equal(t, siteapi.ProviderSetupEventSource, entry.Setup)
	require.NotEmpty(t, entry.IconURL.Value)
	require.NotEmpty(t, entry.SetupInstructions.Value)

	website := w.connectEventSource(platform, "Website")
	claimSender := w.connectEventSource(platform, "Backend")
	sender := w.declareServerOnly(claimSender)
	require.NotEqual(t, website.key, sender.key)
	webBefore := w.readEventSource(website.inputID)
	require.False(t, webBefore.ServerOnly)
	require.Equal(t, webBefore.ID, w.readEventSource(sender.inputID).ID)
	claimSender.deliver(`{"id":"stale","operation":"track","visitor":"returning-visitor","name":"Rejected"}`, http.StatusUnauthorized)
	email := w.NewRecipient()
	const websiteBatch = `{"records":[{"id":"track-1","operation":"track","visitor":"returning-visitor","name":"Website view"},{"id":"refused","operation":"unknown"}],"private":"never-shown"}`
	website.deliver(websiteBatch, http.StatusOK)
	website.deliver(websiteBatch, http.StatusOK)
	sender.deliver(`{"id":"track-1","operation":"track","visitor":"returning-visitor","name":"Before outage"}`, http.StatusOK)
	sender.deliver(fmt.Sprintf(`{"id":"identify-1","operation":"identify","visitor":"returning-visitor","person":"returning-person","email":%q}`, email), http.StatusOK)
	before := w.readEventSource(sender.inputID)
	require.True(t, before.ServerOnly)
	require.False(t, before.LastDeliveredAt.Null)
	require.False(t, before.KeyLastUsedAt.Null)
	require.True(t, before.KeyExpiresAt.Null)
	prior, found, err := w.contactExport(email)
	require.NoError(t, err)
	require.True(t, found)
	visitor, found := lo.Find(prior.Visitors, func(v externalapi.ContactExportVisitor) bool {
		return v.Namespace == platform && v.VisitorID == "returning-visitor"
	})
	require.True(t, found)

	claimedEmail := w.NewRecipient()
	website.deliver(fmt.Sprintf(`{"id":"website-claim","operation":"identify","person":"returning-person","email":%q}`, claimedEmail), http.StatusOK)
	claimed, err := w.site.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{
		WorkspaceID: w.workspaceID, Search: siteapi.NewOptString(claimedEmail),
	})
	require.NoError(t, err)
	require.Empty(t, claimed.Items)

	activity, err := w.site.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
		WorkspaceID: w.workspaceID, InputID: siteapi.NewOptEntityID(website.inputID),
	})
	require.NoError(t, err)
	require.ElementsMatch(t, []siteapi.SiteTrackingOutcome{
		siteapi.SiteTrackingOutcomeAccepted, siteapi.SiteTrackingOutcomeRejected,
		siteapi.SiteTrackingOutcomeDuplicate, siteapi.SiteTrackingOutcomeRejected,
		siteapi.SiteTrackingOutcomeAccepted,
	}, lo.Map(activity.Items, func(item siteapi.SiteTrackingAttempt, _ int) siteapi.SiteTrackingOutcome {
		return item.Outcome
	}))
	raw, err := json.Marshal(activity.Items)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "never-shown")
	require.NotContains(t, string(raw), website.key)

	env.cdp.offline.Store(true)
	t.Cleanup(func() { env.cdp.offline.Store(false) })
	const recovery = `{"id":"track-2","operation":"track","visitor":"returning-visitor","name":"After outage"}`
	sender.deliver(recovery, http.StatusServiceUnavailable)
	unavailable := w.eventSourceCatalog(platform)
	require.Equal(t, siteapi.ProviderSetupExecutorUnavailable, unavailable.Setup)
	require.Equal(t, entry.DisplayName, unavailable.DisplayName)
	sender.deliver(recovery, http.StatusServiceUnavailable)
	during := w.readEventSource(sender.inputID)
	require.Equal(t, before.InputID, during.InputID)
	require.Equal(t, before.LastDeliveredAt, during.LastDeliveredAt)
	require.Equal(t, before.KeyPrefix, during.KeyPrefix)
	require.Equal(t, before.InputName, during.InputName)
	require.Equal(t, before.ServerOnly, during.ServerOnly)
	website.deliver(websiteBatch, http.StatusServiceUnavailable)

	env.cdp.offline.Store(false)
	require.Equal(t, siteapi.ProviderSetupEventSource, w.eventSourceCatalog(platform).Setup)
	sender.deliver(recovery, http.StatusOK)
	sender.deliver(recovery, http.StatusOK)
	website.deliver(websiteBatch, http.StatusOK)
	require.Equal(t, webBefore.KeyPrefix, w.readEventSource(website.inputID).KeyPrefix)

	doc, found, err := w.contactExport(email)
	require.NoError(t, err)
	require.True(t, found)
	bound := lo.FilterMap(doc.Visitors, func(v externalapi.ContactExportVisitor, _ int) (externalapi.EntityID, bool) {
		return v.ID, v.Namespace == platform && v.VisitorID == visitor.VisitorID
	})
	require.Equal(t, []externalapi.EntityID{visitor.ID}, bound)
	actions := lo.FilterMap(doc.Events, func(event externalapi.ContactExportEvent, _ int) (string, bool) {
		return event.Action, event.VisitorNamespace.Value == platform
	})
	require.ElementsMatch(t, []string{"Website view", "Before outage", "After outage"}, actions)

	env.cdp.offline.Store(true)
	require.Equal(t, siteapi.ProviderSetupExecutorUnavailable, w.eventSourceCatalog(platform).Setup)
	w.disconnectEventSource(sender)
	require.True(t, w.readEventSource(sender.inputID).KeyPrefix.Null)
	env.cdp.offline.Store(false)
	require.Equal(t, siteapi.ProviderSetupEventSource, w.eventSourceCatalog(platform).Setup)
	sender.deliver(recovery, http.StatusUnauthorized)
	website.deliver(websiteBatch, http.StatusOK)
}
