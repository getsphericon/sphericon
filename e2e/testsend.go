//go:build e2e

package e2e

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// cookieSource is the signed-in session of the SPA's API.
type cookieSource string

func (c cookieSource) APIKeyAuth(context.Context, siteapi.OperationName) (siteapi.APIKeyAuth, error) {
	return siteapi.APIKeyAuth{APIKey: string(c)}, nil
}

// RequestTestSend creates a draft Broadcast and, as the Workspace's owner, asks for a Test
// send of it to the owner's own address, the way the editor does. It returns the From address
// the answer says the preview went out from.
func (w *Workspace) RequestTestSend(b Broadcast) string {
	w.t.Helper()
	created := w.createBroadcast(b)
	res, err := w.site.SiteEmailBroadcastsTestSend(w.t.Context(),
		&siteapi.SiteTestSendEmailBroadcastInput{Email: siteapi.EmailAddress(w.OwnerEmail)},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: w.workspaceID, BroadcastID: siteapi.EntityID(created)})
	sent := ok[siteapi.TestSendEmailBroadcastResult](w.t, "test send", res, err)
	return string(sent.From)
}
