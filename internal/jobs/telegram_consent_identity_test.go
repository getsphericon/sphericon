package jobs_test

import (
	"cmp"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestMalformedTelegramIdentityCannotRedeemATokenOrResume(t *testing.T) {
	for _, identity := range []string{"", `null`, `"1001"`, `-1`, `1.5`, `true`, `{}`, `[]`, `9223372036854775808`} {
		t.Run("update_id "+cmp.Or(identity, "absent"), func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := env.AcmeTelegram(t)
			stop := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1000, optOutUser, "/stop"))
			require.Equal(t, http.StatusOK, stop.Code)
			update := testhelper.TelegramMessage(1001, optOutUser, "/start "+fixtures.StartTokenAcmeOpenToken)
			update = testhelper.EditJSON(t, update, func(update map[string]any) {
				delete(update, "update_id")
				if identity != "" {
					update["update_id"] = json.RawMessage(identity)
				}
			})

			reply := env.PostTelegramUpdate(t, bot, update)

			require.Equal(t, http.StatusBadRequest, reply.Code)
			stopped := optedOut(t, env, optOutUser)
			assert.True(t, stopped)
			token := env.Unscoped.StartToken.GetX(t.Context(), fixtures.StartTokenAcmeOpenID)
			assert.Nil(t, token.UsedAt)
			bound := env.Unscoped.Binding.Query().Where(binding.WorkspaceID(fixtures.AcmeID), binding.Destination("4101")).ExistX(t.Context())
			assert.False(t, bound)
			resumes := env.QueuedEnvelopes(t, sendingevents.NameTelegramResumeObserved)
			assert.Empty(t, resumes)
		})
	}
}

// The Bot API HTTP boundary is the only observable output of the nondurable acknowledgement.
func TestMalformedTelegramIdentityCannotStopOrAcknowledge(t *testing.T) {
	for name, update := range map[string]string{
		"text":   testhelper.TelegramMessage(1001, optOutUser, "/stop"),
		"button": pressed(1001, optOutUser, 77, "cb-invalid", "unsubscribe"),
		"block":  memberStatus(1001, optOutUser, "kicked"),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := env.AcmeTelegram(t)
			update = testhelper.EditJSON(t, update, func(update map[string]any) { update["update_id"] = nil })

			reply := env.PostTelegramUpdate(t, bot, update)

			require.Equal(t, http.StatusBadRequest, reply.Code)
			stopped := optedOut(t, env, optOutUser)
			assert.False(t, stopped)
			stops := env.QueuedEnvelopes(t, sendingevents.NameTelegramStopObserved)
			assert.Empty(t, stops)
			answers := env.Telegram.RequestsOf(telegramtest.AnswerCallbackQuery)
			assert.Empty(t, answers)
		})
	}
}
