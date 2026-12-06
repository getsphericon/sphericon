package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The External API (and MCP, projected from it) creates and Test sends an SMS Broadcast through
// SMS's own endpoints (ADR 0210), then schedules and reports it (ADR 0016, 0080); an Integration a scheduled SMS Broadcast sends through cannot be
// deleted.
func TestExternalSMSBroadcastIsCreatedTestSentScheduledAndKeepsItsIntegrationInUse(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.AcmeTwilio(t)
	twilio := int64(account.Integration.ID)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	made, err := c.BroadcastsSmsCreate(ctx, &externalapi.CreateSmsBroadcastInput{
		Name: "Flash sale", Content: testhelper.ExternalSMSContent("Hi {{ first_name }}"),
		IntegrationId: externalapi.NewOptNilEntityId(entityIDString(twilio)),
		SegmentId:     externalapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	})
	require.NoError(t, err)
	tested := c.BroadcastsSmsTestSend(ctx, &externalapi.TestSendSmsBroadcastInput{Phone: "+14155550199"},
		externalapi.BroadcastsSmsTestSendParams{ID: made.ID})
	badNumber := c.BroadcastsSmsTestSend(ctx, &externalapi.TestSendSmsBroadcastInput{Phone: "not a number"},
		externalapi.BroadcastsSmsTestSendParams{ID: made.ID})
	_, err = c.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, int64(made.ID))), ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{ID: made.ID})
	require.NoError(t, err)
	report, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: made.ID})
	require.NoError(t, err)
	deleted := c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{ID: entityIDString(twilio)})

	assert.Equal(t, "Hi {{ first_name }}", made.Content.Text)
	require.NoError(t, tested)
	assert.Equal(t, []string{"+14155550199"}, lo.Map(env.Twilio.Messages(), func(m twiliotest.Message, _ int) string { return m.To }))
	testhelper.ExternalRefusal(t, badNumber, http.StatusUnprocessableEntity)
	figures := report
	assert.True(t, figures.OpenedCount.Null)
	assert.True(t, figures.MachineOpenedCount.Null)
	assert.True(t, figures.OpenRate.Null)
	assert.Equal(t, externalapi.NewNilInt32(0), figures.DeliveredCount, "SMS reports deliveries, none yet")
	assert.Equal(t, externalapi.NewNilInt32(0), figures.UndeliveredCount)
	assert.True(t, figures.BouncedCount.Null)
	assert.True(t, figures.ComplainedCount.Null)
	users := usersOfRefusal(t, deleted)
	assert.Contains(t, lo.Map(users, func(u externalapi.UsedBy, _ int) externalapi.EntityId { return u.ID }), made.ID,
		"the scheduled SMS Broadcast sends through it")
}

// An SMS Broadcast is read and updated through SMS's own endpoints, a merge patch (ADR 0119): the
// link tracking written is set, and the text left out is kept. Its read holds SMS's content only.
func TestExternalSMSBroadcastIsReadAndUpdatedThroughItsOwnEndpoints(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)
	id := entityIDString(fixtures.BroadcastSmsDraftID)
	untracked := externalapi.SmsBroadcastContentInput{Channel: externalapi.SmsBroadcastContentInputChannelSMS, LinkTracking: externalapi.NewOptBool(false)}

	before, err := c.BroadcastsSmsGet(ctx, externalapi.BroadcastsSmsGetParams{ID: id})
	require.NoError(t, err)
	updated, err := c.BroadcastsSmsUpdate(ctx, &externalapi.UpdateSmsBroadcastInput{Revision: before.Revision, Content: externalapi.NewOptSmsBroadcastContentInput(untracked)},
		externalapi.BroadcastsSmsUpdateParams{ID: id})
	require.NoError(t, err)
	content := jsonKeys(t, &updated.Content)

	assert.True(t, before.Content.LinkTracking)
	assert.False(t, updated.Content.LinkTracking, "the link tracking written is set")
	assert.Equal(t, "Hello", updated.Content.Text, "the text left out is kept")
	assert.Equal(t, []string{"channel", "linkTracking", "text"}, content)
}

// A Broadcast of another Channel is not found through SMS's endpoints: Acme's email draft and its
// Telegram draft are read, renamed and test sent through them as one that does not exist, and stay
// as they were.
func TestExternalSMSEndpointsDoNotFindABroadcastOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	c := env.ExternalScoped(t, authorScopes...)
	rename := func(id int64) error {
		_, err := c.BroadcastsSmsUpdate(ctx, &externalapi.UpdateSmsBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, id)), Name: externalapi.NewOptName("Renamed")},
			externalapi.BroadcastsSmsUpdateParams{ID: entityIDString(id)})
		return err
	}
	testSend := func(id int64) error {
		return c.BroadcastsSmsTestSend(ctx, &externalapi.TestSendSmsBroadcastInput{Phone: "+14155550199"}, externalapi.BroadcastsSmsTestSendParams{ID: entityIDString(id)})
	}

	_, readEmail := c.BroadcastsSmsGet(ctx, externalapi.BroadcastsSmsGetParams{ID: draftBroadcast})
	_, readTelegram := c.BroadcastsSmsGet(ctx, externalapi.BroadcastsSmsGetParams{ID: entityIDString(fixtures.BroadcastTelegramDraftID)})
	renamedEmail := rename(fixtures.BroadcastDraftID)
	renamedTelegram := rename(fixtures.BroadcastTelegramDraftID)
	sentEmail := testSend(fixtures.BroadcastDraftID)
	sentTelegram := testSend(fixtures.BroadcastTelegramDraftID)

	testhelper.ExternalRefusal(t, readEmail, http.StatusNotFound)
	testhelper.ExternalRefusal(t, readTelegram, http.StatusNotFound)
	testhelper.ExternalRefusal(t, renamedEmail, http.StatusNotFound)
	testhelper.ExternalRefusal(t, renamedTelegram, http.StatusNotFound)
	testhelper.ExternalRefusal(t, sentEmail, http.StatusNotFound)
	testhelper.ExternalRefusal(t, sentTelegram, http.StatusNotFound)
	assert.Equal(t, fixtures.BroadcastDraftName, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Name, "the email draft is left as it was")
	assert.Equal(t, fixtures.BroadcastTelegramDraftName, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastTelegramDraftID).Name, "the Telegram draft is left as it was")
	mails := env.CustomerMail.Messages()
	assert.Empty(t, mails)
	texts := env.Twilio.Messages()
	assert.Empty(t, texts)
}
