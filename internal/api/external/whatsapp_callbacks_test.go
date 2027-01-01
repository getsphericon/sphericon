package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const foreignCallback = "https://other.example.com/whatsapp"

func (e whatsAppEnv) hook(t *testing.T, id string) siteapi.HookOwnership {
	t.Helper()
	got, err := e.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteIntegrationsInspectHook(t.Context(), siteapi.SiteIntegrationsInspectHookParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID), IntegrationID: siteapi.EntityID(id),
	})
	require.NoError(t, err)
	return got.Ownership
}

func (e whatsAppEnv) register(t *testing.T, id string) siteapi.HookOwnership {
	t.Helper()
	// test writes: the repair of the Integration page is the operation under test.
	got, err := e.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteIntegrationsConfigureHook(t.Context(),
		&siteapi.HookActionInput{Action: siteapi.HookActionInputActionRegister},
		siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID), IntegrationID: siteapi.EntityID(id)})
	require.NoError(t, err)
	return got.Ownership
}

// writes are the writes of the number's callback address Meta received.
func (e whatsAppEnv) writes() []testhelper.MetaRequest {
	return lo.Filter(e.Meta.Requests(), func(r testhelper.MetaRequest, _ int) bool { return r.Method == http.MethodPost })
}

// registered is Chatline whose app and numbers have their callbacks at Meta.
func registered(t *testing.T, opts ...testhelper.Option) whatsAppEnv {
	t.Helper()
	env := chatline(t, opts...)
	env.Meta.SetOwnAppCallback(env.ingest("connections", chatAppKey))
	env.Meta.SetNumberCallback(chatFirstNumber, env.ingest(fixtures.IntegrationChatlineFirstSenderIngestKey))
	env.Meta.SetNumberCallback(chatSecondNumber, env.ingest(fixtures.IntegrationChatlineSecondNumberIngestKey))
	return env
}

// callbackSettings is the sender's generic configuration, which holds the state of its callback.
func callbackSettings(t *testing.T, row *externalapi.IntegrationResource) externalapi.GenericConfig {
	t.Helper()
	cfg, ok := row.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	return cfg
}

// createThirdNumber saves a third number of Chatline's Meta app.
func createThirdNumber(t *testing.T, env whatsAppEnv) *externalapi.IntegrationResource {
	t.Helper()
	env.Meta.SetNumber("4843333333", testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_10K"})
	// test writes: saving another number of the Meta app is the operation under test.
	res, err := env.c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: "Third number",
		Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(externalapi.GenericConfigInput{
			Kind: externalapi.GenericConfigInputKindGeneric, ProviderID: testhelper.MetaProviderID,
			ConnectionID: externalapi.NewOptEntityID(env.connection), Channel: externalapi.IntegrationChannelWhatsapp,
			Values: testhelper.MetaSender("4843333333"),
		})},
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	return &res.Response
}

// The repair of an Integration page writes the app's address, subscribed to messages and preferences,
// and the number's own.
func TestExternalWhatsAppRegisterWritesTheCallbacks(t *testing.T) {
	for name, opts := range map[string][]testhelper.Option{
		"embedded": nil, "remote": {testhelper.RemoteProviderExecution()},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t, opts...)

			ownership := env.register(t, string(env.first))

			app, fields, number := env.Meta.AppCallback(), env.Meta.AppFields(), env.Meta.NumberCallback(chatFirstNumber)
			assert.Equal(t, siteapi.HookOwnershipOwned, ownership)
			assert.Equal(t, env.ingest("connections", chatAppKey), app)
			assert.ElementsMatch(t, []string{"messages", "user_preferences"}, fields)
			assert.Equal(t, env.ingest(fixtures.IntegrationChatlineFirstSenderIngestKey), number)
		})
	}
}

// A callback another system holds, on the number or on the app, is left alone.
func TestExternalWhatsAppAForeignCallbackIsLeftAlone(t *testing.T) {
	for name, hold := range map[string]func(env whatsAppEnv){
		"on the number": func(env whatsAppEnv) { env.Meta.SetNumberCallback(chatFirstNumber, foreignCallback) },
		"on the app": func(env whatsAppEnv) {
			env.Meta.SetNumberCallback(chatFirstNumber, "")
			env.Meta.SetAppCallback(foreignCallback)
		},
	} {
		t.Run("inspected "+name, func(t *testing.T) {
			env := registered(t)
			hold(env)

			ownership := env.hook(t, string(env.first))

			assert.Equal(t, siteapi.HookOwnershipHeld, ownership)
		})
		t.Run("registered "+name, func(t *testing.T) {
			env := registered(t)
			hold(env)

			ownership := env.register(t, string(env.first))

			written := env.writes()
			assert.Equal(t, siteapi.HookOwnershipHeld, ownership)
			assert.Empty(t, written)
		})
	}
}

func TestExternalWhatsAppInspectTellsWhoHoldsTheCallback(t *testing.T) {
	for name, tc := range map[string]struct {
		env  func(t *testing.T) whatsAppEnv
		want siteapi.HookOwnership
	}{
		"nobody": {func(t *testing.T) whatsAppEnv { t.Helper(); return chatline(t) }, siteapi.HookOwnershipFree},
		"us":     {func(t *testing.T) whatsAppEnv { t.Helper(); return registered(t) }, siteapi.HookOwnershipOwned},
	} {
		t.Run(name, func(t *testing.T) {
			env := tc.env(t)

			ownership := env.hook(t, string(env.first))

			assert.Equal(t, tc.want, ownership)
		})
	}
}

// Saving a number registers its own address at Meta.
func TestExternalWhatsAppAddingANumberRegistersItsCallback(t *testing.T) {
	for name, opts := range map[string][]testhelper.Option{
		"embedded": nil, "remote": {testhelper.RemoteProviderExecution()},
	} {
		t.Run(name, func(t *testing.T) {
			env := registered(t, opts...)

			row := createThirdNumber(t, env)

			cfg, number := callbackSettings(t, row), env.Meta.NumberCallback("4843333333")
			assert.Equal(t, externalapi.CallbackSetupRegistered, cfg.CallbackSetup.Value)
			assert.Equal(t, row.HookURL, number)
		})
	}
}

// A number added while another system holds the app's address is saved, with nothing written: the
// page has what to paste into Meta.
func TestExternalWhatsAppAddsANumberBehindAForeignAppCallbackAsManual(t *testing.T) {
	env := chatline(t)
	env.Meta.SetAppCallback(foreignCallback)

	row := createThirdNumber(t, env)

	written, held := env.writes(), env.Meta.AppCallback()
	cfg := callbackSettings(t, row)
	assert.Empty(t, written)
	assert.Equal(t, foreignCallback, held)
	assert.Equal(t, externalapi.CallbackSetupManual, cfg.CallbackSetup.Value)
	assert.Equal(t, externalapi.NewOptString(env.ingest("connections", chatAppKey)), cfg.AccountCallback.Value.URL)
	assert.Equal(t, externalapi.NewOptString("fixture-verify-token"), cfg.AccountCallback.Value.VerifyToken)
	assert.NotEmpty(t, cfg.VerifyToken.Value)
	assert.NotEmpty(t, row.HookURL)
}

func TestExternalWhatsAppRefusedRegistrationIsManual(t *testing.T) {
	env := registered(t)
	env.Meta.RefuseRegistration("4843333333", 200)

	row := createThirdNumber(t, env)

	cfg := callbackSettings(t, row)
	assert.Equal(t, externalapi.CallbackSetupManual, cfg.CallbackSetup.Value)
	assert.NotEmpty(t, cfg.VerifyToken.Value)
	assert.NotEmpty(t, row.HookURL)
}

// storedIngestKey is the ingest key of the Integration's row.
func storedIngestKey(t *testing.T, env whatsAppEnv, id int64) string {
	t.Helper()
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	return row.IngestKey
}

// Meta checks an address before it takes it, so the number moves once the new key is saved; a
// refusal keeps the old one.
func TestExternalWhatsAppARefusedKeyRotationKeepsTheCallback(t *testing.T) {
	env := registered(t)
	env.Meta.RefuseRegistration(chatFirstNumber, 200)

	_, refused := env.c.IntegrationKeyRotationsCreate(t.Context(), externalapi.IntegrationKeyRotationsCreateParams{IntegrationID: env.first})

	problem := testhelper.ExternalRefusal(t, refused, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/config")
	key, address := storedIngestKey(t, env, fixtures.IntegrationChatlineFirstSenderID), env.Meta.NumberCallback(chatFirstNumber)
	assert.Equal(t, fixtures.IntegrationChatlineFirstSenderIngestKey, key)
	assert.Equal(t, env.ingest(fixtures.IntegrationChatlineFirstSenderIngestKey), address)
}

func TestExternalWhatsAppKeyRotationMovesTheNumbersCallback(t *testing.T) {
	env := registered(t)

	_, err := env.c.IntegrationKeyRotationsCreate(t.Context(), externalapi.IntegrationKeyRotationsCreateParams{IntegrationID: env.first})

	require.NoError(t, err)
	key, address := storedIngestKey(t, env, fixtures.IntegrationChatlineFirstSenderID), env.Meta.NumberCallback(chatFirstNumber)
	assert.NotEqual(t, fixtures.IntegrationChatlineFirstSenderIngestKey, key)
	assert.Equal(t, env.ingest(key), address)
}

// A deleted Connection takes its app's address off, and leaves one another system holds.
func TestExternalWhatsAppADeletedConnectionReleasesOnlyItsOwnAppCallback(t *testing.T) {
	for name, tc := range map[string]struct {
		holder func(whatsAppEnv) string
		left   string
	}{
		"its own":   {holder: func(e whatsAppEnv) string { return e.ingest("connections", "omik_test_chatline_unused_app") }},
		"another's": {holder: func(whatsAppEnv) string { return foreignCallback }, left: foreignCallback},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			env.Meta.SetAppCallback(tc.holder(env))

			// test writes: the deletion of the Connection is the operation under test.
			err := env.c.ConnectionsDelete(t.Context(),
				externalapi.ConnectionsDeleteParams{ConnectionID: entityIDString(fixtures.ConnectionChatlineUnusedID)})

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, connections.ReleaseAccountCallbackArgs{})
			left := env.Meta.AppCallback()
			assert.Equal(t, tc.left, left)
		})
	}
}
