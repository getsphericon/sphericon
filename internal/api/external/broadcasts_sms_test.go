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
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The External API (and MCP, projected from it) creates and Test sends an SMS Broadcast through
// SMS's own endpoints (ADR 0210), then schedules and reports it (ADR 0016, 0080); an Integration a scheduled SMS Broadcast sends through cannot be
// deleted.
func TestExternalSMSBroadcastIsCreatedTestSentScheduledAndKeepsItsIntegrationInUse(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	twilio := testhelper.Key(account.ID)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	// test writes: the SMS Broadcast is created and keeps its text
	made, err := testhelper.CreateSMSBroadcast(ctx, c, &externalapi.CreateSMSBroadcastInput{
		Name: "Flash sale", Variants: testhelper.ExternalSMSVariants("Hi {{ first_name }}"),
		IntegrationID: externalapi.NewOptNilEntityID(entityIDString(twilio)),
		SegmentID:     externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	require.NoError(t, err)
	// test writes: the test send goes to the one number
	tested := testhelper.TestSendSMSBroadcast(ctx, c, &externalapi.TestSendSMSBroadcastInput{Phone: "+14155550199"},
		externalapi.SMSBroadcastsTestSendParams{BroadcastID: made.Response.ID})
	// test writes: a malformed number is refused with 400
	badNumber := testhelper.TestSendSMSBroadcast(ctx, c, &externalapi.TestSendSMSBroadcastInput{Phone: "not a number"},
		externalapi.SMSBroadcastsTestSendParams{BroadcastID: made.Response.ID})
	_, err = c.SMSBroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.SMSBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(made.Response.ID))))), BroadcastID: made.Response.ID})
	require.NoError(t, err)
	report, err := c.SMSBroadcastsReport(ctx, externalapi.SMSBroadcastsReportParams{BroadcastID: made.Response.ID})
	require.NoError(t, err)
	deleted := c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(twilio)})

	assert.Equal(t, "Hi {{ first_name }}", made.Response.Variants[0].Text)
	require.NoError(t, tested)
	assert.Equal(t, []string{"+14155550199"}, lo.Map(env.SMS.Texts(), func(m testhelper.Text, _ int) string { return m.To }))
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
	assert.Contains(t, lo.Map(users, func(u externalapi.UsedBy, _ int) externalapi.EntityID { return u.ID }), made.Response.ID,
		"the scheduled SMS Broadcast sends through it")
}

// An SMS Broadcast is read and updated through SMS's own endpoints, a merge patch (ADR 0119): the
// link tracking written is set, and the text left out is kept. Its read holds SMS's content only.
func TestExternalSMSBroadcastIsReadAndUpdatedThroughItsOwnEndpoints(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)
	id := entityIDString(fixtures.BroadcastSmsDraftID)
	untracked := externalapi.UpdateSMSBroadcastVariantInput{Channel: externalapi.UpdateSMSBroadcastVariantInputChannelSMS, LinkTracking: externalapi.NewOptBool(false)}

	before, err := testhelper.GetSMSBroadcast(ctx, c, externalapi.SMSBroadcastsGetParams{BroadcastID: id})
	require.NoError(t, err)
	// test writes: the link tracking written is set and the text left out is kept
	updated, err := testhelper.UpdateSMSBroadcast(ctx, c, &externalapi.UpdateSMSBroadcastInput{Variants: []externalapi.UpdateSMSBroadcastVariantInput{untracked}},
		externalapi.SMSBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(before.Revision)), BroadcastID: id})
	require.NoError(t, err)
	content := testhelper.JSONKeys(t, &updated.Variants[0])

	assert.True(t, before.Variants[0].LinkTracking)
	assert.False(t, updated.Variants[0].LinkTracking, "the link tracking written is set")
	assert.Equal(t, "Hello", updated.Variants[0].Text, "the text left out is kept")
	assert.Equal(t, []string{"channel", "id", "linkTracking", "text"}, content)
}
