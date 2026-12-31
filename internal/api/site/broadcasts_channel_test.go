package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A Broadcast takes the Channel of the endpoint it is created on (ADR 0080, ADR 0210). Email's own
// resource does not name it, so the stored Broadcast is read. Content of another Channel, or of none,
// is refused at the broadcasts module.
func TestSiteBroadcastsCreateTakesTheChannelOfItsEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))

	created, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, channels.Email, stored.Channel)
}

// A Broadcast sends only through an Integration of its Channel (ADR 0074): one of another Channel
// is refused on create and on update, and nothing is stored.
func TestSiteBroadcastsCreateRefusesAnIntegrationOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	form.Name = "Through SMS"
	form.IntegrationID = siteapi.NewOptNilEntityID(eid(fixtures.IntegrationAcmeSmsID))

	_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusal), "another channel")
	stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("Through SMS")).IDsX(t.Context())
	assert.Empty(t, stored)
}

func TestSiteBroadcastsUpdateRefusesAnIntegrationOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeSmsID))

	_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusal), "another channel")
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, fixtures.BroadcastDraftName, stored.Name)
	assert.Empty(t, stored.IntegrationID)
}

// SqLists holds six Broadcasts: two of email, one of Telegram and three of SMS.
func TestSiteBroadcastsListFiltersByChannel(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	email := []string{fixtures.BroadcastSqListsEmailOneName, fixtures.BroadcastSqListsEmailTwoName}
	telegram := []string{fixtures.BroadcastSqListsTelegramName}
	sms := []string{fixtures.BroadcastSqListsSmsOneName, fixtures.BroadcastSqListsSmsTwoName, fixtures.BroadcastSqListsSmsThreeName}
	for name, tc := range map[string]struct {
		channels []siteapi.BroadcastChannel
		want     []string
	}{
		"every Channel":  {nil, lo.Flatten([][]string{email, telegram, sms})},
		"email":          {[]siteapi.BroadcastChannel{siteapi.BroadcastChannelEmail}, email},
		"Telegram":       {[]siteapi.BroadcastChannel{siteapi.BroadcastChannelTelegram}, telegram},
		"SMS":            {[]siteapi.BroadcastChannel{siteapi.BroadcastChannelSMS}, sms},
		"email or SMS":   {[]siteapi.BroadcastChannel{siteapi.BroadcastChannelEmail, siteapi.BroadcastChannelSMS}, lo.Flatten([][]string{email, sms})},
		"none, WhatsApp": {[]siteapi.BroadcastChannel{siteapi.BroadcastChannelWhatsapp}, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.SqListsID), Channel: tc.channels}

			list, err := owner.SiteBroadcastsList(t.Context(), params)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, broadcastNames(list.Items))
		})
	}
}
