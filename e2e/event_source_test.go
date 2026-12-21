//go:build e2e

package e2e

import (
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
	require.Contains(t, entry.Capabilities, siteapi.ProviderCapabilityEventSource)
	require.Equal(t, siteapi.ProviderSetupEventSource, entry.Setup)
	require.NotEmpty(t, entry.IconURL.Value)
	require.NotEmpty(t, entry.SetupInstructions.Value)

	claimSender := w.connectEventSource(platform)
	sender := w.declareServerOnly(platform, claimSender)
	claimSender.deliver(`{"id":"stale","operation":"track","visitor":"returning-visitor","name":"Rejected"}`, http.StatusUnauthorized)
	email := w.NewRecipient()
	sender.deliver(`{"id":"track-1","operation":"track","visitor":"returning-visitor","name":"Before outage"}`, http.StatusOK)
	sender.deliver(fmt.Sprintf(`{"id":"identify-1","operation":"identify","visitor":"returning-visitor","person":"returning-person","email":%q}`, email), http.StatusOK)
	before := w.readEventSource(platform)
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

	env.cdp.offline.Store(true)
	t.Cleanup(func() { env.cdp.offline.Store(false) })
	const recovery = `{"id":"track-2","operation":"track","visitor":"returning-visitor","name":"After outage"}`
	sender.deliver(recovery, http.StatusServiceUnavailable)
	unavailable := w.eventSourceCatalog(platform)
	require.Equal(t, siteapi.ProviderSetupExecutorUnavailable, unavailable.Setup)
	require.Equal(t, entry.DisplayName, unavailable.DisplayName)
	sender.deliver(recovery, http.StatusServiceUnavailable)
	during := w.readEventSource(platform)
	require.Equal(t, before.InputID, during.InputID)
	require.Equal(t, before.LastDeliveredAt, during.LastDeliveredAt)

	env.cdp.offline.Store(false)
	require.Equal(t, siteapi.ProviderSetupEventSource, w.eventSourceCatalog(platform).Setup)
	sender.deliver(recovery, http.StatusOK)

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
	require.ElementsMatch(t, []string{"Before outage", "After outage"}, actions)

	env.cdp.offline.Store(true)
	require.Equal(t, siteapi.ProviderSetupExecutorUnavailable, w.eventSourceCatalog(platform).Setup)
	w.disconnectEventSource(platform)
	require.True(t, w.readEventSource(platform).KeyPrefix.Null)
	env.cdp.offline.Store(false)
	require.Equal(t, siteapi.ProviderSetupEventSource, w.eventSourceCatalog(platform).Setup)
	sender.deliver(recovery, http.StatusUnauthorized)
}
