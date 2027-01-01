package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	"github.com/getsphericon/sphericon/ent/integration"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The External API (and MCP, projected from it) creates and Test sends an SMS Broadcast through SMS's own
// endpoints (ADR 0210).
func TestExternalSMSBroadcastIsCreated(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.CreateSMSBroadcastInput{
		Name: "Flash sale", Variants: testhelper.ExternalSMSVariants("Hi {{ first_name }}"),
		IntegrationID: externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationAcmeSmsID)),
		SegmentID:     externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	}

	// test writes: the SMS Broadcast is created and keeps its text
	made, err := testhelper.CreateSMSBroadcast(t.Context(), c, form)

	require.NoError(t, err)
	assert.Equal(t, "Hi {{ first_name }}", made.Response.Variants[0].Text)
	stored := storedBroadcast(t, env, testhelper.Key(made.Response.ID))
	assert.Equal(t, channels.SMS, stored.Channel)
	assert.Equal(t, new(int64(fixtures.IntegrationAcmeSmsID)), stored.IntegrationID)
	texts := env.Unscoped.BroadcastVariant.Query().Where(broadcastvariant.BroadcastID(stored.ID)).Select(broadcastvariant.FieldText).StringsX(t.Context())
	assert.Equal(t, []string{"Hi {{ first_name }}"}, texts)
}

func TestExternalSMSBroadcastTestSendGoesToTheOneNumber(t *testing.T) {
	env := testhelper.Setup(t)
	env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.TestSendSMSBroadcastInput{Phone: "+14155550199"}
	params := externalapi.SMSBroadcastsTestSendParams{BroadcastID: entityIDString(fixtures.BroadcastSmsDraftID)}

	// test writes: the test send goes to the one number
	err := testhelper.TestSendSMSBroadcast(t.Context(), c, form, params)

	require.NoError(t, err)
	to := lo.Map(env.SMS.Texts(), func(m testhelper.Text, _ int) string { return m.To })
	assert.Equal(t, []string{"+14155550199"}, to)
}

func TestExternalSMSBroadcastTestSendRefusesAMalformedNumber(t *testing.T) {
	env := testhelper.Setup(t)
	env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.TestSendSMSBroadcastInput{Phone: "not a number"}
	params := externalapi.SMSBroadcastsTestSendParams{BroadcastID: entityIDString(fixtures.BroadcastSmsDraftID)}

	// test writes: a malformed number is refused with 400
	err := testhelper.TestSendSMSBroadcast(t.Context(), c, form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Empty(t, env.SMS.Texts())
}

// SMS reports deliveries, none yet of a Broadcast that has not gone out, and no opens, bounces or
// complaints.
func TestExternalSMSBroadcastReportHasDeliveryFiguresAndNoEmailOnes(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.StagedID, broadcastWrite...))
	params := externalapi.SMSBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastStagedSmsScheduledID)}

	report, err := c.SMSBroadcastsReport(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, report.OpenedCount.Null)
	assert.True(t, report.MachineOpenedCount.Null)
	assert.True(t, report.OpenRate.Null)
	assert.Equal(t, externalapi.NewNilInt32(0), report.DeliveredCount)
	assert.Equal(t, externalapi.NewNilInt32(0), report.UndeliveredCount)
	assert.True(t, report.BouncedCount.Null)
	assert.True(t, report.ComplainedCount.Null)
}

// An Integration a scheduled SMS Broadcast sends through cannot be deleted.
func TestExternalIntegrationOfAScheduledSMSBroadcastIsNotDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TextScheduledID, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite))
	integrationID := storedBroadcast(t, env, fixtures.BroadcastTextScheduledSmsID).IntegrationID

	err := c.IntegrationsDelete(t.Context(), externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(*integrationID)})

	users := usersOfRefusal(t, err)
	ids := lo.Map(users, func(u externalapi.UsedBy, _ int) externalapi.EntityID { return u.ID })
	assert.Contains(t, ids, entityIDString(fixtures.BroadcastTextScheduledSmsID), "the scheduled SMS Broadcast sends through it")
	kept := env.Unscoped.Integration.Query().Where(integration.ID(*integrationID)).ExistX(t.Context())
	assert.True(t, kept)
}

// An SMS Broadcast is updated through SMS's own endpoints, a merge patch (ADR 0119): the link tracking
// written is set, and the text left out is kept. It holds SMS's content only.
func TestExternalSMSBroadcastIsUpdatedThroughItsOwnEndpoints(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	untracked := externalapi.UpdateSMSBroadcastVariantInput{Channel: externalapi.UpdateSMSBroadcastVariantInputChannelSMS, LinkTracking: externalapi.NewOptBool(false)}
	form := &externalapi.UpdateSMSBroadcastInput{Variants: []externalapi.UpdateSMSBroadcastVariantInput{untracked}}
	params := externalapi.SMSBroadcastsUpdateParams{BroadcastID: entityIDString(fixtures.BroadcastSmsDraftID), IfMatch: testhelper.ETag(1)}

	// test writes: the link tracking written is set and the text left out is kept
	updated, err := testhelper.UpdateSMSBroadcast(t.Context(), c, form, params)

	require.NoError(t, err)
	assert.False(t, updated.Variants[0].LinkTracking, "the link tracking written is set")
	assert.Equal(t, "Hello", updated.Variants[0].Text, "the text left out is kept")
	keys := testhelper.JSONKeys(t, &updated.Variants[0])
	assert.Equal(t, []string{"channel", "id", "linkTracking", "text"}, keys)
	variant := env.Unscoped.BroadcastVariant.Query().Where(broadcastvariant.BroadcastID(fixtures.BroadcastSmsDraftID)).OnlyX(t.Context())
	assert.False(t, variant.LinkTracking)
	assert.Equal(t, new("Hello"), variant.Text)
}
