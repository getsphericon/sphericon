package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The hosts of a review reach an agent wrapped as data, and so does the URL as written of a link
// whose host is decided per recipient (ADR 0132): whoever wrote the body chose them. Fixture: Acme's
// draft Broadcast, whose Owner writes a body with a new host and a per-recipient link.
func TestTheReviewsHostsAndPerRecipientURLsReachAnAgentWrapped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.BroadcastDraftID)
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsUpdate(ctx, &siteapi.UpdateBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, id)),
		Content: testhelper.SiteEmailEdit(siteapi.EmailBroadcastContentInput{
			Body: siteapi.NewOptString(`<p><a href="https://news.shopfront.io/">read</a><a href="https://{{ shop_host }}/offer">yours</a></p>`),
		}),
	}, siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmePublicID, ID: siteapi.EntityId(id)})
	require.NoError(t, err)
	s := env.MCPClient(t, env.ConnectionBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeBroadcastsRead))

	res := call(t, s, "broadcasts_review", map[string]any{"id": testhelper.ID(id)})

	require.False(t, res.IsError, res.Text)
	review := decode(t, res.Text)
	firstHost := item(t, review, "hosts", 0)
	assert.Equal(t, map[string]any{"host": wrapped("news.shopfront.io"), "new": true, "uses": []any{"link"}}, firstHost)
	secondHost := item(t, review, "hosts", 1)
	assert.Equal(t, map[string]any{"url": wrapped("https://{{ shop_host }}/offer"), "new": false, "uses": []any{"link"}}, secondHost)
}
