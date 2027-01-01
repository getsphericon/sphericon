package hooks_test

import (
	"cmp"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// acmeTelegram is where Acme's bot's updates arrive and the secret its webhook sends, as the fixture
// Integration IntegrationAcmeTelegram stores them.
func acmeTelegram() testhelper.TelegramBot {
	return testhelper.TelegramBot{HookPath: paths.HookEndpoint.Link(fixtures.IntegrationAcmeTelegramIngestKey).String(), Secret: testhelper.AcmeTelegramSecret}
}

// A Telegram Integration reads its bot's updates with the `telegram` adapter (ADR 0254): the hook
// answers what Telegram's webhook needs to know, by the status codes of ADR 0254.

func TestATelegramUpdateIsTakenOnlyWithTheWebhooksSecretToken(t *testing.T) {
	for _, tc := range []struct {
		name, secret string
		status       int
		recorded     []string
	}{
		{"the webhook's own", "", http.StatusOK, []string{sendingevents.NameTelegramStopObserved}},
		{"another", "not-the-secret", http.StatusForbidden, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			bot := acmeTelegram()
			bot.Secret = cmp.Or(tc.secret, bot.Secret)

			res := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(5001, 42, "/stop"))

			assert.Equal(t, tc.status, res.Code)
			queued := queuedNames(t, env)
			assert.ElementsMatch(t, tc.recorded, queued)
		})
	}
}

func TestATelegramUpdateWithNoSecretTokenIsRefused(t *testing.T) {
	env := setupHooks(t)
	bot := acmeTelegram()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, bot.HookPath, strings.NewReader(testhelper.TelegramMessage(5001, 42, "/start")))

	res := env.Serve(req)

	assert.Equal(t, http.StatusForbidden, res.Code)
	queued := queuedNames(t, env)
	assert.Empty(t, queued)
}

func TestATelegramUpdateWithoutAnIdentityIsMalformedAndOneOfAnotherKindIsAcknowledged(t *testing.T) {
	for _, tc := range []struct {
		name, update string
		status       int
	}{
		{"no update id", `{"message":{"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"/stop"}}`, http.StatusBadRequest},
		{"an edited message", `{"update_id":5002,"edited_message":{"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"hi"}}`, http.StatusOK},
		{"a group message", `{"update_id":5003,"message":{"message_id":1,"chat":{"id":-100,"type":"supergroup"},"from":{"id":42},"text":"/stop"}}`, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			bot := acmeTelegram()

			res := env.PostTelegramUpdate(t, bot, tc.update)

			assert.Equal(t, tc.status, res.Code)
		})
	}
}

// A secret that is valid for one bot's Integration is refused at another's.
func TestATelegramSecretOfOneIntegrationIsRefusedAtAnother(t *testing.T) {
	env := setupHooks(t)
	acme := acmeTelegram()
	other := acme
	other.HookPath = paths.HookEndpoint.Link(fixtures.IntegrationAcmeSecondTelegramIngestKey).String()

	res := env.PostTelegramUpdate(t, other, testhelper.TelegramMessage(5004, 42, "/start"))

	assert.Equal(t, http.StatusForbidden, res.Code)
}
