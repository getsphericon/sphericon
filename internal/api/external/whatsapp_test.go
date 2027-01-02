package external_test

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	firstWhatsAppNumber  = "1111111111"
	secondWhatsAppNumber = "2222222222"
)

// The business numbers of Chatline's two fixture senders: not the ones a test connects at runtime,
// as a number is claimed once in the Instance.
const (
	chatFirstNumber  = "4841111111"
	chatSecondNumber = "4842222222"
	// chatAppKey names the address of the app of Chatline's Connection.
	chatAppKey = "omik_test_chatline_app"
)

// whatsAppEnv is an Instance with a connected Meta app whose two numbers are Integrations.
type whatsAppEnv struct {
	*testhelper.TestEnv

	workspace     int64
	c             *externalapi.Client
	connection    externalapi.EntityID
	first, second externalapi.EntityID
}

// chatline is the fixture Workspace Chatline: a Meta app whose two numbers are Integrations, saved
// and registered. The client holds the scopes of the WhatsApp tests.
func chatline(t *testing.T, opts ...testhelper.Option) whatsAppEnv {
	t.Helper()
	env := testhelper.Setup(t, opts...)
	// The fake Graph API serves from the first Account.
	env.Meta.Account(testhelper.MetaToken)
	env.Meta.SetNumber(chatSecondNumber, testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_10K"})
	token := env.ScopedBearerFor(t, fixtures.ChatlineID,
		apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase, apitokens.ScopeContactsExport,
		apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite, apitokens.ScopeAttentionRead,
		apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend,
		apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish, apitokens.ScopeEventsWrite)
	return whatsAppEnv{
		TestEnv: env, workspace: fixtures.ChatlineID, c: env.ExternalWithToken(t, token),
		connection: entityIDString(fixtures.ChatlineID),
		first:      entityIDString(fixtures.IntegrationChatlineFirstSenderID),
		second:     entityIDString(fixtures.IntegrationChatlineSecondNumberID),
	}
}

// ingest is the address of the hook of the Integration with the ingest key.
func (e whatsAppEnv) ingest(key string) string {
	return paths.HookEndpoint.Link(key).On(testhelper.Module[*config.Config](e.TestEnv).LinkOrigin())
}

// appIngest is the address of the hook of the Connection with the ingest key.
func (e whatsAppEnv) appIngest(key string) string {
	return paths.ConnectionHookEndpoint.Link(key).On(testhelper.Module[*config.Config](e.TestEnv).LinkOrigin())
}

// post delivers a webhook to the first Chatline number's hook, signed by the app. The builders write
// the number and the recipient of the Acme tests, which Chatline's take the place of.
func (e whatsAppEnv) post(t *testing.T, body string) int {
	t.Helper()
	return e.PostMetaWebhook(t, e.ingest(fixtures.IntegrationChatlineFirstSenderIngestKey), testhelper.MetaAppSecret, chatBody(body)).Code
}

// postToApp delivers a webhook of the app's own address.
func (e whatsAppEnv) postToApp(t *testing.T, changes ...string) int {
	t.Helper()
	address := e.appIngest(chatAppKey)
	return e.PostMetaWebhook(t, address, testhelper.MetaAppSecret, chatBody(appWebhook(changes...))).Code
}

func chatBody(body string) string {
	return strings.NewReplacer(firstWhatsAppNumber, chatFirstNumber, secondWhatsAppNumber, chatSecondNumber,
		whatsAppRecipient[1:], fixtures.ContactChatlineTessPhone[1:]).Replace(body)
}

// StoredEvents are TestEnv's in Acme alone: other Workspaces hold WhatsApp's Events of their own.
func (e whatsAppEnv) StoredEvents(t *testing.T, actions ...string) []*ent.Event {
	t.Helper()
	return lo.Filter(e.TestEnv.StoredEvents(t, actions...), func(ev *ent.Event, _ int) bool { return ev.WorkspaceID == e.workspace })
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

func (e whatsAppEnv) refreshQuota(t *testing.T) {
	t.Helper()
	connection, err := strconv.ParseInt(string(e.connection), 10, 64)
	require.NoError(t, err)
	// test writes: the hourly quota refresh is what every caller checks the readings of.
	e.EnqueueJob(t, integrations.RefreshQuotaArgs{WorkspaceID: e.workspace, ConnectionID: connection})
	e.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
}

// attention is the Needs attention items about a refused account or sender.
func (e whatsAppEnv) attention(t *testing.T) []externalapi.AttentionKind {
	t.Helper()
	res, err := e.c.AttentionGet(t.Context())
	require.NoError(t, err)
	return lo.FilterMap(res.Items, func(item externalapi.AttentionItem, _ int) (externalapi.AttentionKind, bool) {
		return item.Kind, item.Kind == externalapi.AttentionKindConnectionProviderRefused || item.Kind == externalapi.AttentionKindIntegrationProviderRefused
	})
}

func TestExternalWhatsAppShowsANumbersIntegration(t *testing.T) {
	env := chatline(t)

	res, err := env.c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: env.first})

	require.NoError(t, err)
	assert.Equal(t, externalapi.IntegrationChannelWhatsapp, res.Response.Channel)
	assert.Equal(t, testhelper.MetaProviderID, res.Response.Provider)
	serialized := testhelper.JSONOf(t, &res.Response)
	assert.NotContains(t, serialized, testhelper.MetaToken)
	// The number's callbacks come to the hook itself: there is no adapter to paste into.
	assert.Empty(t, res.Response.InboundAdapters)
}

func TestExternalWhatsAppConnectsANumberOnce(t *testing.T) {
	env := chatline(t)
	senders := env.Unscoped.Integration.Query().Where(integration.WorkspaceID(env.workspace))
	before, err := senders.Clone().IDs(t.Context())
	require.NoError(t, err)

	_, err = env.addNumber(t.Context(), "The same number", chatFirstNumber)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	after, err := senders.IDs(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, before, after)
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

func TestExternalWhatsAppChecksEachNumber(t *testing.T) {
	for name, opts := range map[string][]testhelper.Option{
		"embedded": nil, "remote": {testhelper.RemoteProviderExecution()},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t, opts...)

			// test writes: the check is the operation under test.
			report, err := env.c.ConnectionsCreateCheck(t.Context(), externalapi.ConnectionsCreateCheckParams{ConnectionID: env.connection})

			require.NoError(t, err)
			checked := lo.SliceToMap(report.Senders, func(sender externalapi.ConnectionSenderCheck) (externalapi.EntityID, externalapi.ConnectionCheckState) {
				return sender.IntegrationID, sender.Availability
			})
			available := externalapi.ConnectionCheckStateAvailable
			assert.Equal(t, map[externalapi.EntityID]externalapi.ConnectionCheckState{
				env.first: available, env.second: available,
				entityIDString(fixtures.IntegrationChatlineDisabledNumberID): available,
				entityIDString(fixtures.IntegrationChatlineLockedNumberID):   available,
			}, checked)
		})
	}
}

// Each number has its own throughput.
func TestExternalWhatsAppShowsANumbersThroughput(t *testing.T) {
	for name, tc := range map[string]struct {
		integration int64
		perSecond   int32
	}{
		"standard": {fixtures.IntegrationChatlineFirstSenderID, 80},
		"high":     {fixtures.IntegrationChatlineSecondNumberID, 1000},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			res, err := env.c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: entityIDString(tc.integration)})

			require.NoError(t, err)
			assert.Equal(t, externalapi.NewNilInt32(tc.perSecond), res.Response.ThroughputPerSecond)
		})
	}
}

func TestExternalWhatsAppShowsTheAccountsLimit(t *testing.T) {
	env := chatline(t)

	res, err := env.c.ConnectionsGet(t.Context(), externalapi.ConnectionsGetParams{ConnectionID: env.connection})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilInt32(1000), res.Response.ProviderLimit.PerDay.Limit)
}

// The messaging limit is the account's, the lowest read among its numbers, and none when no number
// has one.
func TestExternalWhatsAppRefreshReadsBothLimits(t *testing.T) {
	high := func(limit string) testhelper.MetaNumber {
		return testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: limit}
	}
	unlimited := high("TIER_UNLIMITED")
	for name, tc := range map[string]struct {
		numbers map[string]testhelper.MetaNumber
		perDay  []int
	}{
		"the lowest limit": {map[string]testhelper.MetaNumber{chatFirstNumber: high("TIER_250")}, []int{250}},
		"no limit": {map[string]testhelper.MetaNumber{
			chatFirstNumber: unlimited, chatSecondNumber: unlimited, "4845555555": unlimited, "4847777777": unlimited,
		}, []int{0}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			for number, reported := range tc.numbers {
				env.Meta.SetNumber(number, reported)
			}

			env.refreshQuota(t)

			account, err := env.Unscoped.ConnectionProviderState.Query().
				Where(connectionproviderstate.ConnectionID(fixtures.ConnectionChatlineID)).Only(t.Context())
			require.NoError(t, err)
			first, err := env.Unscoped.IntegrationProviderState.Query().
				Where(integrationproviderstate.IntegrationID(fixtures.IntegrationChatlineFirstSenderID)).Only(t.Context())
			require.NoError(t, err)
			perDay := []int{lo.FromPtr(account.ProviderMaxPerDay)}
			assert.Equal(t, tc.perDay, perDay)
			assert.Equal(t, 1000, lo.FromPtr(first.ProviderMaxPerSecond))
		})
	}
}

// Meta's refusal of the token holds the Connection, of a number its Integration alone; a number that
// is not connected is held.
func TestExternalWhatsAppACheckOrRefreshHoldsWhatMetaRefuses(t *testing.T) {
	check := func(t *testing.T, env whatsAppEnv) {
		t.Helper()
		// test writes: the check is the operation under test.
		_, err := env.c.ConnectionsCreateCheck(t.Context(), externalapi.ConnectionsCreateCheckParams{ConnectionID: env.connection})
		require.NoError(t, err)
	}
	for name, tc := range map[string]struct {
		meta func(*testhelper.FakeMeta)
		act  func(*testing.T, whatsAppEnv)
		held []string
	}{
		"a refused token": {func(m *testhelper.FakeMeta) { m.Refuse(testhelper.MetaToken, 190) }, check, []string{"account 4841000"}},
		"a locked number": {func(m *testhelper.FakeMeta) { m.Refuse(chatFirstNumber, 131031) }, check, []string{"sender 4841001"}},
		"a number not connected": {
			func(m *testhelper.FakeMeta) {
				m.SetNumber(chatFirstNumber, testhelper.MetaNumber{Status: "DISCONNECTED", Throughput: "STANDARD", MessagingLimit: "TIER_1K"})
			},
			func(t *testing.T, env whatsAppEnv) { t.Helper(); env.refreshQuota(t) }, []string{"sender 4841001"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			tc.meta(env.Meta)

			tc.act(t, env)

			held := env.refusalsHeld(t)
			assert.Equal(t, tc.held, held)
		})
	}
}

// A sender shows which of the two holds it.
func TestExternalWhatsAppShowsTheHoldOfARefusal(t *testing.T) {
	refused := externalapi.NewNilHoldReason(externalapi.HoldReasonProviderRefused)
	none := externalapi.NilHoldReason{Null: true}
	for name, tc := range map[string]struct {
		integration        int64
		connection, sender externalapi.NilHoldReason
	}{
		"a refused account": {fixtures.IntegrationChatlineRefusedAccountNumberID, refused, none},
		"a locked number":   {fixtures.IntegrationChatlineLockedNumberID, none, refused},
		"neither":           {fixtures.IntegrationChatlineFirstSenderID, none, none},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			res, err := env.c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: entityIDString(tc.integration)})

			require.NoError(t, err)
			assert.Equal(t, tc.connection, res.Response.ConnectionHold)
			assert.Equal(t, tc.sender, res.Response.SenderHold)
		})
	}
}

func TestExternalWhatsAppARefusalNeedsAttention(t *testing.T) {
	env := chatline(t)

	items := env.attention(t)

	assert.ElementsMatch(t, []externalapi.AttentionKind{
		externalapi.AttentionKindConnectionProviderRefused, externalapi.AttentionKindIntegrationProviderRefused,
	}, items)
}

func TestExternalWhatsAppNewCredentialsLiftAConnectionsHold(t *testing.T) {
	env := chatline(t)
	id := entityIDString(fixtures.ConnectionChatlineRefusedID)
	authorization := env.Meta.Account("a-new-token")
	// The same Meta app as the Connection's: another one is another Connection.
	authorization.Values.Value["appId"] = "1000000006"

	_, err := env.c.ConnectionsUpdate(t.Context(), &externalapi.UpdateConnectionInput{
		Name: "Refused", Authorization: externalapi.NewOptConnectionAuthorizationInput(authorization),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: id, IfMatch: testhelper.ETag(1)})

	require.NoError(t, err)
	state, err := env.Unscoped.ConnectionProviderState.Query().
		Where(connectionproviderstate.ConnectionID(fixtures.ConnectionChatlineRefusedID)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, state.ProviderRefusedAt)
}

func TestExternalWhatsAppSavingASenderLiftsItsHold(t *testing.T) {
	env := chatline(t)

	_, err := env.c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("Unlocked number")},
		externalapi.IntegrationsUpdateParams{IntegrationID: entityIDString(fixtures.IntegrationChatlineLockedNumberID), IfMatch: testhelper.ETag(1)})

	require.NoError(t, err)
	state, err := env.Unscoped.IntegrationProviderState.Query().
		Where(integrationproviderstate.IntegrationID(fixtures.IntegrationChatlineLockedNumberID)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, state.ProviderRefusedAt)
}
