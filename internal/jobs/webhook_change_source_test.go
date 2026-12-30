package jobs_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
)

// A person who writes to a bot makes the change themselves, though the Provider brings it (ADR 0421).
func TestAMessageToABotIsDeliveredAsTheContactsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)

	// test writes: the message whose delivery is under test
	rec := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(9001, mustInt(t, fixtures.BindingLiamDestination), "yes please"))
	require.Equal(t, http.StatusOK, rec.Code)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	source := deliveryTo(t, env, fixtures.WebhookCodebasicsTelegramID).ChangeSource(t)
	assert.Equal(t, map[string]any{"kind": "contact", "apiTokenId": nil}, source)
}

// So does one who answers a text with STOP.
func TestASTOPByTextIsTheContactsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)

	rec := env.PostText(t, account.HookURL, "SM4302", fixtures.ContactTexterConfirmedPhone, "STOP")

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	sources := lo.Uniq(lo.Map(env.QueuedEnvelopes(t), func(e events.Envelope, _ int) events.ChangeSource { return e.ChangeSource }))
	assert.Equal(t, []events.ChangeSource{{Kind: changesource.Contact}}, sources)
}

// So does one who stops or blocks a bot.
func TestAStopAndABlockOfABotAreTheContactsOwn(t *testing.T) {
	for name, update := range map[string]string{
		"a stop":  testhelper.TelegramMessage(1001, optOutUser, "/stop"),
		"a block": memberStatus(1001, optOutUser, "kicked"),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := boundBob(t, env)

			rec := env.PostTelegramUpdate(t, bot, update)

			require.Equal(t, http.StatusOK, rec.Code)
			sources := lo.Uniq(lo.Map(env.QueuedEnvelopes(t), func(e events.Envelope, _ int) events.ChangeSource { return e.ChangeSource }))
			assert.Equal(t, []events.ChangeSource{{Kind: changesource.Contact}}, sources)
		})
	}
}
