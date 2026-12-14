package jobs_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Telegram consent observations apply in the order they occurred (ADR 0154): within one bot by
// update_id, between bots by the update's date, and of the same moment the refusal wins.

func post(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot, update string) {
	t.Helper()
	reply := env.PostTelegramUpdate(t, bot, update)
	require.Equal(t, http.StatusOK, reply.Code, reply.Body.String())
}

func TestAnOlderUpdateOfTheSameBotChangesNothing(t *testing.T) {
	const date = 1767225600
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	user := mustInt(t, fixtures.BindingLiamDestination)
	post(t, env, bot, testhelper.TelegramMessageAt(101, user, date, "/stop"))
	// Within one bot the update_id orders, whatever the dates say.
	post(t, env, bot, testhelper.TelegramMessageAt(100, user, date+60, "/start"))
	stopped := optedOut(t, env, user)
	superseded := env.Unscoped.Event.Query().Where(
		event.ContactID(fixtures.ContactLiamID), event.Action(systemevent.ContactConsentSuperseded),
	).AllX(t.Context())
	assert.True(t, stopped, "update 100 came before the stop in 101")
	observations := lo.Map(superseded, func(row *ent.Event, _ int) any { return row.Properties["observation"] })
	require.Equal(t, []any{"start"}, observations, "the start is in the history, as changing nothing")
}

// telegramUpdate is an update posted to one of Acme's two bots.
type telegramUpdate struct {
	secondBot bool
	body      string
}

func TestAStopAndAStartOfTheSameMomentOnTwoBotsLeaveTheUserStopped(t *testing.T) {
	const date = 1767225600
	user := mustInt(t, fixtures.BindingLiamDestination)
	stop := telegramUpdate{body: testhelper.TelegramMessageAt(500, user, date, "/stop")}
	start := telegramUpdate{secondBot: true, body: testhelper.TelegramMessageAt(7, user, date, "/start")}
	for name, order := range map[string][]telegramUpdate{"stop first": {stop, start}, "start first": {start, stop}} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bots := map[bool]testhelper.TelegramBot{false: env.AcmeTelegram(t), true: env.AcmeSecondTelegram(t)}
			for _, u := range order {
				post(t, env, bots[u.secondBot], u.body)
			}
			stopped := optedOut(t, env, user)
			assert.True(t, stopped, "a tie between two bots goes to the refusal")
		})
	}
}

func TestALaterStartOnAnotherBotLiftsTheStop(t *testing.T) {
	const date = 1767225600
	env := testhelper.Setup(t)
	first, second := env.AcmeTelegram(t), env.AcmeSecondTelegram(t)
	user := mustInt(t, fixtures.BindingLiamDestination)
	post(t, env, first, testhelper.TelegramMessageAt(500, user, date, "/stop"))
	post(t, env, second, testhelper.TelegramMessageAt(7, user, date+1, "/start"))
	stopped := optedOut(t, env, user)
	assert.False(t, stopped)
}
