package hooks_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Telegram Integration reads its bot's updates with the `telegram` adapter (ADR 0254): the hook
// answers what Telegram's webhook needs to know, by the status codes of ADR 0254.

func TestATelegramUpdateIsTakenOnlyWithTheWebhooksSecretToken(t *testing.T) {
	env := setupHooks(t)
	bot := env.AcmeTelegram(t)
	update := testhelper.TelegramMessage(5001, 42, "/start")

	own := env.PostTelegramUpdate(t, bot, update)
	wrong := bot
	wrong.Secret = "not-the-secret"
	other := env.PostTelegramUpdate(t, wrong, update)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, bot.HookPath, strings.NewReader(update))
	missing := env.Serve(req)

	assert.Equal(t, http.StatusOK, own.Code)
	assert.Equal(t, http.StatusForbidden, other.Code)
	assert.Equal(t, http.StatusForbidden, missing.Code)
}

func TestATelegramUpdateWithoutAnIdentityIsMalformedAndOneOfAnotherKindIsAcknowledged(t *testing.T) {
	env := setupHooks(t)
	bot := env.AcmeTelegram(t)

	noID := env.PostTelegramUpdate(t, bot, `{"message":{"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"/stop"}}`)
	edited := env.PostTelegramUpdate(t, bot, `{"update_id":5002,"edited_message":{"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"hi"}}`)
	group := env.PostTelegramUpdate(t, bot, `{"update_id":5003,"message":{"message_id":1,"chat":{"id":-100,"type":"supergroup"},"from":{"id":42},"text":"/stop"}}`)

	assert.Equal(t, http.StatusBadRequest, noID.Code)
	assert.Equal(t, http.StatusOK, edited.Code)
	assert.Equal(t, http.StatusOK, group.Code)
}

// A secret that is valid for one bot's Integration is refused at another's.
func TestATelegramSecretOfOneIntegrationIsRefusedAtAnother(t *testing.T) {
	env := setupHooks(t)
	acme := env.AcmeTelegram(t)
	other := acme
	other.HookPath = "/hooks/omik_test_integrationacmesecondtelegram"

	res := env.PostTelegramUpdate(t, other, testhelper.TelegramMessage(5004, 42, "/start"))

	assert.Equal(t, http.StatusForbidden, res.Code)
}
