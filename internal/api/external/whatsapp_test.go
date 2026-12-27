package external_test

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	firstWhatsAppNumber  = "1111111111"
	secondWhatsAppNumber = "2222222222"
)

// whatsAppEnv is an Instance with a connected Meta app whose two numbers are Integrations.
type whatsAppEnv struct {
	*testhelper.TestEnv

	c             *externalapi.Client
	connection    externalapi.EntityID
	first, second externalapi.EntityID
}

// StoredEvents are TestEnv's in Acme alone: other Workspaces hold WhatsApp's Events of their own.
func (e whatsAppEnv) StoredEvents(t *testing.T, actions ...string) []*ent.Event {
	t.Helper()
	return lo.Filter(e.TestEnv.StoredEvents(t, actions...), func(ev *ent.Event, _ int) bool { return ev.WorkspaceID == fixtures.AcmeID })
}

func connectWhatsApp(t *testing.T, opts ...testhelper.Option) whatsAppEnv {
	t.Helper()
	env := testhelper.Setup(t, opts...)
	env.Meta.SetNumber(secondWhatsAppNumber, testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_10K"})
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	// test writes: the Connection authorizes a Meta app and saves its first number, through the API on
	// purpose: the save registers the callbacks, which a fixture row would not.
	connection, err := c.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		Name: "Meta app", ProviderID: testhelper.MetaProviderID, Authorization: env.Meta.Account(testhelper.MetaToken),
		Sender: firstSenderOf(testhelper.MetaProviderID, externalapi.IntegrationChannelWhatsapp, testhelper.MetaSender(firstWhatsAppNumber)),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	out := whatsAppEnv{TestEnv: env, c: c, connection: connection.Response.ID}
	out.first = sendersOf(t.Context(), t, c, out.connection)[0].ID
	second, err := out.addNumber(t.Context(), "Second number", secondWhatsAppNumber)
	require.NoError(t, err)
	out.second = second
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	return out
}

func (e whatsAppEnv) addNumber(ctx context.Context, name, number string) (externalapi.EntityID, error) {
	// test writes: saves another number of the Meta app.
	res, err := e.c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
		Name: externalapi.Name(name),
		Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(externalapi.GenericConfigInput{
			Kind: externalapi.GenericConfigInputKindGeneric, ProviderID: testhelper.MetaProviderID,
			ConnectionID: externalapi.NewOptEntityID(e.connection), Channel: externalapi.IntegrationChannelWhatsapp,
			Values: testhelper.MetaSender(number),
		})},
	}, externalapi.IntegrationsCreateParams{})
	if err != nil {
		return "", err
	}
	return res.Response.ID, nil
}

func (e whatsAppEnv) integration(t *testing.T, id externalapi.EntityID) externalapi.IntegrationResource {
	t.Helper()
	res, err := e.c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: id})
	require.NoError(t, err)
	return res.Response
}

func (e whatsAppEnv) limit(t *testing.T) externalapi.ProviderLimitStatus {
	t.Helper()
	res, err := e.c.ConnectionsGet(t.Context(), externalapi.ConnectionsGetParams{ConnectionID: e.connection})
	require.NoError(t, err)
	return res.Response.ProviderLimit
}

func (e whatsAppEnv) check(t *testing.T) *externalapi.ConnectionCheck {
	t.Helper()
	// test writes: the check is what every caller reads the answer of.
	res, err := e.c.ConnectionsCreateCheck(t.Context(), externalapi.ConnectionsCreateCheckParams{ConnectionID: e.connection})
	require.NoError(t, err)
	return res
}

func (e whatsAppEnv) refreshQuota(t *testing.T) {
	t.Helper()
	worker := jobs.NewRefreshConnectionQuotaWorker(e.Unscoped, testhelper.Module[*integrations.EmailProvider](e.TestEnv))
	connection, err := strconv.ParseInt(string(e.connection), 10, 64)
	require.NoError(t, err)
	// test writes: the hourly quota refresh is what every caller checks the readings of.
	require.NoError(t, worker.Work(t.Context(), &river.Job[integrations.RefreshQuotaArgs]{
		JobRow: &rivertype.JobRow{}, Args: integrations.RefreshQuotaArgs{WorkspaceID: fixtures.AcmeID, ConnectionID: connection},
	}))
}

// attention is the Needs attention items about the account and its senders.
func (e whatsAppEnv) attention(t *testing.T) []externalapi.AttentionKind {
	t.Helper()
	res, err := e.ExternalScoped(t, apitokens.ScopeAttentionRead).AttentionGet(t.Context())
	require.NoError(t, err)
	return lo.FilterMap(res.Items, func(item externalapi.AttentionItem, _ int) (externalapi.AttentionKind, bool) {
		return item.Kind, item.Kind == externalapi.AttentionKindConnectionProviderRefused || item.Kind == externalapi.AttentionKindIntegrationProviderRefused
	})
}

func TestExternalWhatsAppConnectsANumberOnce(t *testing.T) {
	env := connectWhatsApp(t)

	first := env.integration(t, env.first)
	assert.Equal(t, externalapi.IntegrationChannelWhatsapp, first.Channel)
	assert.Equal(t, testhelper.MetaProviderID, first.Provider)
	serialized := testhelper.JSONOf(t, &first)
	assert.NotContains(t, serialized, testhelper.MetaToken)
	// The number's callbacks come to the hook itself: there is no adapter to paste into.
	assert.Empty(t, first.InboundAdapters)

	_, err := env.addNumber(t.Context(), "The same number", firstWhatsAppNumber)
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}

func TestExternalWhatsAppSendingIsOfferedOnlyWhereTemplatesAreListed(t *testing.T) {
	env := testhelper.Setup(t)
	list, err := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead).ProvidersList(t.Context())
	require.NoError(t, err)

	offering := lo.FilterMap(list.Items, func(provider externalapi.ProviderCatalogEntry, _ int) (string, bool) {
		return provider.ProviderID, slices.Contains(provider.Capabilities, externalapi.ProviderCapabilityWhatsappSend)
	})
	assert.Equal(t, []string{testhelper.MetaProviderID}, offering)
}

func TestExternalWhatsAppShowsTheCheckAndBothLimits(t *testing.T) {
	for name, opts := range map[string][]testhelper.Option{
		"embedded": nil, "remote": {testhelper.RemoteProviderExecution()},
	} {
		t.Run(name, func(t *testing.T) { showsTheCheckAndBothLimits(t, connectWhatsApp(t, opts...)) })
	}
}

func showsTheCheckAndBothLimits(t *testing.T, env whatsAppEnv) {
	t.Helper()

	report := env.check(t)
	checked := lo.SliceToMap(report.Senders, func(sender externalapi.ConnectionSenderCheck) (externalapi.EntityID, externalapi.ConnectionCheckState) {
		return sender.IntegrationID, sender.Availability
	})
	assert.Equal(t, map[externalapi.EntityID]externalapi.ConnectionCheckState{
		env.first: externalapi.ConnectionCheckStateAvailable, env.second: externalapi.ConnectionCheckStateAvailable,
	}, checked)

	first, second, limit := env.integration(t, env.first), env.integration(t, env.second), env.limit(t)
	assert.Equal(t, externalapi.NewNilInt32(80), first.ThroughputPerSecond)
	assert.Equal(t, externalapi.NewNilInt32(1000), second.ThroughputPerSecond)
	// The messaging limit is the account's: the lowest read among its numbers.
	assert.Equal(t, externalapi.NewNilInt32(1000), limit.PerDay.Limit)

	env.Meta.SetNumber(firstWhatsAppNumber, testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_250"})
	env.refreshQuota(t)

	first, limit = env.integration(t, env.first), env.limit(t)
	assert.Equal(t, externalapi.NewNilInt32(1000), first.ThroughputPerSecond)
	assert.Equal(t, externalapi.NewNilInt32(250), limit.PerDay.Limit)

	env.liftMessagingLimit(t)

	limit = env.limit(t)
	assert.True(t, limit.PerDay.Limit.IsNull(), "no number has a 24-hour limit")
}

func TestExternalWhatsAppARefusedTokenHoldsTheConnection(t *testing.T) {
	env := connectWhatsApp(t)
	env.Meta.Refuse(testhelper.MetaToken, 190)

	env.check(t)

	for _, id := range []externalapi.EntityID{env.first, env.second} {
		sender := env.integration(t, id)
		assert.Equal(t, externalapi.NewNilHoldReason(externalapi.HoldReasonProviderRefused), sender.ConnectionHold)
		assert.True(t, sender.SenderHold.IsNull())
	}
	items := env.attention(t)
	assert.Equal(t, []externalapi.AttentionKind{externalapi.AttentionKindConnectionProviderRefused}, items)

	// New credentials lift it.
	_, err := env.c.ConnectionsUpdate(t.Context(), &externalapi.UpdateConnectionInput{
		Name: "Meta app", Authorization: externalapi.NewOptConnectionSettings(env.Meta.Account("a-new-token")),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: env.connection, IfMatch: testhelper.ETag(env.ConnectionRevision(t.Context(), t, testhelper.Key(env.connection)))})
	require.NoError(t, err)

	sender, items := env.integration(t, env.first), env.attention(t)
	assert.True(t, sender.ConnectionHold.IsNull())
	assert.Empty(t, items)
}

func TestExternalWhatsAppALockedNumberHoldsItsIntegrationAlone(t *testing.T) {
	env := connectWhatsApp(t)
	env.Meta.Refuse(firstWhatsAppNumber, 131031)

	env.check(t)

	held := env.integration(t, env.first)
	assert.Equal(t, externalapi.NewNilHoldReason(externalapi.HoldReasonProviderRefused), held.SenderHold)
	assert.True(t, held.ConnectionHold.IsNull())
	other := env.integration(t, env.second)
	assert.True(t, other.SenderHold.IsNull())
	assert.True(t, other.ConnectionHold.IsNull())
	items := env.attention(t)
	assert.Equal(t, []externalapi.AttentionKind{externalapi.AttentionKindIntegrationProviderRefused}, items)

	// Saving the sender lifts it.
	env.Meta.Accept(firstWhatsAppNumber)
	_, err := env.c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("First number")},
		externalapi.IntegrationsUpdateParams{IntegrationID: env.first, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(env.first)))})
	require.NoError(t, err)

	saved, items := env.integration(t, env.first), env.attention(t)
	assert.True(t, saved.SenderHold.IsNull())
	assert.Empty(t, items)
}

func TestExternalWhatsAppANumberNotConnectedIsHeld(t *testing.T) {
	env := connectWhatsApp(t)
	env.Meta.SetNumber(firstWhatsAppNumber, testhelper.MetaNumber{Status: "DISCONNECTED", Throughput: "STANDARD", MessagingLimit: "TIER_1K"})

	env.refreshQuota(t)

	first, second := env.integration(t, env.first), env.integration(t, env.second)
	assert.Equal(t, externalapi.NewNilHoldReason(externalapi.HoldReasonProviderRefused), first.SenderHold)
	assert.True(t, second.SenderHold.IsNull())
}
