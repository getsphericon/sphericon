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
	twilio := testhelper.Key(account.Integration.ID)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	// test writes: the SMS Broadcast is created and keeps its text
	made, err := testhelper.CreateSMSBroadcast(ctx, c, &externalapi.CreateSmsBroadcastInput{
		Name: "Flash sale", Content: testhelper.ExternalSMSContent("Hi {{ first_name }}"),
		IntegrationId: externalapi.NewOptNilEntityId(entityIDString(twilio)),
		SegmentId:     externalapi.NewOptEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	require.NoError(t, err)
	// test writes: the test send goes to the one number
	tested := testhelper.TestSendSMSBroadcast(ctx, c, &externalapi.TestSendSmsBroadcastInput{Phone: "+14155550199"},
		externalapi.SmsBroadcastsTestSendParams{BroadcastId: made.Response.ID})
	// test writes: a malformed number is refused with 400
	badNumber := testhelper.TestSendSMSBroadcast(ctx, c, &externalapi.TestSendSmsBroadcastInput{Phone: "not a number"},
		externalapi.SmsBroadcastsTestSendParams{BroadcastId: made.Response.ID})
	_, err = c.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(made.Response.ID))))), BroadcastId: made.Response.ID})
	require.NoError(t, err)
	report, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastId: made.Response.ID})
	require.NoError(t, err)
	deleted := c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationId: entityIDString(twilio)})

	assert.Equal(t, "Hi {{ first_name }}", made.Response.Content.Text)
	require.NoError(t, tested)
	assert.Equal(t, []string{"+14155550199"}, lo.Map(env.Twilio.Messages(), func(m twiliotest.Message, _ int) string { return m.To }))
	testhelper.ExternalRefusal(t, badNumber, http.StatusBadRequest)
	figures := report
	assert.True(t, figures.OpenedCount.Null)
	assert.True(t, figures.MachineOpenedCount.Null)
	assert.True(t, figures.OpenRate.Null)
	assert.Equal(t, externalapi.NewNilInt32(0), figures.DeliveredCount, "SMS reports deliveries, none yet")
	assert.Equal(t, externalapi.NewNilInt32(0), figures.UndeliveredCount)
	assert.True(t, figures.BouncedCount.Null)
	assert.True(t, figures.ComplainedCount.Null)
	users := usersOfRefusal(t, deleted)
	assert.Contains(t, lo.Map(users, func(u externalapi.UsedBy, _ int) externalapi.EntityId { return u.ID }), made.Response.ID,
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

	before, err := testhelper.GetSMSBroadcast(ctx, c, externalapi.SmsBroadcastsGetParams{BroadcastId: id})
	require.NoError(t, err)
	// test writes: the link tracking written is set and the text left out is kept
	updated, err := testhelper.UpdateSMSBroadcast(ctx, c, &externalapi.UpdateSmsBroadcastInput{Content: externalapi.NewOptSmsBroadcastContentInput(untracked)},
		externalapi.SmsBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(before.Revision)), BroadcastId: id})
	require.NoError(t, err)
	content := testhelper.JSONKeys(t, &updated.Content)

	assert.True(t, before.Content.LinkTracking)
	assert.False(t, updated.Content.LinkTracking, "the link tracking written is set")
	assert.Equal(t, "Hello", updated.Content.Text, "the text left out is kept")
	assert.Equal(t, []string{"channel", "linkTracking", "text"}, content)
}
