package site_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func buttonsOf(b ...siteapi.TelegramButtonInput) []siteapi.TelegramButtonInput { return b }

// A Telegram Broadcast on the site API (ADR 0080), created, read and saved through Telegram's own
// endpoints (ADR 0210): its content is a text, the Channel an email Broadcast's Integration is
// refused for, no Test send, and figures without open or delivery. What every Channel shares (Send,
// Schedule, the list) stays on /broadcasts.

// createTelegramBroadcast creates a Telegram Broadcast of Acme to every Contact through Telegram's
// endpoint, with content and through integration when one is named.
func createTelegramBroadcast(t *testing.T, c *siteapi.Client, content siteapi.TelegramBroadcastContentInput, integration *siteapi.EntityId) (*siteapi.SiteTelegramBroadcastResource, error) {
	t.Helper()
	content.Channel = siteapi.TelegramBroadcastContentInputChannelTelegram
	in := &siteapi.SiteCreateTelegramBroadcastInput{
		Name: "News", Content: siteapi.NewOptTelegramBroadcastContentInput(content),
		SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	}
	if integration != nil {
		in.IntegrationId = siteapi.NewOptNilEntityId(*integration)
	}
	// test writes: the Telegram Broadcast creation is the operation under test: every caller asserts what it stores, reads back or refuses
	return c.SiteTelegramBroadcastsCreate(t.Context(), in, siteapi.SiteTelegramBroadcastsCreateParams{WorkspaceId: acme()})
}

// telegramRead reads the Telegram Broadcast id of Acme through Telegram's endpoint.
func telegramRead(t *testing.T, c *siteapi.Client, id siteapi.EntityId) (*siteapi.SiteTelegramBroadcastResource, error) {
	t.Helper()
	return c.SiteTelegramBroadcastsGet(t.Context(), siteapi.SiteTelegramBroadcastsGetParams{WorkspaceId: acme(), BroadcastId: id})
}

// telegramSave saves the Telegram Broadcast id of Acme through Telegram's endpoint, as its editor
// writes it, changed by edit.
func telegramSave(t *testing.T, c *siteapi.Client, id siteapi.EntityId, edit func(*siteapi.SiteUpdateTelegramBroadcastInput)) error {
	t.Helper()
	// test writes: the Telegram Broadcast save is the operation under test: both callers assert what the save keeps or refuses
	_, err := c.SiteTelegramBroadcastsUpdate(t.Context(), testhelper.SiteTelegramEdit(t.Context(), t, c, fixtures.AcmeID, testhelper.Key(id), edit),
		siteapi.SiteTelegramBroadcastsUpdateParams{WorkspaceId: acme(), BroadcastId: id})
	return err
}

func TestSiteTelegramBroadcastIsCreatedWithItsTextAndReadsOnlyTelegramFields(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	botID := idStr(testhelper.Key(bot.Integration.ID))

	made, err := createTelegramBroadcast(t, c, siteapi.TelegramBroadcastContentInput{Text: siteapi.NewOptString("Hello <b>{{ first_name }}</b>")}, &botID)
	require.NoError(t, err)
	read, err := telegramRead(t, c, made.ID)
	require.NoError(t, err)
	resource, stats := testhelper.JSONKeys(t, read), testhelper.JSONKeys(t, &read.Stats)

	assert.Equal(t, "Hello <b>{{ first_name }}</b>", read.Content.Text)
	assert.Equal(t, siteapi.NewNilEntityId(botID), read.IntegrationId)
	assert.NotContains(t, resource, "warnings", "email's lint does not apply to a text")
	assert.NotContains(t, resource, "channel", "the Channel is the endpoint's")
	assert.NotContains(t, stats, "openedCount", "Telegram cannot tell an open")
	assert.NotContains(t, stats, "deliveredCount", "Telegram gives only the acceptance")
	assert.NotContains(t, stats, "singleZoneCount", "no Sending window holds a Telegram message")
	assert.NotContains(t, stats, "mailboxProviders")
}

// A create that names only the Broadcast takes Telegram's defaults: an empty text, no image, no
// buttons, the link preview on and no unsubscribe button.
func TestSiteTelegramBroadcastCreatedWithANameOnlyTakesTelegramsDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	made, err := c.SiteTelegramBroadcastsCreate(t.Context(), &siteapi.SiteCreateTelegramBroadcastInput{Name: "News"},
		siteapi.SiteTelegramBroadcastsCreateParams{WorkspaceId: acme()})

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteTelegramBroadcastContent{
		Channel: siteapi.SiteTelegramBroadcastContentChannelTelegram, Buttons: []siteapi.TelegramButton{}, LinkPreview: true,
	}, made.Content)
	assert.True(t, made.SegmentId.Null, "its audience is chosen later")
}

// A Broadcast of another Channel is not found through Telegram's endpoints: Acme's email draft and
// its SMS draft are read and saved through them as one that does not exist.
func TestSiteTelegramEndpointsDoNotFindABroadcastOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	body := testhelper.SiteTelegramEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastTelegramDraftID, nil)
	save := func(id int64) error {
		_, err := c.SiteTelegramBroadcastsUpdate(ctx, body, siteapi.SiteTelegramBroadcastsUpdateParams{WorkspaceId: acme(), BroadcastId: idStr(id)})
		return err
	}

	for _, tc := range []struct {
		name string
		call func() error
	}{
		{"read an email draft", func() error { _, err := telegramRead(t, c, idStr(fixtures.BroadcastDraftID)); return err }},
		{"read an SMS draft", func() error { _, err := telegramRead(t, c, idStr(fixtures.BroadcastSmsDraftID)); return err }},
		{"save an email draft", func() error { return save(fixtures.BroadcastDraftID) }},
		{"save an SMS draft", func() error { return save(fixtures.BroadcastSmsDraftID) }},
	} {
		t.Run(tc.name, func(t *testing.T) { testhelper.SiteRefusal(t, tc.call(), http.StatusNotFound) })
	}
	email, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: acme(), BroadcastId: idStr(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.BroadcastDraftName), email.Name, "the email draft is left as it was")
}

// An archived Telegram Broadcast keeps its report, so Telegram's read finds it.
func TestSiteTelegramReadFindsAnArchivedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := c.SiteBroadcastsArchive(t.Context(), siteapi.SiteBroadcastsArchiveParams{WorkspaceId: acme(), BroadcastId: idStr(fixtures.BroadcastTelegramDraftID)})
	require.NoError(t, err)

	read, err := telegramRead(t, c, idStr(fixtures.BroadcastTelegramDraftID))

	require.NoError(t, err)
	assert.False(t, read.ArchivedAt.Null, "it is read as archived")
	assert.Equal(t, siteapi.Name(fixtures.BroadcastTelegramDraftName), read.Name)
}

func TestSiteTelegramBroadcastRefusesAnEmailIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	email := idStr(fixtures.IntegrationAcmeDefaultID)

	_, created := createTelegramBroadcast(t, c, siteapi.TelegramBroadcastContentInput{Text: siteapi.NewOptString("Hello")}, &email)
	saved := telegramSave(t, c, idStr(fixtures.BroadcastTelegramDraftID), func(in *siteapi.SiteUpdateTelegramBroadcastInput) {
		in.IntegrationId = siteapi.NewNilEntityId(email)
	})

	testhelper.SiteRefusal(t, created, http.StatusBadRequest, "an email Integration never sends a Telegram Broadcast")
	testhelper.SiteRefusal(t, saved, http.StatusBadRequest, "nor is a Telegram draft saved onto one")
}

// A Telegram draft that names no Integration sends through the Telegram default, and a Workspace
// with a bot and no default has none to schedule it through. Nobot is one.
func TestSiteTelegramBroadcastScheduleIsRefusedWithoutADefaultBot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.NobotOwnerEmail)

	_, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastNobotTelegramDraftID)),
		Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.NobotID), BroadcastId: idStr(fixtures.BroadcastNobotTelegramDraftID)})

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteTelegramBroadcastScheduleChecksTheRouteAndTheWrittenLengthAndHasNoTestSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	botID := idStr(testhelper.Key(bot.Integration.ID))
	create := func(text string, integration *siteapi.EntityId) siteapi.EntityId {
		b, err := createTelegramBroadcast(t, c, siteapi.TelegramBroadcastContentInput{Text: siteapi.NewOptString(text)}, integration)
		require.NoError(t, err)
		return b.ID
	}
	schedule := func(id siteapi.EntityId) error {
		_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id))), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
			siteapi.SiteBroadcastsScheduleParams{WorkspaceId: acme(), BroadcastId: id})
		return err
	}

	tooLong := schedule(create(strings.Repeat("é", 4097), &botID))
	empty := schedule(create("  ", &botID))
	okID := create("Hello", &botID)
	scheduled := schedule(okID)
	// Telegram has no Test send of its own; email's does not find a Telegram Broadcast.
	_, err := c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{Email: "john@acme.test"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: acme(), BroadcastId: okID})

	testhelper.SiteRefusal(t, tooLong, http.StatusBadRequest)
	testhelper.SiteRefusal(t, empty, http.StatusBadRequest, "a blank text would fail every recipient")
	require.NoError(t, scheduled)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, env.CustomerMail.Messages(), "no Test send went out")
}

// The Message content of a step is the Broadcast's: it is stored and read back whole, an edit
// writes back the fields as read unchanged, and a blank image, an empty list of buttons and a blank
// unsubscribe label remove theirs.
func TestSiteTelegramBroadcastCarriesTheMessageContentOfAStep(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	botID := idStr(testhelper.Key(bot.Integration.ID))
	made, err := createTelegramBroadcast(t, c, siteapi.TelegramBroadcastContentInput{
		Text:              siteapi.NewOptString("Hi"),
		ImageUrl:          siteapi.NewOptString("https://cdn.example.com/a.png"),
		Buttons:           buttonsOf(siteapi.TelegramButtonInput{Label: "Open", URL: "https://example.com/a"}),
		LinkPreview:       siteapi.NewOptBool(false),
		UnsubscribeButton: siteapi.NewOptString("Stop"),
	}, &botID)
	require.NoError(t, err)
	read := func() siteapi.SiteTelegramBroadcastContent {
		b, err := telegramRead(t, c, made.ID)
		require.NoError(t, err)
		return b.Content
	}
	edit := func(change func(*siteapi.SiteTelegramBroadcastContentInput)) error {
		return telegramSave(t, c, made.ID, func(in *siteapi.SiteUpdateTelegramBroadcastInput) { change(&in.Content) })
	}

	stored := read()
	assert.Equal(t, "https://cdn.example.com/a.png", stored.ImageUrl)
	assert.Equal(t, []siteapi.TelegramButton{{Label: "Open", URL: "https://example.com/a"}}, stored.Buttons)
	assert.False(t, stored.LinkPreview)
	assert.Equal(t, "Stop", stored.UnsubscribeButton)

	require.NoError(t, edit(func(in *siteapi.SiteTelegramBroadcastContentInput) { in.Text = "Hello" }))
	kept := read()
	assert.Equal(t, "Hello", kept.Text)
	assert.Equal(t, stored.ImageUrl, kept.ImageUrl, "a field written back as read keeps its value")
	assert.Equal(t, stored.Buttons, kept.Buttons)
	assert.False(t, kept.LinkPreview)

	require.NoError(t, edit(func(in *siteapi.SiteTelegramBroadcastContentInput) {
		in.ImageUrl, in.Buttons, in.LinkPreview, in.UnsubscribeButton = "", []siteapi.TelegramButtonInput{}, true, " "
	}))
	cleared := read()
	assert.Empty(t, cleared.ImageUrl, "a blank image removes it")
	assert.Empty(t, cleared.Buttons)
	assert.True(t, cleared.LinkPreview)
	assert.Empty(t, cleared.UnsubscribeButton, "a blank label removes the button")

	badImage := edit(func(in *siteapi.SiteTelegramBroadcastContentInput) { in.ImageUrl = "http://example.com/a.png" })
	badButton := edit(func(in *siteapi.SiteTelegramBroadcastContentInput) {
		in.Buttons = []siteapi.TelegramButtonInput{{Label: "x", URL: "javascript:1"}}
	})
	testhelper.SiteRefusal(t, badImage, http.StatusBadRequest, "an image is an https URL")
	testhelper.SiteRefusal(t, badButton, http.StatusBadRequest, "a button URL is http or https")
}

// Schedule applies the rule an Automation's Publish applies to a step: the text as written is
// 4096 long at most, 1024 with an image; a message with no text and no image has nothing to send.
func TestSiteTelegramBroadcastScheduleKnowsTheCaptionLimit(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	botID := idStr(testhelper.Key(bot.Integration.ID))
	scheduled := func(text, image string) error {
		in := siteapi.TelegramBroadcastContentInput{Text: siteapi.NewOptString(text)}
		if image != "" {
			in.ImageUrl = siteapi.NewOptString(image)
		}
		b, err := createTelegramBroadcast(t, c, in, &botID)
		require.NoError(t, err)
		_, err = c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(b.ID))), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
			siteapi.SiteBroadcastsScheduleParams{WorkspaceId: acme(), BroadcastId: b.ID})
		return err
	}
	const image = "https://cdn.example.com/a.png"

	require.NoError(t, scheduled(strings.Repeat("a", 4096), ""))
	testhelper.SiteRefusal(t, scheduled(strings.Repeat("a", 1025), image), http.StatusBadRequest, "a caption is 1024 at most")
	assert.NoError(t, scheduled(strings.Repeat("a", 1024), image))
	assert.NoError(t, scheduled("", image), "an image alone is a message")
	testhelper.SiteRefusal(t, scheduled(" ", ""), http.StatusBadRequest, "no text and no image")
}
