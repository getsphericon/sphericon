//go:build e2e

package e2e

import (
	"fmt"
	"net/http"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

func (w *Workspace) readSetupChecklist() *siteapi.SiteSetupProgress {
	w.t.Helper()
	progress, err := w.site.SiteSetupChecklistGet(w.t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err)
	return progress
}

func (w *Workspace) waitForSetupCompletion() siteapi.NilTimestamp {
	w.t.Helper()
	var completed siteapi.NilTimestamp
	eventually(w.t, func() (bool, error) {
		progress, err := w.site.SiteSetupChecklistGet(w.t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceID: w.workspaceID})
		if err != nil {
			return false, err
		}
		completed = progress.CompletedAt
		return !completed.Null, nil
	}, "the first accepted message never completed setup")
	return completed
}

func (w *Workspace) testSetupSender(id siteapi.EntityID) {
	w.t.Helper()
	result, err := w.site.SiteIntegrationsTestSend(w.t.Context(), siteapi.SiteIntegrationsTestSendParams{WorkspaceID: w.workspaceID, IntegrationID: id})
	require.NoError(w.t, err)
	require.Equal(w.t, w.FromEmail, string(result.From))
	message := w.Inbox.Wait(Match{To: w.OwnerEmail, Subject: "[Test] Sender setup"})
	require.Equal(w.t, w.FromEmail, message.From.Address)
}

// identifyVerified names the person with an address the customer's server has verified, which only a
// server-only source may say (ADR 0428).
func (s eventSourceSender) identifyVerified(email string) {
	s.w.t.Helper()
	s.deliver(fmt.Sprintf(`{"type":"identify","channel":"server","userId":%q,"messageId":%q,"traits":{"email":%q,"emailVerified":true}}`,
		email, uniq(), email), http.StatusOK)
}

func (s eventSourceSender) deliverSignupEvent(email, event string) {
	s.w.t.Helper()
	s.deliver(fmt.Sprintf(`{"type":"track","channel":"server","userId":%q,"messageId":%q,"event":%q,"context":{"traits":{"email":%q}}}`,
		email, uniq(), event, email), http.StatusOK)
}

func (w *Workspace) setupSender(name string) siteapi.SiteSetupSender {
	w.t.Helper()
	sender, found := lo.Find(w.readSetupChecklist().Senders, func(sender siteapi.SiteSetupSender) bool {
		return sender.Name == name
	})
	require.True(w.t, found, "Setup can find sender %q", name)
	return sender
}

func (w *Workspace) pauseSetupAccount(name string) {
	w.t.Helper()
	ctx := w.t.Context()
	connections, err := w.site.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceID: w.workspaceID})
	require.NoError(w.t, err)
	connection, found := lo.Find(connections, func(record siteapi.ConnectionResource) bool {
		return string(record.Name) == name
	})
	require.True(w.t, found, "find the sending account %q", name)
	paused, err := w.site.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: w.workspaceID, ConnectionID: connection.ID})
	require.NoError(w.t, err)
	require.True(w.t, paused.Paused)
}
