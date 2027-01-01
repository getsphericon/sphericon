package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The External API creates, reads and edits Telegram Broadcasts through Telegram's own endpoints
// (ADR 0210), and schedules and reports them (ADR 0080).

func TestExternalTelegramBroadcastIsCreatedEditedAndReportedWithoutOpenOrDeliveryFigures(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)

	// test writes: the Telegram Broadcast is created and keeps its text
	made, err := testhelper.CreateTelegramBroadcast(ctx, c, &externalapi.CreateTelegramBroadcastInput{
		Name:          "News",
		Variants:      testhelper.ExternalTelegramVariants("Hello <b>{{ first_name }}</b>"),
		IntegrationID: externalapi.NewOptNilEntityID(entityIDString(testhelper.Key(bot.Integration.ID))),
		SegmentID:     externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	require.NoError(t, err)
	// test writes: the edited text is read back
	updated, err := testhelper.UpdateTelegramBroadcast(ctx, c, &externalapi.UpdateTelegramBroadcastInput{Variants: []externalapi.UpdateTelegramBroadcastVariantInput{{Channel: externalapi.UpdateTelegramBroadcastVariantInputChannelTelegram, Text: externalapi.NewOptString("Edited")}}},
		externalapi.TelegramBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(made.Response.Revision)), BroadcastID: made.Response.ID})
	require.NoError(t, err)
	read, err := testhelper.GetTelegramBroadcast(ctx, c, externalapi.TelegramBroadcastsGetParams{BroadcastID: made.Response.ID})
	require.NoError(t, err)
	content := testhelper.JSONKeys(t, &read.Variants[0])
	report, err := c.TelegramBroadcastsReport(ctx, externalapi.TelegramBroadcastsReportParams{BroadcastID: made.Response.ID})
	require.NoError(t, err)

	assert.Equal(t, "Hello <b>{{ first_name }}</b>", made.Response.Variants[0].Text)
	assert.Equal(t, "Edited", updated.Variants[0].Text)
	assert.Equal(t, "Edited", read.Variants[0].Text)
	assert.Equal(t, []string{"buttons", "channel", "id", "imageUrl", "linkPreview", "text", "unsubscribeButton"}, content)
	figures := report
	assert.True(t, figures.OpenedCount.Null)
	assert.True(t, figures.MachineOpenedCount.Null)
	assert.True(t, figures.DeliveredCount.Null)
	assert.True(t, figures.OpenRate.Null)
	assert.Zero(t, figures.PendingCount)
}

// A Telegram draft that names no Integration sends through the Telegram default, and a Workspace
// with a bot and no default has none to schedule it through. Nobot is one.
func TestExternalTelegramBroadcastScheduleIsRefusedWithoutADefaultBot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.NobotID, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend))

	_, err := c.TelegramBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.TelegramBroadcastsScheduleParams{
			IfMatch: testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastNobotTelegramDraftID)), BroadcastID: entityIDString(fixtures.BroadcastNobotTelegramDraftID),
		})

	testhelper.ExternalRefusal(t, err, http.StatusConflict, "the Channel has no default Integration to send through")
}

func TestExternalTelegramBroadcastScheduleIsRefusedForAnOverLongText(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend)
	schedule := func(id int64) error {
		_, err := c.TelegramBroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
			externalapi.TelegramBroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, id)), BroadcastID: entityIDString(id)})
		return err
	}

	tooLong := schedule(fixtures.BroadcastTelegramTooLongDraftID)
	atTheLimit := schedule(fixtures.BroadcastTelegramAtLimitDraftID)

	testhelper.ExternalRefusal(t, tooLong, http.StatusBadRequest)
	assert.NoError(t, atTheLimit)
}

// Telegram has no Test send (ADR 0080): its address has no Test send operation, and nothing is
// texted or sent.
func TestExternalTelegramBroadcastHasNoTestSend(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, authorScopes...)

	rec := send(t, env, bearer, http.MethodPost, applink.At(paths.API, "telegram-broadcasts", testhelper.ID(fixtures.BroadcastTelegramDraftID), "test-send").String(),
		`{}`, map[string]string{"Content-Type": jsonType})

	assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	assert.Empty(t, env.SMS.Texts(), "nothing was texted")
}
