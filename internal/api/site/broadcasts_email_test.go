package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An email Broadcast on the site API, created, read, saved and test sent through email's own
// endpoints (ADR 0210). What every Channel shares (Send, Schedule, the list) stays on /broadcasts.

func TestSiteEmailBroadcastsGet(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastAuthoredID)}

	broadcast, err := john.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.BroadcastAuthoredName), broadcast.Name)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, broadcast.SendState)
	assert.Equal(t, "hello@codebasics.dev", broadcast.FromEmail)
	assert.Equal(t, "What is new at CodeBasics", broadcast.Variants[0].Subject)
	assert.Equal(t, "Three new courses, hands-on projects inside", broadcast.Variants[0].PreviewText)
	assert.Contains(t, broadcast.Variants[0].Body, "Browse courses")
}

// An email Broadcast's read holds email's figures: its opens and machine opens, deliveries, bounces and
// complaints beside the figures every Channel reports. Its split by Mailbox provider is tested in
// mailbox_providers_test.go. The fixtures hold 11 messages of the sent Broadcast: 3 delivered, 1
// bounced, 1 complained of, 5 opened and 2 clicked.
func TestSiteEmailBroadcastsGetReportsEmailFigures(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSentID)}

	broadcast, err := john.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	stats := broadcast.Stats
	assert.Equal(t, int32(11), stats.RecipientsTotal)
	assert.Equal(t, int32(11), stats.SentCount)
	assert.Equal(t, int32(5), stats.OpenedCount.Value)
	assert.Equal(t, int32(0), stats.MachineOpenedCount.Value)
	assert.Equal(t, int32(2), stats.ClickedCount)
	assert.Equal(t, int32(3), stats.DeliveredCount)
	assert.Equal(t, int32(1), stats.BouncedCount)
	assert.Equal(t, int32(1), stats.ComplainedCount)
	assert.Equal(t, int32(0), stats.CapturedCount)
}

// One of the two recipients of Leaving's Broadcast unsubscribed through it.
func TestSiteEmailBroadcastsGetCountsTheUnsubscribed(t *testing.T) {
	env := testhelper.Setup(t)
	reva := env.SiteActor(t, fixtures.RelayworksOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.LeavingID), BroadcastID: eid(fixtures.BroadcastLeavingID)}

	broadcast, err := reva.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), broadcast.Stats.RecipientsTotal)
	assert.Equal(t, int32(1), broadcast.Stats.UnsubscribedCount)
}

// An email create that names no content, as the frontend's does, takes email's defaults: an empty
// subject and body, the style of the Workspace's Brand kit and the Integration's From.
func TestSiteEmailBroadcastsCreateWithoutContentTakesTheDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	owen := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.OptEntityID{}
	form.Variants = nil

	created, err := owen.SiteEmailBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteEmailBroadcastVariant{{
		ID:      created.Variants[0].ID,
		Channel: siteapi.SiteEmailBroadcastVariantChannelEmail,
		Style: siteapi.MessageStyle{
			BackgroundColor: "#fafafa", TextColor: "#1d1d1f", AccentColor: "#0a7d5a", ButtonTextColor: "#ffffff",
			HeadingFont: "Georgia, serif", BodyFont: "Verdana, sans-serif", ButtonRadius: 8,
		},
	}}, created.Variants)
	assert.Empty(t, created.FromEmail)
	assert.True(t, created.SegmentID.Null, "the audience is chosen later (ADR 0149)")
}

// A Broadcast of another Channel is not found through email's endpoints (ADR 0210): it is read, saved
// and test sent through them as one that does not exist.
func TestSiteEmailBroadcastsGetDoesNotFindAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for name, id := range map[string]int64{"SMS": fixtures.BroadcastSmsDraftID, "Telegram": fixtures.BroadcastTelegramDraftID} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}

			_, err := john.SiteEmailBroadcastsGet(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

func TestSiteEmailBroadcastsUpdateDoesNotFindAnotherChannel(t *testing.T) {
	for name, tc := range map[string]struct {
		id   int64
		text string
	}{
		"SMS":      {fixtures.BroadcastSmsDraftID, "Hello"},
		"Telegram": {fixtures.BroadcastTelegramDraftID, "The SQL course is live"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(tc.id)}
			form := fakeBroadcastForm(gofakeit.New(1))

			_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			variant := env.VariantOf(t.Context(), tc.id)
			assert.Equal(t, tc.text, *variant.Text)
		})
	}
}

func TestSiteEmailBroadcastsTestSendDoesNotFindAnotherChannel(t *testing.T) {
	for name, id := range map[string]int64{"SMS": fixtures.BroadcastSmsDraftID, "Telegram": fixtures.BroadcastTelegramDraftID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}
			form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJohnEmail}

			_, err := john.SiteEmailBroadcastsTestSend(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			customerMail := env.CustomerMail.Messages()
			assert.Empty(t, customerMail)
			texts := env.SMS.Texts()
			assert.Empty(t, texts)
		})
	}
}

// Machines opened two messages of Scanned's Broadcast (fixtures/events.yml).
func TestSiteEmailBroadcastsGetReportsMachineOpens(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.RelayworksOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.ScannedID), BroadcastID: eid(fixtures.BroadcastScannedID)}

	broadcast, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), broadcast.Stats.MachineOpenedCount.Value)
}
