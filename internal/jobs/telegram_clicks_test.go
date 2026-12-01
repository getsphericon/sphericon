package jobs_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/publicid"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Clicks in Telegram messages (ADR 0083): every link of the text and every button URL of a sent
// message is a short link on the Tracking domain or the Instance's host, and following one records
// telegram.clicked before it redirects.

const (
	textLink   = "https://shop.test/offer?a=1&b=2"
	buttonLink = "https://shop.test/button"
	telegramUA = "TelegramBot (like TwitterBot)"
	browserUA  = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
)

var (
	hrefOf  = regexp.MustCompile(`<a href="([^"]+)">`)
	shortOf = regexp.MustCompile(`^https?://[^/]+(/c/[A-Za-z0-9_-]+)$`)
)

// shortPaths are the `/c/<token>` paths of the links of the only message the bot got: the hrefs of
// its text first, then its buttons' URLs.
func shortPaths(t *testing.T, env *testhelper.TestEnv, chatID string) (text, buttons []string) {
	t.Helper()
	sends := lo.Filter(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) bool { return r.String("chat_id") == chatID })
	require.Len(t, sends, 1)
	path := func(url string) string {
		m := shortOf.FindStringSubmatch(strings.ReplaceAll(url, "&amp;", "&"))
		require.NotNil(t, m, "%q is a short link", url)
		return m[1]
	}
	for _, m := range hrefOf.FindAllStringSubmatch(sends[0].String("text"), -1) {
		text = append(text, path(m[1]))
	}
	if markup := sends[0].String("reply_markup"); markup != "" {
		var kb struct {
			Rows [][]struct {
				URL string `json:"url"`
			} `json:"inline_keyboard"`
		}
		require.NoError(t, json.Unmarshal([]byte(markup), &kb))
		for _, row := range kb.Rows {
			for _, b := range row {
				buttons = append(buttons, path(b.URL))
			}
		}
	}
	return text, buttons
}

func follow(t *testing.T, env *testhelper.TestEnv, path, userAgent string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-Forwarded-For", "192.0.2.10")
	return env.Serve(req)
}

// leadsNowhere asserts a short link's answer is the neutral page of a link that is not there (ADR
// 0143).
func leadsNowhere(t *testing.T, resp *httptest.ResponseRecorder, msg string) {
	t.Helper()
	assert.Equal(t, http.StatusFound, resp.Code, msg)
	assert.True(t, strings.HasSuffix(resp.Header().Get("Location"), "/link-expired"), msg)
}

func TestALinkAndAButtonOfASentTelegramMessageAreShortLinksThatRedirectAndRecordAClick(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	automationID := int64(fixtures.AutomationJobsTelegramLinkAndButtonID)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 701001, 701001)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramLinkAndButtonBobID)
	runSteps(t, env)

	text, buttons := shortPaths(t, env, "701001")
	require.Len(t, text, 1)
	require.Len(t, buttons, 1)
	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	assert.NotContains(t, sends[0].String("text"), "shop.test", "the destination does not appear in the message")
	assert.NotContains(t, sends[0].String("reply_markup"), "shop.test")

	for path, target := range map[string]string{text[0]: textLink, buttons[0]: buttonLink} {
		resp := follow(t, env, path, browserUA)
		assert.Equal(t, http.StatusFound, resp.Code)
		assert.Equal(t, target, resp.Header().Get("Location"))
		assert.Equal(t, 1, env.QueuedCount(t, systemevent.TelegramClicked, map[string]any{
			"contactId": fixtures.ContactBobID, "url": target, "automationId": automationID, "integrationId": bot.Integration.ID,
		}), target)
	}
	clicks := testhelper.Queued[*events.TelegramClicked](t, env, systemevent.TelegramClicked)
	require.Len(t, clicks, 2)
	assert.NotZero(t, clicks[0].OutboundMessageID)
	assert.False(t, clicks[0].Machine)
}

// A click of an Automation's Telegram message names the version and the Step id that sent it
// (ADR 0191), as the Event resource shows them beside the Automation.
func TestAClickOfAnAutomationTelegramMessageNamesItsVersionAndStep(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 701001, 701001)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramLinkAndButtonBobID)
	runSteps(t, env)
	text, _ := shortPaths(t, env, "701001")
	require.Len(t, text, 1)
	follow(t, env, text[0], browserUA)

	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	page, err := john.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: fixtures.AcmePublicID, Action: siteapi.NewOptString(systemevent.TelegramClicked),
		ContactId: siteapi.NewOptEntityId(siteapi.EntityId(fixtures.ContactBobID)),
	})
	require.NoError(t, err)

	require.Len(t, page.Items, 1)
	click := page.Items[0].Properties.Value
	assert.JSONEq(t, `"`+publicid.Encode(fixtures.AutomationJobsTelegramLinkAndButtonID)+`"`, string(click[systemevent.AutomationIDProperty]))
	assert.JSONEq(t, `"`+publicid.Encode(fixtures.AutomationJobsTelegramLinkAndButtonVersionID)+`"`, string(click[systemevent.AutomationVersionIDProperty]))
	assert.JSONEq(t, `"c8fc3bb4-c049-5b2f-882e-a269977ee912"`, string(click[systemevent.AutomationStepIDProperty]), "the Telegram Step")
}

func TestTheSameUrlOfAMessageKeepsOneShortLink(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 702001, 702001)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramSameURLBobID)
	runSteps(t, env)

	text, buttons := shortPaths(t, env, "702001")

	assert.Equal(t, []string{text[0], text[0]}, text)
	assert.Equal(t, text[:1], buttons, "the text and the button share the token")
	assert.Equal(t, 1, env.DB.TrackedLink.Query().Where(trackedlink.URL(buttonLink)).CountX(t.Context()))
}

func TestTheUnsubscribeLinkOfATelegramMessageIsNotTracked(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 703001, 703001)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramOfferAndStopBobID)
	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	require.Len(t, sends, 1)
	hrefs := hrefOf.FindAllStringSubmatch(sends[0].String("text"), -1)
	require.Len(t, hrefs, 2)
	assert.Contains(t, hrefs[0][1], "/c/")
	assert.Contains(t, hrefs[1][1], "/e/u/", "the opt-out link goes straight to the unsubscribe page")
}

func TestAnUnknownShortLinkLeadsNowhereAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	leadsNowhere(t, follow(t, env, "/c/nosuchtoken", browserUA), "an unknown short link")
	assert.Zero(t, env.QueuedCount(t, systemevent.TelegramClicked, nil))
}

// Lacuna's draft links its offer in the text and the button URL in its button; Ben is one of its
// recipients.
func TestTelegramsLinkPreviewFetcherIsMachineEngagementAndAPersonSetsTheRollupAndTheFigure(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.LacunaTelegram(t)
	id := int64(fixtures.BroadcastLacunaTelegramClicksID)
	require.NoError(t, env.SendBroadcastThrough(t, env.OutboundModule(), id))
	text, buttons := shortPaths(t, env, benChat)
	clicked := func() bool {
		return env.DB.OutboundMessage.Query().Where(outboundmessage.BroadcastID(id), outboundmessage.ContactID(fixtures.ContactLacunaBenID)).OnlyX(ctx).ClickedAt != nil
	}

	resp := follow(t, env, text[0], telegramUA)
	assert.Equal(t, http.StatusFound, resp.Code, "the preview fetcher is redirected like anyone")
	assert.Equal(t, textLink, resp.Header().Get("Location"))
	assert.False(t, clicked(), "a machine click sets no rollup")
	assert.Zero(t, figuresOf(t, env, id).Clicked)

	follow(t, env, buttons[0], browserUA)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.True(t, clicked(), "a person's click sets the recipient's rollup")
	assert.Equal(t, 1, figuresOf(t, env, id).Clicked)
	report, err := testhelper.Module[*broadcasts.Module](env).Report(ctx, env.DB.Scoped(fixtures.LacunaID), id)
	require.NoError(t, err)
	assert.Equal(t, 1, report.Clicked, "the Telegram report shows clicked")
	assert.Nil(t, report.Opened)

	clicks := testhelper.Queued[*events.TelegramClicked](t, env, systemevent.TelegramClicked)
	require.Len(t, clicks, 2)
	assert.True(t, clicks[0].Machine)
	assert.False(t, clicks[1].Machine)
	assert.Equal(t, id, clicks[1].BroadcastID)
	assert.Equal(t, benChat, clicks[1].Destination, "the click names the chat the message went to")
}

// telegram.clicked is a Trigger like email.clicked: a person's click enrolls the Contact, and a hit
// by software starts nothing (ADR 0053, 0083). Fixture: the Automation the fixtures trigger on
// telegram.clicked.
func TestAnAutomationTriggeredByATelegramClickIgnoresAMachineClick(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTelegram(t)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramOfferLiamID)
	runSteps(t, env)
	text, _ := shortPaths(t, env, "70001") // Liam's fixture chat
	consume := func() []jobs.EvaluateTriggerArgs {
		return triggersOn(t, env, systemevent.TelegramClicked)
	}

	follow(t, env, text[0], telegramUA)
	assert.Empty(t, consume(), "the preview fetcher starts nothing")

	follow(t, env, text[0], browserUA)
	triggers := consume()
	require.Len(t, triggers, 1)
	require.NoError(t, jobs.NewEvaluateTriggerWorker(env.DB, testhelper.Module[*automations.StepExecution](env)).Work(ctx, job(triggers[0])))
	run, err := env.DB.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationOnTelegramClickedID), automationrun.ContactID(fixtures.ContactLiamID)).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, systemevent.TelegramClicked, *run.EventAction)
	assert.Equal(t, textLink, run.EventProperties["url"])
}
