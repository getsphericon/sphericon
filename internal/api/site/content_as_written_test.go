package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// writtenBody holds what a mail client may drop (a handler, a form, an at-rule): the author's
// markup all the same.
const writtenBody = `<p class="lead" onclick="track()">Hi {{ first_name }}</p>` +
	`<form action="https://example.com/survey"><input name="answer"></form>` +
	`<style>@keyframes pulse{from{opacity:0}}</style>`

// A body is stored as it was written: a Template and a Broadcast keep it byte for byte (ADR 0118).
func TestSiteStoresBodiesAsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "As written", Body: siteapi.NewOptString(writtenBody),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, writtenBody, created.Body)

	updated, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Body: siteapi.NewOptString(`<img src="https://example.com/a.png" onerror="fallback()">{{ first_name }}`),
	}, siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, ID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, `<img src="https://example.com/a.png" onerror="fallback()">{{ first_name }}`, updated.Body)

	bc, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "As written",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Body: siteapi.NewOptString(writtenBody)}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, writtenBody, bc.Content.Body)

	bu, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.Body = writtenBody
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: fixtures.BroadcastDraftID})
	require.NoError(t, err)
	assert.Equal(t, writtenBody, bu.Content.Body)
}
