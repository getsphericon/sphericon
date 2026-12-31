package telegramtest_test

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	provider "github.com/getsphericon/integrations/providers/telegram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
)

// The provider against the real Bot API (recorded_test.go). The refusals are asserted against the
// fake Bot API's (telegramtest), which the rest of the suite sends through: what the classification
// of a failed send reads must be what Telegram says.

func TestRecordedGetMeNamesTheBot(t *testing.T) {
	r := recorded(t)

	report, err := r.executor.CheckConnection(t.Context(), botAccount(r.token))

	require.NoError(t, err)
	assert.Equal(t, strconv.FormatInt(r.botID, 10), report.GetAccountId())
	assert.True(t, slices.ContainsFunc(report.GetFeatures(), func(feature *v1.FeatureCheck) bool {
		return feature.GetCapability() == v1.Capability_CAPABILITY_TELEGRAM_BOT &&
			feature.GetUseSettings()["username"] == r.botUsername
	}))
}

func TestRecordedWebhookIsRegistered(t *testing.T) {
	r := recorded(t)

	const hookURL = "https://example.com/hooks/telegram"
	reply, err := r.executor.ConfigureHook(t.Context(), &v1.ConfigureHookRequest{
		Account:        &v1.Account{ProviderId: provider.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"token": r.token})},
		Action:         v1.HookAction_HOOK_ACTION_REGISTER,
		Url:            hookURL,
		Secret:         "recorded-secret_1",
		DiscardPending: true,
	})
	require.NoError(t, err)
	require.True(t, reply.GetRegistered())
	releaseRecordedWebhook(t, r, hookURL)
}

func TestRecordedSendMessageWithButtonsIsAccepted(t *testing.T) {
	r := recorded(t)

	sent, err := r.bot.SendMessage(t.Context(), messaging.TelegramMessage{
		ChatID:            r.chatID,
		Text:              `<b>Recorded</b> message with a <a href="https://example.com/offer">link</a>`,
		Buttons:           []messaging.TelegramButton{{Label: "Open the offer", URL: "https://example.com/offer"}},
		NoLinkPreview:     true,
		UnsubscribeButton: "Unsubscribe",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, sent.MessageID)
}

func TestRecordedSendMessageWithAnImageIsAPhoto(t *testing.T) {
	r := recorded(t)

	sent, err := r.bot.SendMessage(t.Context(), messaging.TelegramMessage{
		ChatID:   r.chatID,
		Text:     "<i>Recorded</i> photo caption",
		ImageURL: "https://telegram.org/img/t_logo.png",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, sent.MessageID)
}

func TestRecordedWrongTokenIsUnauthorized(t *testing.T) {
	r := recorded(t)
	_, executor := fixtureBot(t, provider.DefaultAPIURL, "987654321:BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB", r.transport)
	report, err := executor.CheckConnection(t.Context(), botAccount("987654321:BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"))
	require.NoError(t, err)
	require.Equal(t, v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, report.GetIssue().GetKind())
}

func TestRecordedUnknownChatIsNotFound(t *testing.T) {
	r := recorded(t)

	_, err := r.bot.SendMessage(t.Context(), messaging.TelegramMessage{ChatID: "1", Text: "nobody"})

	requireRefusal(t, telegramtest.ChatNotFound, "chat_not_found", err)
}

func TestRecordedUnknownTagIsBadEntities(t *testing.T) {
	r := recorded(t)

	_, err := r.bot.SendMessage(t.Context(), messaging.TelegramMessage{ChatID: r.chatID, Text: "<foo>"})

	requireRefusal(t, telegramtest.BadEntities, "cannot_parse_entities", err)
}

func TestRecordedPlainHTTPWebhookIsBadWebhook(t *testing.T) {
	r := recorded(t)

	reply, err := r.executor.ConfigureHook(t.Context(), &v1.ConfigureHookRequest{
		Account: &v1.Account{ProviderId: provider.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"token": r.token})},
		Action:  v1.HookAction_HOOK_ACTION_REGISTER,
		Url:     "http://example.com/hooks/telegram",
	})
	require.NoError(t, err)
	require.Equal(t, v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, reply.GetIssue().GetKind())
	require.EqualValues(t, telegramtest.BadWebhook.Code, reply.GetIssue().GetErrorCode())
}

// The person blocked the bot: recorded on its own, with the bot blocked
// (mise run record:telegram -- '^TestRecordedBlocked'). The classification of a failed send takes
// this answer for an opt-out (messaging.TelegramError.Blocked).
func TestRecordedBlockedBotIsBlocked(t *testing.T) {
	r := recorded(t)

	_, err := r.bot.SendMessage(t.Context(), messaging.TelegramMessage{ChatID: r.chatID, Text: "after the block"})

	requireRefusal(t, telegramtest.Blocked, "bot_blocked", err)
	te, ok := errors.AsType[*messaging.TelegramError](err)
	require.True(t, ok)
	assert.True(t, te.Blocked())
}

// requireRefusal checks that the Bot API refusal carries its status and the code of its diagnostic.
func requireRefusal(t *testing.T, want telegramtest.Failure, reason string, err error) {
	t.Helper()
	te, ok := errors.AsType[*messaging.TelegramError](err)
	require.True(t, ok, "a refusal of the Bot API, got %v", err)
	assert.Equal(t, want.Code, te.Code)
	assert.Equal(t, reason, te.Reason())
}
