//go:build e2e

package e2e

import (
	"net/http"
	"strings"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

type eventSourceSender struct {
	w        *Workspace
	url, key string
	inputID  siteapi.EntityID
}

func (w *Workspace) eventSourceCatalog(platform string) siteapi.SiteProviderCatalogEntry {
	w.t.Helper()
	catalog, err := w.site.SiteConnectionsCatalog(w.t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err)
	entry, found := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool { return e.ProviderID == platform })
	require.True(w.t, found, "Event source catalog does not show %q", platform)
	return entry
}

func (w *Workspace) connectEventSource(platform string, name siteapi.EventSourceInputLabel) eventSourceSender {
	w.t.Helper()
	issued, err := w.site.SiteEventSourcesAddInput(w.t.Context(), &siteapi.SiteCreateEventSourceInput{Name: name}, siteapi.SiteEventSourcesAddInputParams{
		WorkspaceID: w.workspaceID, Platform: platform,
	})
	require.NoError(w.t, err)
	require.NotEmpty(w.t, issued.Key)
	require.Equal(w.t, string(name), issued.Resource.InputName)
	return eventSourceSender{w: w, url: w.env.BaseURL + "/sources/" + issued.Resource.Platform, key: issued.Key, inputID: issued.Resource.InputID}
}

func (w *Workspace) declareServerOnly(sender eventSourceSender) eventSourceSender {
	w.t.Helper()
	input := w.readEventSource(sender.inputID)
	updated, err := w.site.SiteEventSourcesUpdate(w.t.Context(),
		&siteapi.SiteUpdateEventSourceInput{Name: siteapi.EventSourceInputLabel(input.InputName), ServerOnly: true},
		siteapi.SiteEventSourcesUpdateParams{WorkspaceID: w.workspaceID, InputID: input.InputID})
	require.NoError(w.t, err)
	require.True(w.t, updated.Resource.ServerOnly)
	require.NotEmpty(w.t, updated.Key.Value)
	sender.key = updated.Key.Value
	return sender
}

func (w *Workspace) readEventSource(id siteapi.EntityID) siteapi.SiteEventSourceResource {
	w.t.Helper()
	sources, err := w.site.SiteEventSourcesList(w.t.Context(), siteapi.SiteEventSourcesListParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err)
	source, found := lo.Find(sources, func(s siteapi.SiteEventSourceResource) bool { return s.InputID == id })
	require.True(w.t, found, "Event sources do not include input %q", id)
	return source
}

func (w *Workspace) disconnectEventSource(sender eventSourceSender) {
	w.t.Helper()
	err := w.site.SiteEventSourcesRevokeKeys(w.t.Context(), siteapi.SiteEventSourcesRevokeKeysParams{
		WorkspaceID: w.workspaceID, InputID: sender.inputID,
	})
	require.NoError(w.t, err)
}

func (s eventSourceSender) deliver(body string, wantStatus int) {
	t := s.w.t
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, s.url, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	drain(t, res)
	require.Equal(t, wantStatus, res.StatusCode)
}
