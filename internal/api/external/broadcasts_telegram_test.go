package external_test

import (
	"net/http"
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

	made, err := c.BroadcastsTelegramCreate(ctx, &externalapi.CreateTelegramBroadcastInput{
		Name:          "News",
		Content:       testhelper.ExternalTelegramContent("Hello <b>{{ first_name }}</b>"),
		IntegrationId: externalapi.NewOptNilEntityId(entityIDString(int64(bot.Integration.ID))),
		SegmentId:     externalapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	})
	require.NoError(t, err)
	updated, err := c.BroadcastsTelegramUpdate(ctx, &externalapi.UpdateTelegramBroadcastInput{Revision: made.Revision, Content: testhelper.ExternalTelegramContent("Edited")},
		externalapi.BroadcastsTelegramUpdateParams{ID: made.ID})
	require.NoError(t, err)
	read, err := c.BroadcastsTelegramGet(ctx, externalapi.BroadcastsTelegramGetParams{ID: made.ID})
	require.NoError(t, err)
	content := jsonKeys(t, &read.Content)
	report, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: made.ID})
	require.NoError(t, err)

	assert.Equal(t, "Hello <b>{{ first_name }}</b>", made.Content.Text)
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

func TestExternalTelegramBroadcastScheduleIsRefusedForARouteThatCannotSendAndForAnOverLongText(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend)
	create := func(text string, integrationID int64) externalapi.EntityId {
		in := &externalapi.CreateTelegramBroadcastInput{
			Name: "News", Content: testhelper.ExternalTelegramContent(text), IntegrationId: externalapi.NewOptNilEntityId(entityIDString(integrationID)),
			SegmentId: externalapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
		}
		b, err := c.BroadcastsTelegramCreate(ctx, in)
		require.NoError(t, err)
		return b.ID
	}
	schedule := func(id externalapi.EntityId) error {
		_, err := c.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, int64(id))), ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
			externalapi.BroadcastsScheduleParams{ID: id})
		return err
	}
	botID := int64(bot.Integration.ID)

	noDefault := schedule(entityIDString(fixtures.BroadcastTelegramDraftID))
	tooLong := schedule(create(strings.Repeat("a", 4097), botID))
	atTheLimit := schedule(create(strings.Repeat("a", 4096), botID))

	testhelper.ExternalRefusal(t, noDefault, http.StatusConflict, "the Channel has no default Integration to send through")
	testhelper.ExternalRefusal(t, tooLong, http.StatusUnprocessableEntity)
	assert.NoError(t, atTheLimit)
}

// Telegram has no Test send endpoint (ADR 0080): SMS's, sent on Telegram's path, finds no route.
func TestExternalTelegramBroadcastHasNoTestSend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalVia(t, env.ScopedBearer(t, authorScopes...), testhelper.RewriteURL("/broadcasts/sms/", "/broadcasts/telegram/"))

	err := c.BroadcastsSmsTestSend(t.Context(), &externalapi.TestSendSmsBroadcastInput{Phone: "+14155550199"},
		externalapi.BroadcastsSmsTestSendParams{ID: entityIDString(fixtures.BroadcastTelegramDraftID)})

	// The router answers a path it has no route for in plain text, not as a problem.
	require.ErrorContains(t, err, "code 404")
	assert.Empty(t, env.Twilio.Messages(), "nothing was texted")
}

// A Broadcast of another Channel is not found through Telegram's endpoints: Acme's email draft and
// its SMS draft are read and renamed through them as one that does not exist, and stay as they were.
func TestExternalTelegramEndpointsDoNotFindABroadcastOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)
	rename := func(id int64) error {
		_, err := c.BroadcastsTelegramUpdate(ctx, &externalapi.UpdateTelegramBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, id)), Name: externalapi.NewOptName("Renamed")},
			externalapi.BroadcastsTelegramUpdateParams{ID: entityIDString(id)})
		return err
	}

	_, readEmail := c.BroadcastsTelegramGet(ctx, externalapi.BroadcastsTelegramGetParams{ID: draftBroadcast})
	_, readSMS := c.BroadcastsTelegramGet(ctx, externalapi.BroadcastsTelegramGetParams{ID: entityIDString(fixtures.BroadcastSmsDraftID)})
	renamedEmail := rename(fixtures.BroadcastDraftID)
	renamedSMS := rename(fixtures.BroadcastSmsDraftID)

	testhelper.ExternalRefusal(t, readEmail, http.StatusNotFound)
	testhelper.ExternalRefusal(t, readSMS, http.StatusNotFound)
	testhelper.ExternalRefusal(t, renamedEmail, http.StatusNotFound)
	testhelper.ExternalRefusal(t, renamedSMS, http.StatusNotFound)
	assert.Equal(t, fixtures.BroadcastDraftName, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Name, "the email draft is left as it was")
	assert.Equal(t, fixtures.BroadcastSmsDraftName, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastSmsDraftID).Name, "the SMS draft is left as it was")
}
