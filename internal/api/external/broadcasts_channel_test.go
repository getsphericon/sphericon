package external_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Over the API a Broadcast is created on the Channel of the endpoint it is created through, and the
// shared read shows it with that Channel (ADR 0210).
func TestExternalBroadcastIsCreatedOnTheChannelOfItsEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)

	// test writes: the create over /api is the operation under test: the channel rules of the created Broadcast
	b, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
		Name:      "Launch",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("Hello")}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	require.NoError(t, err)
	read, err := testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastID: b.Response.ID})
	require.NoError(t, err)

	assert.Equal(t, "Hello", b.Response.Variants[0].Subject)
	assert.Equal(t, externalapi.EmailBroadcastResourceChannelEmail, read.Channel)
	assert.Equal(t, "Launch", read.Name)
}

// An Integration of another Channel is refused over the API too.
func TestExternalBroadcastRefusesAnIntegrationOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	// test writes: the create over /api is the operation under test: the channel rules of the created Broadcast
	_, err := testhelper.CreateEmailBroadcast(t.Context(), c, &externalapi.CreateEmailBroadcastInput{
		Name:          "Through SMS",
		IntegrationID: externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationAcmeSmsID)),
		SegmentID:     externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// The API's list filters by Channel: email lists the email Broadcasts, telegram the Telegram ones,
// sms the SMS ones, and together they are all of them.
func TestExternalBroadcastsListFiltersByChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	list := func(channel externalapi.OptBroadcastChannel) *externalapi.BroadcastPage {
		t.Helper()
		page, err := c.BroadcastsList(ctx, externalapi.BroadcastsListParams{Channel: channel, PageSize: externalapi.NewOptInt32(100)})
		require.NoError(t, err)
		return page
	}

	everyList := list(externalapi.OptBroadcastChannel{})
	emailList := list(externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelEmail))
	telegramList := list(externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelTelegram))
	smsList := list(externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelSMS))
	whatsAppList := list(externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelWhatsapp))
	channels := lo.Uniq(lo.Map(emailList.Items, func(b externalapi.BroadcastSummary, _ int) externalapi.BroadcastChannel { return b.Channel }))

	assert.Equal(t, []externalapi.BroadcastChannel{externalapi.BroadcastChannelEmail}, channels)
	assert.ElementsMatch(t, []string{fixtures.BroadcastTelegramDraftName, fixtures.BroadcastTelegramTooLongDraftName, fixtures.BroadcastTelegramAtLimitDraftName},
		lo.Map(telegramList.Items, func(b externalapi.BroadcastSummary, _ int) string { return b.Name }))
	assert.ElementsMatch(t, []string{fixtures.BroadcastSmsDraftName, fixtures.BroadcastSmsBlankDraftName, fixtures.BroadcastSmsSentName},
		lo.Map(smsList.Items, func(b externalapi.BroadcastSummary, _ int) string { return b.Name }))
	assert.Equal(t, []string{fixtures.BroadcastWhatsAppDraftName},
		lo.Map(whatsAppList.Items, func(b externalapi.BroadcastSummary, _ int) string { return b.Name }))
	broadcastIDs := func(items []externalapi.BroadcastSummary) []externalapi.EntityID {
		return lo.Map(items, func(b externalapi.BroadcastSummary, _ int) externalapi.EntityID { return b.ID })
	}
	assert.ElementsMatch(t, broadcastIDs(everyList.Items),
		slices.Concat(broadcastIDs(emailList.Items), broadcastIDs(telegramList.Items), broadcastIDs(smsList.Items), broadcastIDs(whatsAppList.Items)))
}
