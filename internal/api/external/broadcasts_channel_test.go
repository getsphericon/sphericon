package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Over the API a Broadcast is created on the Channel of the endpoint it is created through (ADR 0210).
func TestExternalBroadcastIsCreatedOnTheChannelOfItsEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.CreateEmailBroadcastInput{
		Name:      "Launch",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("Hello")}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	}

	// test writes: the create over /api is the operation under test: the channel rules of the created Broadcast
	created, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

	require.NoError(t, err)
	assert.Equal(t, "Hello", created.Response.Variants[0].Subject)
	assert.Equal(t, externalapi.EmailBroadcastResourceChannelEmail, created.Response.Channel)
	stored := storedBroadcast(t, env, testhelper.Key(created.Response.ID))
	assert.Equal(t, channels.Email, stored.Channel)
	assert.Equal(t, "Launch", stored.Name)
}

// An Integration of another Channel is refused over the API too.
func TestExternalBroadcastRefusesAnIntegrationOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.CreateEmailBroadcastInput{
		Name:          "Through SMS",
		IntegrationID: externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationAcmeSmsID)),
		SegmentID:     externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	}

	// test writes: the create over /api is the operation under test: the channel rules of the created Broadcast
	_, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	made := env.Unscoped.Broadcast.Query().Where(broadcast.Name("Through SMS")).ExistX(t.Context())
	assert.False(t, made)
}

// The API's list filters by Channel; without a filter every Channel's Broadcasts are listed.
func TestExternalBroadcastsListFiltersByChannel(t *testing.T) {
	for name, tc := range map[string]struct {
		filter externalapi.OptBroadcastChannel
		names  []string
	}{
		"the Telegram posts": {externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelTelegram),
			[]string{fixtures.BroadcastTelegramDraftName, fixtures.BroadcastTelegramTooLongDraftName, fixtures.BroadcastTelegramAtLimitDraftName}},
		"the SMS Broadcasts": {externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelSMS),
			[]string{fixtures.BroadcastSmsDraftName, fixtures.BroadcastSmsBlankDraftName, fixtures.BroadcastSmsSentName}},
		"the WhatsApp Broadcasts": {externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelWhatsapp), []string{fixtures.BroadcastWhatsAppDraftName}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)
			params := externalapi.BroadcastsListParams{Channel: tc.filter, PageSize: externalapi.NewOptInt32(100)}

			page, err := c.BroadcastsList(t.Context(), params)

			require.NoError(t, err)
			names := lo.Map(page.Items, func(b externalapi.BroadcastSummary, _ int) string { return b.Name })
			assert.ElementsMatch(t, tc.names, names)
		})
	}
}

func TestExternalBroadcastsListOfEmailHoldsEveryEmailBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	params := externalapi.BroadcastsListParams{Channel: externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelEmail), PageSize: externalapi.NewOptInt32(100)}
	want := env.Unscoped.Broadcast.Query().
		Where(broadcast.WorkspaceID(fixtures.AcmeID), broadcast.ArchivedAtIsNil(), broadcast.ChannelEQ(channels.Email)).IDsX(t.Context())

	page, err := c.BroadcastsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(b externalapi.BroadcastSummary, _ int) int64 { return testhelper.Key(b.ID) })
	assert.ElementsMatch(t, want, ids)
}

func TestExternalBroadcastsListWithoutAFilterHoldsEveryChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	params := externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(100)}
	want := env.Unscoped.Broadcast.Query().Where(broadcast.WorkspaceID(fixtures.AcmeID), broadcast.ArchivedAtIsNil()).IDsX(t.Context())

	page, err := c.BroadcastsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(b externalapi.BroadcastSummary, _ int) int64 { return testhelper.Key(b.ID) })
	assert.ElementsMatch(t, want, ids)
}
