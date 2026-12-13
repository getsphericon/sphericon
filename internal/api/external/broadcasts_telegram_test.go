package external_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The External API creates, reads and edits Telegram Broadcasts through Telegram's own endpoints
// (ADR 0210), and schedules and reports them (ADR 0080).

func TestExternalTelegramBroadcastIsCreatedEditedAndReportedWithoutOpenOrDeliveryFigures(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)

	// test writes: the create over /api is the operation under test: the Telegram Broadcast answers as asserted
	made, err := testhelper.CreateTelegramBroadcast(ctx, c, &externalapi.CreateTelegramBroadcastInput{
		Name:          "News",
		Content:       testhelper.ExternalTelegramContent("Hello <b>{{ first_name }}</b>"),
		IntegrationId: externalapi.NewOptNilEntityId(entityIDString(testhelper.Key(bot.Integration.ID))),
		SegmentId:     externalapi.NewOptEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	require.NoError(t, err)
	// test writes: the update over /api is the operation under test: the Telegram Broadcast answers as asserted
	updated, err := testhelper.UpdateTelegramBroadcast(ctx, c, &externalapi.UpdateTelegramBroadcastInput{Content: testhelper.ExternalTelegramContent("Edited")},
		externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(made.Response.Revision)), ID: made.Response.ID})
	require.NoError(t, err)
	read, err := testhelper.GetTelegramBroadcast(ctx, c, externalapi.BroadcastsGetParams{ID: made.Response.ID})
	require.NoError(t, err)
	content := testhelper.JSONKeys(t, &read.Content)
	report, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: made.Response.ID})
	require.NoError(t, err)

	assert.Equal(t, "Hello <b>{{ first_name }}</b>", made.Response.Content.Text)
	assert.Equal(t, "Edited", updated.Content.Text)
	assert.Equal(t, "Edited", read.Content.Text)
	assert.Equal(t, []string{"buttons", "channel", "imageUrl", "linkPreview", "text", "unsubscribeButton"}, content)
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

	_, err := c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{
			IfMatch: testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastNobotTelegramDraftID)), ID: entityIDString(fixtures.BroadcastNobotTelegramDraftID),
		})

	testhelper.ExternalRefusal(t, err, http.StatusConflict, "the Channel has no default Integration to send through")
}

func TestExternalTelegramBroadcastScheduleIsRefusedForAnOverLongText(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend)
	create := func(text string, integrationID int64) externalapi.EntityId {
		in := &externalapi.CreateTelegramBroadcastInput{
			Name: "News", Content: testhelper.ExternalTelegramContent(text), IntegrationId: externalapi.NewOptNilEntityId(entityIDString(integrationID)),
			SegmentId: externalapi.NewOptEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID)),
		}
		// test writes: the create over /api is the operation under test: the Telegram Broadcast answers as asserted
		b, err := testhelper.CreateTelegramBroadcast(ctx, c, in)
		require.NoError(t, err)
		return b.Response.ID
	}
	schedule := func(id externalapi.EntityId) error {
		_, err := c.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
			externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id))))), ID: id})
		return err
	}
	botID := testhelper.Key(bot.Integration.ID)

	tooLong := schedule(create(strings.Repeat("a", 4097), botID))
	atTheLimit := schedule(create(strings.Repeat("a", 4096), botID))

	testhelper.ExternalRefusal(t, tooLong, http.StatusBadRequest)
	assert.NoError(t, atTheLimit)
}

// Telegram has no Test send (ADR 0080): a Test send body that names Telegram is no body of the
// operation, and nothing is texted or sent.
func TestExternalTelegramBroadcastHasNoTestSend(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, authorScopes...)

	rec := send(t, env, bearer, http.MethodPost, "/api/broadcasts/"+strconv.FormatInt(fixtures.BroadcastTelegramDraftID, 10)+"/test-send",
		`{"channel":"telegram"}`, map[string]string{"Content-Type": jsonType})

	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Empty(t, env.Twilio.Messages(), "nothing was texted")
}
