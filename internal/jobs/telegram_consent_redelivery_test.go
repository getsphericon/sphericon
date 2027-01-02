package jobs_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An update Telegram delivers again after a later one changes nothing: what the person did last stands.
// A user no Contact is Bound to has a receipt too.
func TestATelegramUpdateDeliveredAgainDoesNotUndoALaterOne(t *testing.T) {
	const unknownUser = 9191
	liam := mustInt(t, fixtures.BindingLiamDestination)
	for name, c := range map[string]struct {
		bot         func(*testhelper.TestEnv, *testing.T) testhelper.TelegramBot
		user        int64
		first, last string
		stopped     bool
	}{
		"a start before a stop":     {(*testhelper.TestEnv).AcmeTelegram, liam, testhelper.TelegramMessage(1001, liam, "/start"), testhelper.TelegramMessage(1002, liam, "/stop"), true},
		"an unblock before a block": {(*testhelper.TestEnv).AcmeTelegram, liam, memberStatus(1001, liam, "member"), memberStatus(1002, liam, "kicked"), true},
		"a block before an unblock": {(*testhelper.TestEnv).AcmeTelegram, liam, memberStatus(1001, liam, "kicked"), memberStatus(1002, liam, "member"), false},
		"a stop before a start of an unknown user": {(*testhelper.TestEnv).AcmeSecondTelegram, unknownUser,
			testhelper.TelegramMessage(1001, unknownUser, "/stop"), testhelper.TelegramMessage(1002, unknownUser, "/start"), false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := c.bot(env, t)
			for _, update := range []string{c.first, c.last} {
				reply := env.PostTelegramUpdate(t, bot, update)
				require.Equal(t, http.StatusOK, reply.Code)
			}
			before := optedOut(t, env, c.user)
			require.Equal(t, c.stopped, before)

			again := env.PostTelegramUpdate(t, bot, c.first)

			require.Equal(t, http.StatusOK, again.Code)
			after := optedOut(t, env, c.user)
			assert.Equal(t, c.stopped, after)
		})
	}
}
