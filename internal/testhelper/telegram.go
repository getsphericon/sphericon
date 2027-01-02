package testhelper

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// SaveTelegramToken saves a bot token on the Connection the sender sends through, as an Owner does to
// recover a bot or to rotate its token. A bot is one account of the whole Instance, so the token
// replaces the one of the sender's own account and never opens a second one.
func SaveTelegramToken(t *testing.T, c *siteapi.Client, workspace, sender siteapi.EntityID, token string) (*siteapi.ConnectionResource, error) {
	t.Helper()
	row, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceID: workspace, IntegrationID: sender})
	require.NoError(t, err)
	cfg, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	// test writes: the sender uses the newly saved credentials.
	return c.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
		Name: siteapi.Name(row.Name), Authorization: siteapi.NewOptConnectionAuthorizationInput(SiteAccess(nil, map[string]string{"token": token})),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspace, ConnectionID: cfg.ConnectionID.Value})
}

// TelegramBot is a fixture Telegram Integration and its bot, as the fake Bot API
// (env.Telegram) knows it.
type TelegramBot struct {
	// Integration is the Integration as the Site API reads it.
	Integration *siteapi.SiteIntegrationResource
	ID          int64
	Username    string
	Token       string
	// HookPath is the path of the Integration's Ingest hook, and Secret the webhook secret
	// Telegram sends back with every update: what PostTelegramUpdate posts with.
	HookPath string
	Secret   string
}

// The bot of the fixture Integration IntegrationAcmeTelegram, as fixtures/integrations.yml stores it.
const (
	AcmeTelegramBotID    = 7001
	AcmeTelegramUsername = "acme_fixture_bot"
	AcmeTelegramToken    = "7001:AAfixturetokenacmebot00000000000000"
	AcmeTelegramSecret   = "fixture-acme-webhook-secret"
)

// AcmeTelegram adds the bot of the fixture Integration IntegrationAcmeTelegram to the fake Bot API
// and returns it: the Telegram Integration of Acme a test sends through, binds on or posts updates
// to. It is the default Telegram Integration of Acme: the one a merge tag or the tracker issues
// start links for. A test of connecting a bot connects one of its own through the API.
func (env *TestEnv) AcmeTelegram(t *testing.T) TelegramBot {
	t.Helper()
	return env.fixtureTelegram(t, fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.IntegrationAcmeTelegramID, TelegramBot{
		ID: AcmeTelegramBotID, Username: AcmeTelegramUsername, Token: AcmeTelegramToken,
		HookPath: paths.Hooks + fixtures.IntegrationAcmeTelegramIngestKey, Secret: AcmeTelegramSecret,
	})
}

// The bot of the fixture Integration IntegrationOrScenariosTelegram, as fixtures/integrations.yml
// stores it.
const (
	OrScenariosTelegramBotID    = 9382
	OrScenariosTelegramUsername = "orscenarios_fixture_bot"
	OrScenariosTelegramToken    = "9382:AAfixturetokenorscenariosbot0000000"
)

// OrScenariosTelegram adds the bot of IntegrationOrScenariosTelegram to the fake Bot API and returns
// it: the Telegram Integration of OrScenarios, which has no member to read it through
// (AcmeTelegram reads its Integration as Acme's owner), so it returns the bot alone.
func (env *TestEnv) OrScenariosTelegram(t *testing.T) TelegramBot {
	t.Helper()
	return env.addBot(TelegramBot{ID: OrScenariosTelegramBotID, Username: OrScenariosTelegramUsername, Token: OrScenariosTelegramToken})
}

// The bot of the fixture Integration IntegrationTrackChannelsTelegram, as fixtures/integrations.yml
// stores it.
const (
	TrackChannelsTelegramBotID    = 9602
	TrackChannelsTelegramUsername = "trackchannels_fixture_bot"
	TrackChannelsTelegramToken    = "9602:AAfixturetokentrackchannelsbot00000"
)

// TrackChannelsTelegram adds the bot of IntegrationTrackChannelsTelegram to the fake Bot API and
// returns it: the Telegram Integration of TrackChannels, which has no member to read it through,
// so it returns the bot alone.
func (env *TestEnv) TrackChannelsTelegram(t *testing.T) TelegramBot {
	t.Helper()
	return env.addBot(TelegramBot{ID: TrackChannelsTelegramBotID, Username: TrackChannelsTelegramUsername, Token: TrackChannelsTelegramToken})
}

// The bot of the fixture Integration IntegrationAcmeSecondTelegram, as fixtures/integrations.yml
// stores it.
const (
	AcmeSecondTelegramBotID    = 7800
	AcmeSecondTelegramUsername = "acme_second_fixture_bot"
	AcmeSecondTelegramToken    = "7800:AAfixturetokenacmesecondbot00000000"
	AcmeSecondTelegramSecret   = "fixture-acme-second-webhook-secret"
)

// AcmeSecondTelegram adds the bot of the fixture Integration IntegrationAcmeSecondTelegram to the
// fake Bot API and returns it: a Telegram Integration of Acme besides AcmeTelegram's, for a test
// that needs two bots. It is not the default of its Channel and holds no Binding.
func (env *TestEnv) AcmeSecondTelegram(t *testing.T) TelegramBot {
	t.Helper()
	return env.fixtureTelegram(t, fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.IntegrationAcmeSecondTelegramID, TelegramBot{
		ID: AcmeSecondTelegramBotID, Username: AcmeSecondTelegramUsername, Token: AcmeSecondTelegramToken,
		HookPath: paths.Hooks + fixtures.IntegrationAcmeSecondTelegramIngestKey, Secret: AcmeSecondTelegramSecret,
	})
}

// The bot of the fixture Integration IntegrationLacunaTelegram, as fixtures/integrations.yml stores it.
const (
	LacunaTelegramBotID    = 7741
	LacunaTelegramUsername = "lacuna_fixture_bot"
	LacunaTelegramToken    = "7741:AAfixturetokenlacunabot000000000000"
	LacunaTelegramSecret   = "fixture-lacuna-webhook-secret"
)

// LacunaTelegram is AcmeTelegram for Lacuna's fixture Integration IntegrationLacunaTelegram: the bot
// of the Workspace whose Telegram Broadcasts go to every Contact it holds, with the fixture's
// Bindings on it.
func (env *TestEnv) LacunaTelegram(t *testing.T) TelegramBot {
	t.Helper()
	return env.fixtureTelegram(t, fixtures.LacunaOwnerLenaEmail, fixtures.LacunaID, fixtures.IntegrationLacunaTelegramID, TelegramBot{
		ID: LacunaTelegramBotID, Username: LacunaTelegramUsername, Token: LacunaTelegramToken,
		HookPath: paths.Hooks + fixtures.IntegrationLacunaTelegramIngestKey, Secret: LacunaTelegramSecret,
	})
}

// The bot of the fixture Integration IntegrationDomTelegramBot, as fixtures/integrations.yml stores it.
const (
	DomTelegramBotID    = 9503
	DomTelegramUsername = "domtelegram_fixture_bot"
	DomTelegramToken    = "9503:AAfixturetokendomtelegrambot0000000"
	DomTelegramSecret   = "fixture-domtelegram-webhook-secret"
)

// DomTelegram is LacunaTelegram for IntegrationDomTelegramBot: the bot of a Workspace under a
// Telegram cap of one a day, with Tia in two chats on it.
func (env *TestEnv) DomTelegram(t *testing.T) TelegramBot {
	t.Helper()
	return env.fixtureTelegram(t, fixtures.DomCap1OwnerEmail, fixtures.DomTelegramID, fixtures.IntegrationDomTelegramBotID, TelegramBot{
		ID: DomTelegramBotID, Username: DomTelegramUsername, Token: DomTelegramToken,
		HookPath: paths.Hooks + fixtures.IntegrationDomTelegramBotIngestKey, Secret: DomTelegramSecret,
	})
}

// The bot of the fixture Integration IntegrationNobotTelegram, as fixtures/integrations.yml stores it.
const (
	NobotTelegramBotID    = 7901
	NobotTelegramUsername = "nobot_fixture_bot"
	NobotTelegramToken    = "7901:AAfixturetokennobot0000000000000000"
	NobotTelegramSecret   = "fixture-nobot-webhook-secret"
)

// NobotTelegram is AcmeTelegram for the Telegram Integration of the fixture Workspace Nobot, which
// has no default Telegram bot: the Workspace of the tests that find the Channel with no default.
func (env *TestEnv) NobotTelegram(t *testing.T) TelegramBot {
	t.Helper()
	return env.fixtureTelegram(t, fixtures.NobotOwnerEmail, fixtures.NobotID, fixtures.IntegrationNobotTelegramID, TelegramBot{
		ID: NobotTelegramBotID, Username: NobotTelegramUsername, Token: NobotTelegramToken,
		HookPath: paths.Hooks + fixtures.IntegrationNobotTelegramIngestKey, Secret: NobotTelegramSecret,
	})
}

// The bots of the fixture Integrations IntegrationJtTelegramBotA and IntegrationJtTelegramBotB, as
// fixtures/integrations.yml stores them.
const (
	JtTelegramBotAID       = 9194
	JtTelegramBotAUsername = "jttelegram_a_fixture_bot"
	JtTelegramBotAToken    = "9194:AAfixturetokenjttelegrambota0000000"
	JtTelegramBotASecret   = "fixture-jttelegram-a-webhook-secret"
	JtTelegramBotBID       = 9195
	JtTelegramBotBUsername = "jttelegram_b_fixture_bot"
	JtTelegramBotBToken    = "9195:AAfixturetokenjttelegrambotb0000000"
	JtTelegramBotBSecret   = "fixture-jttelegram-b-webhook-secret"
)

// JtTelegram adds bot A of the fixture Workspace JtTelegram (IntegrationJtTelegramBotA, its default
// Telegram Integration) to the fake Bot API and returns it: the bot of the Telegram scenario tests,
// whose fixture Contacts already hold Bindings on it (the BindingJtTelegram* rows), so a test does not
// bind them itself.
func (env *TestEnv) JtTelegram(t *testing.T) TelegramBot {
	t.Helper()
	return env.fixtureTelegram(t, fixtures.JtTelegramOwnerEmail, fixtures.JtTelegramID, fixtures.IntegrationJtTelegramBotAID, TelegramBot{
		ID: JtTelegramBotAID, Username: JtTelegramBotAUsername, Token: JtTelegramBotAToken,
		HookPath: paths.Hooks + fixtures.IntegrationJtTelegramBotAIngestKey, Secret: JtTelegramBotASecret,
	})
}

// JtTelegramB is JtTelegram for bot B (IntegrationJtTelegramBotB), the second Telegram Integration of
// JtTelegram, which is not its default.
func (env *TestEnv) JtTelegramB(t *testing.T) TelegramBot {
	t.Helper()
	return env.fixtureTelegram(t, fixtures.JtTelegramOwnerEmail, fixtures.JtTelegramID, fixtures.IntegrationJtTelegramBotBID, TelegramBot{
		ID: JtTelegramBotBID, Username: JtTelegramBotBUsername, Token: JtTelegramBotBToken,
		HookPath: paths.Hooks + fixtures.IntegrationJtTelegramBotBIngestKey, Secret: JtTelegramBotBSecret,
	})
}

// JlTelegram adds the bot of the fixture Telegram Integration integrationID of a JlTg Workspace
// (JlTgBob, JlTgBothBots, JlTgCarol, JlTgTwoChats, JlTgVisitor) to the fake Bot API and returns it: the
// bot of the Telegram opt-out and visitor tests of internal/jobs, whose fixture Contacts hold their
// Bindings already. The JlTg bots share one convention, written in fixtures/integrations.yml: the bot
// id is the Integration id, the username jl_fixture_bot_<id>, the token <id>:AAfixturetokenjlbot0000000000000000,
// the webhook secret fixture-jl-webhook-secret-<id> and the ingest key omik_test_integrationjltelegram<id>.
func (env *TestEnv) JlTelegram(t *testing.T, workspace, integrationID int64) TelegramBot {
	t.Helper()
	return env.fixtureTelegram(t, fixtures.JlTelegramOwnerEmail, workspace, integrationID, TelegramBot{
		ID: integrationID, Username: fmt.Sprintf("jl_fixture_bot_%d", integrationID),
		Token:    fmt.Sprintf("%d:AAfixturetokenjlbot0000000000000000", integrationID),
		HookPath: paths.Hooks + fmt.Sprintf("omik_test_integrationjltelegram%d", integrationID),
		Secret:   fmt.Sprintf("fixture-jl-webhook-secret-%d", integrationID),
	})
}

// fixtureTelegram adds the bot of a fixture Telegram Integration of the Workspace to the fake Bot
// API and returns it with the Integration as the Site API reads it to owner.
func (env *TestEnv) fixtureTelegram(t *testing.T, owner string, workspace, integrationID int64, bot TelegramBot) TelegramBot {
	t.Helper()
	bot = env.addBot(bot)
	bot.Integration = env.fixtureIntegration(t, owner, workspace, integrationID)
	return bot
}

// addBot adds the bot to the fake Bot API and returns it.
func (env *TestEnv) addBot(bot TelegramBot) TelegramBot {
	env.Telegram.AddBotToken(bot.ID, bot.Username, bot.Token)
	return bot
}

// fixtureIntegration is a fixture Integration of the Workspace as the Site API reads it to owner.
func (env *TestEnv) fixtureIntegration(t *testing.T, owner string, workspace, id int64) *siteapi.SiteIntegrationResource {
	t.Helper()
	row, err := env.SiteActor(t, owner).SiteIntegrationsGet(t.Context(),
		siteapi.SiteIntegrationsGetParams{WorkspaceID: EID[siteapi.EntityID](workspace), IntegrationID: EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	return row
}

// PostTelegramUpdate posts a Bot API update (its JSON) to the bot's Ingest hook as Telegram does,
// with the webhook's secret header, and returns the response.
func (env *TestEnv) PostTelegramUpdate(t *testing.T, bot TelegramBot, update string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, bot.HookPath, strings.NewReader(update))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", bot.Secret)
	return env.Serve(req)
}

// BindTelegram binds the Telegram user to the Contact on the bot as a person does: a start link
// is issued for the Contact and the user sends the bot its `/start <token>`. The chat is the
// user's private one, and the update ids are the ones the call takes from updateID. The Contact and
// the bot are Acme's; BindTelegramIn binds in another fixture Workspace.
func (env *TestEnv) BindTelegram(t *testing.T, bot TelegramBot, contactID, userID, updateID int64) {
	t.Helper()
	env.BindTelegramIn(t, fixtures.AcmeID, bot, contactID, userID, updateID)
}

// BindTelegramIn is BindTelegram for a Contact and a bot of the fixture Workspace: the start link is
// issued through the fixture token of that Workspace that has exactly the scope contacts:write.
func (env *TestEnv) BindTelegramIn(t *testing.T, workspaceID int64, bot TelegramBot, contactID, userID, updateID int64) {
	t.Helper()
	botID := externalapi.EntityID(bot.Integration.ID)
	// test writes: the helper is the start link issue of the binding that callers assert
	link, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeContactsWrite)).TelegramStartLinksIssue(t.Context(),
		&externalapi.IssueTelegramStartLinkInput{IntegrationID: externalapi.NewOptNilEntityID(botID)},
		externalapi.TelegramStartLinksIssueParams{ContactID: EID[externalapi.EntityID](contactID)})
	require.NoError(t, err)
	env.StartTelegram(t, bot, updateID, userID, link.URL)
}

// StartTelegram posts the update of person `from` pressing Start with the link's token to the bot.
func (env *TestEnv) StartTelegram(t *testing.T, bot TelegramBot, updateID, from int64, link string) {
	t.Helper()
	u, err := url.Parse(link)
	require.NoError(t, err)
	update := TelegramMessage(updateID, from, "/start "+u.Query().Get("start"))
	rec := env.PostTelegramUpdate(t, bot, update)
	require.Equal(t, http.StatusOK, rec.Code)
}

// TelegramMessage is the update Telegram posts when person `from` writes text to the bot in their
// private chat, whose id is theirs; the message id is the update's.
func TelegramMessage(updateID, from int64, text string) string {
	return TelegramMessageAt(updateID, from, telegramDate, text)
}

// TelegramMessageAt is TelegramMessage sent at date (Unix seconds).
func TelegramMessageAt(updateID, from, date int64, text string) string {
	return string(lo.Must(json.Marshal(telegramUpdate{UpdateID: updateID, Message: telegramMessage{
		MessageID: updateID, Date: date, Chat: telegramChat{ID: from, Type: "private"},
		From: telegramSender{ID: from, FirstName: "P"}, Text: text,
	}})))
}

// The update of a text message, in the order Telegram writes its keys: a test that breaks an update
// replaces one of them as text.
type (
	telegramUpdate struct {
		UpdateID int64           `json:"update_id"`
		Message  telegramMessage `json:"message"`
	}
	telegramMessage struct {
		MessageID int64          `json:"message_id"`
		Date      int64          `json:"date"`
		Chat      telegramChat   `json:"chat"`
		From      telegramSender `json:"from"`
		Text      string         `json:"text"`
	}
	telegramChat struct {
		ID   int64  `json:"id"`
		Type string `json:"type"`
	}
	telegramSender struct {
		ID        int64  `json:"id"`
		IsBot     bool   `json:"is_bot"`
		FirstName string `json:"first_name"`
	}
)

// telegramDate is the moment of a TelegramMessage: 2026-01-01T00:00:00Z.
const telegramDate = 1767225600
