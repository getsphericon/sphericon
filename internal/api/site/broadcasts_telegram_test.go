package site_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Telegram Broadcast on the site API (ADR 0080), created, read and saved through Telegram's own
// endpoints (ADR 0210): its content is a text, the Channel an email Broadcast's Integration is
// refused for, no Test send, and figures without open or delivery. What every Channel shares (Send,
// Schedule, the list) stays on /broadcasts.

// The Message content of a step is the Broadcast's: it is stored whole, the text's markup as written.
func TestSiteTelegramBroadcastsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTelegramBroadcastForm(gofakeit.New(1))
	form.Variants[0].Text = siteapi.NewOptString("Hello <b>{{ first_name }}</b>")

	created, err := john.SiteTelegramBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	content := form.Variants[0]
	assert.Equal(t, form.Name, created.Name)
	assert.Equal(t, siteapi.NewNilEntityID(form.IntegrationID.Value), created.IntegrationID)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, created.SendState)
	assert.Equal(t, "Hello <b>{{ first_name }}</b>", created.Variants[0].Text)
	assert.Equal(t, content.ImageURL.Value, created.Variants[0].ImageURL)
	assert.Equal(t, []siteapi.TelegramButton{siteapi.TelegramButton(content.Buttons[0])}, created.Variants[0].Buttons)
	assert.False(t, created.Variants[0].LinkPreview)
	assert.Equal(t, content.UnsubscribeButton.Value, created.Variants[0].UnsubscribeButton)
}

// A create that names only the Broadcast takes Telegram's defaults: an empty text, no image, no
// buttons, the link preview on and no unsubscribe button. Its audience is chosen later.
func TestSiteTelegramBroadcastsCreateWithANameOnlyTakesTelegramsDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteCreateTelegramBroadcastInput{Name: "News"}

	created, err := john.SiteTelegramBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, created.SegmentID.Null)
	assert.Empty(t, created.Variants[0].Text)
	assert.Empty(t, created.Variants[0].ImageURL)
	assert.Empty(t, created.Variants[0].Buttons)
	assert.True(t, created.Variants[0].LinkPreview)
	assert.Empty(t, created.Variants[0].UnsubscribeButton)
}

func TestSiteTelegramBroadcastsUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastTelegramDraftID)}
	form := fakeTelegramBroadcastForm(gofakeit.New(1))

	updated, err := john.SiteTelegramBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	content := form.Variants[0]
	assert.Equal(t, form.Name, updated.Name)
	assert.Equal(t, form.IntegrationID, updated.IntegrationID)
	assert.Equal(t, content.Text, updated.Variants[0].Text)
	assert.Equal(t, content.ImageURL, updated.Variants[0].ImageURL)
	assert.Equal(t, []siteapi.TelegramButton{siteapi.TelegramButton(content.Buttons[0])}, updated.Variants[0].Buttons)
	assert.False(t, updated.Variants[0].LinkPreview)
	assert.Equal(t, content.UnsubscribeButton, updated.Variants[0].UnsubscribeButton)
}

// A blank image, an empty list of buttons and a blank unsubscribe label remove theirs: Lacuna's draft
// has all three.
func TestSiteTelegramBroadcastsUpdateRemovesTheParts(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteTelegramBroadcastsUpdateParams{WorkspaceID: eid(fixtures.LacunaID), BroadcastID: eid(fixtures.BroadcastLacunaTelegramRichID)}
	form := fakeTelegramBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.NewNilEntityID(eid(fixtures.SegmentAllContactsLacunaID))
	form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationLacunaTelegramID))
	form.Variants[0].ImageURL = ""
	form.Variants[0].Buttons = []siteapi.TelegramButtonInput{}
	form.Variants[0].UnsubscribeButton = " "

	updated, err := lena.SiteTelegramBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Empty(t, updated.Variants[0].ImageURL)
	assert.Empty(t, updated.Variants[0].Buttons)
	assert.Empty(t, updated.Variants[0].UnsubscribeButton)
}

// An image is an https URL, and a button's is http or https.
func TestSiteTelegramBroadcastsUpdateRefusesAnAddressTelegramDoesNotOpen(t *testing.T) {
	for name, change := range map[string]func(content *siteapi.SiteTelegramBroadcastVariantInput){
		"image": func(content *siteapi.SiteTelegramBroadcastVariantInput) {
			content.ImageURL = "http://example.com/a.png"
		},
		"button": func(content *siteapi.SiteTelegramBroadcastVariantInput) { content.Buttons[0].URL = "javascript:1" },
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTelegramBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastTelegramDraftID)}
			form := fakeTelegramBroadcastForm(gofakeit.New(1))
			change(&form.Variants[0])

			_, err := john.SiteTelegramBroadcastsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}

func TestSiteTelegramBroadcastsGet(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastTelegramDraftID)}

	read, err := john.SiteTelegramBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.BroadcastTelegramDraftName), read.Name)
	assert.Equal(t, "The SQL course is live", read.Variants[0].Text)
}

// An archived Telegram Broadcast keeps its report, so Telegram's read finds it.
func TestSiteTelegramBroadcastsGetFindsAnArchivedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastTelegramArchivedID)}

	read, err := john.SiteTelegramBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, read.ArchivedAt.Null)
	assert.Equal(t, siteapi.Name(fixtures.BroadcastTelegramArchivedName), read.Name)
}

// notTelegramBroadcasts are Acme's drafts of other Channels, which Telegram's endpoints do not find
// (ADR 0210).
var notTelegramBroadcasts = map[string]int64{"email": fixtures.BroadcastDraftID, "SMS": fixtures.BroadcastSmsDraftID}

func TestSiteTelegramBroadcastsGetDoesNotFindAnotherChannelsBroadcast(t *testing.T) {
	for name, id := range notTelegramBroadcasts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTelegramBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}

			_, err := john.SiteTelegramBroadcastsGet(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

func TestSiteTelegramBroadcastsUpdateDoesNotFindAnotherChannelsBroadcast(t *testing.T) {
	for name, id := range notTelegramBroadcasts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTelegramBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}
			form := fakeTelegramBroadcastForm(gofakeit.New(1))
			form.Name = "forged"

			_, err := john.SiteTelegramBroadcastsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			assert.Empty(t, env.Unscoped.Broadcast.Query().Where(broadcast.Name("forged")).IDsX(t.Context()))
		})
	}
}

// Telegram has no Test send of its own, and email's does not find a Telegram Broadcast.
func TestSiteEmailBroadcastsTestSendDoesNotFindATelegramBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastTelegramDraftID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJohnEmail}

	_, err := john.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, env.CustomerMail.Messages())
}

// An email Integration never sends a Telegram Broadcast.
func TestSiteTelegramBroadcastsCreateRefusesAnEmailIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTelegramBroadcastForm(gofakeit.New(1))
	form.IntegrationID = siteapi.NewOptNilEntityID(eid(fixtures.IntegrationAcmeDefaultID))

	_, err := john.SiteTelegramBroadcastsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteTelegramBroadcastsUpdateRefusesAnEmailIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTelegramBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastTelegramDraftID)}
	form := fakeTelegramBroadcastForm(gofakeit.New(1))
	form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeDefaultID))

	_, err := john.SiteTelegramBroadcastsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// A Telegram draft that names no Integration sends through the Telegram default, and a Workspace
// with a bot and no default has none to schedule it through. Nobot is one.
func TestSiteBroadcastsScheduleRefusesATelegramBroadcastWithoutADefaultBot(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.NobotOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.NobotID), BroadcastID: eid(fixtures.BroadcastNobotTelegramDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

	_, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// draftTelegramBroadcast is a Telegram draft of Acme with the content, which no fixture holds.
func draftTelegramBroadcast(t *testing.T, env *testhelper.TestEnv, content broadcasts.TelegramContentInput) siteapi.EntityID {
	t.Helper()
	// test writes: the draft with the content is the input of the schedule under test
	draft, err := testhelper.Module[*broadcasts.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), broadcasts.CreateInput{
		Name: new("News"), Content: content, SegmentID: new(int64(fixtures.SegmentAllContactsAcmeID)),
	})
	require.NoError(t, err)
	return eid(draft.ID)
}

const telegramImage = "https://cdn.example.com/a.png"

// Schedule applies the rule an Automation's Publish applies to a step: the text as written is 4096
// characters long at most, 1024 with an image, and an image alone is a message.
func TestSiteBroadcastsScheduleTakesATelegramMessageWithinTheLimits(t *testing.T) {
	for name, content := range map[string]broadcasts.TelegramContentInput{
		"text":        {Text: new(strings.Repeat("é", 4096))},
		"caption":     {Text: new(strings.Repeat("é", 1024)), ImageURL: new(telegramImage)},
		"image alone": {ImageURL: new(telegramImage)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: draftTelegramBroadcast(t, env, content)}
			form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

			scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
		})
	}
}

// A blank text without an image has nothing to send: it would fail every recipient.
func TestSiteBroadcastsScheduleRefusesATelegramMessageOutsideTheLimits(t *testing.T) {
	for name, content := range map[string]broadcasts.TelegramContentInput{
		"text too long":    {Text: new(strings.Repeat("é", 4097))},
		"caption too long": {Text: new(strings.Repeat("é", 1025)), ImageURL: new(telegramImage)},
		"blank":            {Text: new("  ")},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: draftTelegramBroadcast(t, env, content)}
			form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

			_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}
