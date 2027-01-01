package external_test

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/starttoken"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The plaintexts of the fixture Start tokens (fixtures/start_tokens.yml): Liam's on Acme's bot, open,
// lapsed and used, and the open one of ContactJtTelegramErasable on bot A of JtTelegram.
const (
	acmeOpenStartToken    = "fixture-start-token-open"
	acmeLapsedStartToken  = "fixture-start-token-lapsed"
	acmeUsedStartToken    = "fixture-start-token-used-open"
	jtTelegramOpenStarter = "fixture-start-token-jttelegram-erasable"
)

func bindingsOf(t *testing.T, env *testhelper.TestEnv, destination string) []string {
	t.Helper()
	rows := env.Unscoped.Binding.Query().Where(binding.Destination(destination)).AllX(t.Context())
	out := make([]string, 0, len(rows))
	for _, b := range rows {
		out = append(out, fmt.Sprintf("contact:%d", *b.ContactID))
	}
	return out
}

// telegramContactIDs are the Contacts the queued Telegram events name, in the order they were published.
func telegramContactIDs(queued []testhelper.QueuedMessage) []string {
	return lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
}

// A start link names the bot that is asked for, the default one when none is, holds a token Telegram
// takes as a start parameter, and lapses after thirty days. Only the token's hash is kept.
func TestAStartLinkIsIssuedForItsBot(t *testing.T) {
	for name, tc := range map[string]struct {
		integrationID externalapi.OptNilEntityID
		bot           int64
		username      string
	}{
		"the default bot": {externalapi.OptNilEntityID{}, fixtures.IntegrationAcmeTelegramID, testhelper.AcmeTelegramUsername},
		"a named bot":     {externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationAcmeSecondTelegramID)), fixtures.IntegrationAcmeSecondTelegramID, testhelper.AcmeSecondTelegramUsername},
	} {
		t.Run(name, func(t *testing.T) {
			now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			link, err := c.TelegramStartLinksIssue(t.Context(), &externalapi.IssueTelegramStartLinkInput{IntegrationID: tc.integrationID},
				externalapi.TelegramStartLinksIssueParams{ContactID: entityIDString(fixtures.ContactBobID)})

			require.NoError(t, err)
			assert.Equal(t, now.Add(30*24*time.Hour), time.Time(link.ExpiresAt).UTC())
			token, found := strings.CutPrefix(link.URL, "https://t.me/"+tc.username+"?start=")
			require.True(t, found, link.URL)
			assert.Regexp(t, `^[A-Za-z0-9_-]{1,64}$`, token)
			kept, err := scoped.New(env.DB, fixtures.AcmeID).StartToken().Query().
				Where(starttoken.TokenHash(credentials.HashSecret(token))).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, fmt.Sprintf("contact:%d bot:%d", fixtures.ContactBobID, tc.bot), fmt.Sprintf("contact:%d bot:%d", lo.FromPtr(kept.ContactID), kept.IntegrationID))
			assert.Equal(t, time.Time(link.ExpiresAt).UTC(), kept.ExpiresAt.UTC())
		})
	}
}

func TestAStartLinkBindsTheChatToItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	update := testhelper.TelegramMessage(900, 555, "/start "+acmeOpenStartToken)

	posted := env.PostTelegramUpdate(t, bot, update)

	assert.Equal(t, http.StatusOK, posted.Code)
	bindings := bindingsOf(t, env, "555")
	assert.Equal(t, []string{fmt.Sprintf("contact:%d", fixtures.ContactLiamID)}, bindings)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, map[string]any{"integrationId": bot.Integration.ID})
	boundContacts := telegramContactIDs(bound)
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactLiamID)}, boundContacts)
}

// Liam's chat is bound and its token used: the update delivered again records nothing more.
func TestARedeliveredStartRecordsNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	before := bindingsOf(t, env, "70001")

	redelivered := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(900, 70001, "/start "+acmeUsedStartToken))

	assert.Equal(t, http.StatusOK, redelivered.Code)
	after := bindingsOf(t, env, "70001")
	assert.Contains(t, before, fmt.Sprintf("contact:%d", fixtures.ContactLiamID))
	assert.ElementsMatch(t, before, after)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound)
}

// A token that has lapsed or been used, a bare `/start`, an unknown token and a start in a group bind
// nothing; the bot is answered all the same.
func TestAStartBindsNothing(t *testing.T) {
	inGroup := func(t *testing.T) string {
		t.Helper()
		return testhelper.Document(t, map[string]any{"update_id": 907, "message": map[string]any{
			"message_id": 1, "date": 1767225600, "chat": map[string]any{"id": -1001, "type": "supergroup"},
			"from": map[string]any{"id": 561, "is_bot": false}, "text": "/start " + acmeOpenStartToken,
		}})
	}
	message := func(text string) func(t *testing.T) string {
		return func(*testing.T) string { return testhelper.TelegramMessage(905, 561, text) }
	}
	for name, update := range map[string]func(t *testing.T) string{
		"a lapsed token":  message("/start " + acmeLapsedStartToken),
		"a used token":    message("/start " + acmeUsedStartToken),
		"a bare start":    message("/start"),
		"no token at all": message("/start not-a-token"),
		"in a group":      inGroup,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := env.AcmeTelegram(t)

			posted := env.PostTelegramUpdate(t, bot, update(t))

			assert.Equal(t, http.StatusOK, posted.Code)
			bindings := bindingsOf(t, env, "561")
			assert.Empty(t, bindings)
			bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
			assert.Empty(t, bound)
		})
	}
}

func TestAnotherBotsStartLinkBindsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	second := env.AcmeSecondTelegram(t)

	env.PostTelegramUpdate(t, second, testhelper.TelegramMessage(904, 559, "/start "+acmeOpenStartToken))

	bindings := bindingsOf(t, env, "559")
	assert.Empty(t, bindings)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound)
}

// The chat of Liam on JtTelegram's bot A starts with another Contact's token and moves to it.
func TestAChatThatStartsWithAnotherContactsTokenMovesToThatContact(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.JtTelegram(t)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(908, 70001, "/start "+jtTelegramOpenStarter))

	chat, err := scoped.New(env.DB, fixtures.JtTelegramID).Binding().Query().
		Where(binding.Destination(fixtures.BindingJtTelegramLiamDestination), binding.IntegrationID(fixtures.IntegrationJtTelegramBotAID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new(int64(fixtures.ContactJtTelegramErasableID)), chat.ContactID)
	unbound := env.QueuedMatching(t, systemevent.TelegramUnbound, nil)
	unboundContacts := telegramContactIDs(unbound)
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactJtTelegramLiamID)}, unboundContacts, "the old Contact is told")
	assert.Equal(t, "moved", unbound[0].Data["via"], "the chat moved to another Contact")
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	boundContacts := telegramContactIDs(bound)
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactJtTelegramErasableID)}, boundContacts)
}

// The command is read in any case, as `/stop` and a bare `/start` are; the token keeps its own.
func TestAStartLinkBindsWhateverTheCaseOfTheCommand(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(910, 563, "/START "+acmeOpenStartToken))

	bindings := bindingsOf(t, env, "563")
	assert.Equal(t, []string{fmt.Sprintf("contact:%d", fixtures.ContactLiamID)}, bindings)
}

// Nobot has a Telegram bot and no default one.
func TestStartLinkRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		contactID     int64
		integrationID externalapi.OptNilEntityID
		status        int
	}{
		"no default Telegram sender": {fixtures.ContactNobotID, externalapi.OptNilEntityID{}, http.StatusBadRequest},
		"an email sender is no bot":  {fixtures.ContactNobotID, externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationNobotDefaultID)), http.StatusBadRequest},
		"no such Contact":            {999999, externalapi.OptNilEntityID{}, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.NobotID, apitokens.ScopeContactsWrite))

			_, err := c.TelegramStartLinksIssue(t.Context(), &externalapi.IssueTelegramStartLinkInput{IntegrationID: tc.integrationID},
				externalapi.TelegramStartLinksIssueParams{ContactID: entityIDString(tc.contactID)})

			testhelper.ExternalRefusal(t, err, tc.status)
			issued, err := scoped.New(env.DB, fixtures.NobotID).StartToken().Query().IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, issued)
		})
	}
}
