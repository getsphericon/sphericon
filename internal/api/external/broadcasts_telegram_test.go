package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The External API creates, reads and edits Telegram Broadcasts through Telegram's own endpoints
// (ADR 0210), and schedules and reports them (ADR 0080).

func TestExternalTelegramBroadcastIsCreated(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.CreateTelegramBroadcastInput{
		Name:          "News",
		Variants:      testhelper.ExternalTelegramVariants("Hello <b>{{ first_name }}</b>"),
		IntegrationID: externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationAcmeTelegramID)),
		SegmentID:     externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	}

	// test writes: the Telegram Broadcast is created and keeps its text
	made, err := testhelper.CreateTelegramBroadcast(t.Context(), c, form)

	require.NoError(t, err)
	assert.Equal(t, "Hello <b>{{ first_name }}</b>", made.Response.Variants[0].Text)
	texts := env.Unscoped.BroadcastVariant.Query().Where(broadcastvariant.BroadcastID(testhelper.Key(made.Response.ID))).
		Select(broadcastvariant.FieldText).StringsX(t.Context())
	assert.Equal(t, []string{"Hello <b>{{ first_name }}</b>"}, texts)
}

// The edit answers Telegram's content only.
func TestExternalTelegramBroadcastTextIsEdited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	edit := externalapi.UpdateTelegramBroadcastVariantInput{Channel: externalapi.UpdateTelegramBroadcastVariantInputChannelTelegram, Text: externalapi.NewOptString("Edited")}
	form := &externalapi.UpdateTelegramBroadcastInput{Variants: []externalapi.UpdateTelegramBroadcastVariantInput{edit}}
	params := externalapi.TelegramBroadcastsUpdateParams{BroadcastID: entityIDString(fixtures.BroadcastTelegramDraftID), IfMatch: testhelper.ETag(1)}

	// test writes: the edited text is answered and stored
	updated, err := testhelper.UpdateTelegramBroadcast(t.Context(), c, form, params)

	require.NoError(t, err)
	assert.Equal(t, "Edited", updated.Variants[0].Text)
	keys := testhelper.JSONKeys(t, &updated.Variants[0])
	assert.Equal(t, []string{"buttons", "channel", "id", "imageUrl", "linkPreview", "text", "unsubscribeButton"}, keys)
	texts := env.Unscoped.BroadcastVariant.Query().Where(broadcastvariant.BroadcastID(fixtures.BroadcastTelegramDraftID)).
		Select(broadcastvariant.FieldText).StringsX(t.Context())
	assert.Equal(t, []string{"Edited"}, texts)
}

func TestExternalTelegramBroadcastReportHasNoOpenOrDeliveryFigures(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.StagedID, broadcastWrite...))
	params := externalapi.TelegramBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastStagedTelegramScheduledID)}

	report, err := c.TelegramBroadcastsReport(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, report.OpenedCount.Null)
	assert.True(t, report.MachineOpenedCount.Null)
	assert.True(t, report.DeliveredCount.Null)
	assert.True(t, report.OpenRate.Null)
	assert.Zero(t, report.PendingCount)
}

// A Telegram draft that names no Integration sends through the Telegram default, and a Workspace
// with a bot and no default has none to schedule it through. Nobot is one.
func TestExternalTelegramBroadcastScheduleIsRefusedWithoutADefaultBot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.NobotID, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend))
	form, _ := broadcastInAnHour()
	params := externalapi.TelegramBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastNobotTelegramDraftID), IfMatch: testhelper.ETag(1)}

	_, err := c.TelegramBroadcastsSchedule(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict, "the Channel has no default Integration to send through")
	stored := storedBroadcast(t, env, fixtures.BroadcastNobotTelegramDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assertNoSendJobQueued(t, env)
}

func TestExternalTelegramBroadcastScheduleIsRefusedForAnOverLongText(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	form, _ := broadcastInAnHour()
	params := externalapi.TelegramBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastTelegramTooLongDraftID), IfMatch: testhelper.ETag(1)}

	_, err := c.TelegramBroadcastsSchedule(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored := storedBroadcast(t, env, fixtures.BroadcastTelegramTooLongDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assertNoSendJobQueued(t, env)
}

func TestExternalTelegramBroadcastOfTheLongestTextIsScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	form, _ := broadcastInAnHour()
	params := externalapi.TelegramBroadcastsScheduleParams{BroadcastID: entityIDString(fixtures.BroadcastTelegramAtLimitDraftID), IfMatch: testhelper.ETag(1)}

	_, err := c.TelegramBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	stored := storedBroadcast(t, env, fixtures.BroadcastTelegramAtLimitDraftID)
	assert.Equal(t, sendstate.Scheduled, stored.SendState)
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
