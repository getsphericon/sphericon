package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const foreignCallback = "https://other.example.com/whatsapp"

func (e whatsAppEnv) hook(t *testing.T, id string) siteapi.HookOwnership {
	t.Helper()
	got, err := e.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsInspectHook(t.Context(), siteapi.SiteIntegrationsInspectHookParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: siteapi.EntityID(id),
	})
	require.NoError(t, err)
	return got.Ownership
}

func (e whatsAppEnv) register(t *testing.T, id string) siteapi.HookOwnership {
	t.Helper()
	// test writes: the repair of the Integration page is the operation under test.
	got, err := e.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsConfigureHook(t.Context(),
		&siteapi.HookActionInput{Action: siteapi.HookActionInputActionRegister},
		siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: siteapi.EntityID(id)})
	require.NoError(t, err)
	return got.Ownership
}

// writes are the writes of the number's callback address Meta received.
func (e whatsAppEnv) writes() []testhelper.MetaRequest {
	var out []testhelper.MetaRequest
	for _, r := range e.Meta.Requests() {
		if r.Method == http.MethodPost {
			out = append(out, r)
		}
	}
	return out
}

func TestExternalWhatsAppRegistersTheNumbersCallback(t *testing.T) {
	env := connectWhatsApp(t)

	first, second := env.integration(t, env.first), env.integration(t, env.second)
	firstAddress, secondAddress := env.Meta.NumberCallback(firstWhatsAppNumber), env.Meta.NumberCallback(secondWhatsAppNumber)
	ownership := env.hook(t, string(env.first))

	assert.Equal(t, first.HookURL, firstAddress)
	assert.Equal(t, second.HookURL, secondAddress)
	assert.Equal(t, siteapi.HookOwnershipOwned, ownership)
}

func TestExternalWhatsAppLeavesAForeignCallbackAloneAndRepairsAFreeOne(t *testing.T) {
	for name, hold := range map[string]func(env whatsAppEnv, address string){
		"on the number": func(env whatsAppEnv, address string) { env.Meta.SetNumberCallback(firstWhatsAppNumber, address) },
		"on the app":    func(env whatsAppEnv, address string) { env.Meta.SetAppCallback(address) },
	} {
		t.Run(name, func(t *testing.T) {
			env := connectWhatsApp(t)
			env.Meta.SetNumberCallback(firstWhatsAppNumber, "")
			hold(env, foreignCallback)
			before := env.writes()

			held, refused := env.hook(t, string(env.first)), env.register(t, string(env.first))
			after := env.writes()
			assert.Equal(t, siteapi.HookOwnershipHeld, held)
			assert.Equal(t, siteapi.HookOwnershipHeld, refused)
			assert.Equal(t, before, after)

			hold(env, "")
			free, repaired := env.hook(t, string(env.first)), env.register(t, string(env.first))
			row, address := env.integration(t, env.first), env.Meta.NumberCallback(firstWhatsAppNumber)
			assert.Equal(t, siteapi.HookOwnershipFree, free)
			assert.Equal(t, siteapi.HookOwnershipOwned, repaired)
			assert.Equal(t, row.HookURL, address)
		})
	}
}

// A number added while another system holds the app's address is saved, with nothing written.
func TestExternalWhatsAppAddsANumberBehindAForeignAppCallbackAsManual(t *testing.T) {
	env := connectWhatsApp(t)
	env.Meta.SetAppCallback(foreignCallback)
	env.Meta.SetNumber("3333333333", testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_10K"})
	before := env.writes()

	third, err := env.addNumber(t.Context(), "Third number", "3333333333")
	require.NoError(t, err)

	after, row := env.writes(), env.integration(t, third)
	assert.Equal(t, before, after)
	assertManualCallback(t, &row)
}

func TestExternalWhatsAppRefusedRegistrationIsManual(t *testing.T) {
	env := connectWhatsApp(t)
	env.Meta.SetNumber("3333333333", testhelper.MetaNumber{Status: "CONNECTED", Throughput: "HIGH", MessagingLimit: "TIER_10K"})
	env.Meta.RefuseRegistration("3333333333", 200)

	third, err := env.addNumber(t.Context(), "Third number", "3333333333")
	require.NoError(t, err)

	row := env.integration(t, third)
	assertManualCallback(t, &row)
}

// assertManualCallback checks that the page has what to paste into Meta: the address and the token.
func assertManualCallback(t *testing.T, row *externalapi.IntegrationResource) {
	t.Helper()
	cfg, ok := row.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.Equal(t, externalapi.CallbackSetupManual, cfg.CallbackSetup.Value)
	assert.NotEmpty(t, cfg.VerifyToken.Value)
	assert.NotEmpty(t, row.HookURL)
}

// Meta checks an address before it takes it, so the number moves once the new key is saved; a
// refusal keeps the old one.
func TestExternalWhatsAppKeyRotationMovesTheNumbersCallback(t *testing.T) {
	env := connectWhatsApp(t)
	before := env.integration(t, env.first).HookURL
	env.Meta.RefuseRegistration(firstWhatsAppNumber, 200)

	_, refused := env.c.IntegrationKeyRotationsCreate(t.Context(), externalapi.IntegrationKeyRotationsCreateParams{IntegrationID: env.first})
	kept := env.integration(t, env.first).HookURL
	env.Meta.Accept(firstWhatsAppNumber)
	_, err := env.c.IntegrationKeyRotationsCreate(t.Context(), externalapi.IntegrationKeyRotationsCreateParams{IntegrationID: env.first})
	require.NoError(t, err)
	moved, address := env.integration(t, env.first).HookURL, env.Meta.NumberCallback(firstWhatsAppNumber)

	problem := testhelper.ExternalRefusal(t, refused, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/config")
	assert.Equal(t, before, kept)
	assert.NotEqual(t, before, moved)
	assert.Equal(t, moved, address)
}

// deleteMetaApp deletes both numbers and then the Connection, and performs the release it queues.
func (e whatsAppEnv) deleteMetaApp(t *testing.T) {
	t.Helper()
	for _, id := range []externalapi.EntityID{e.first, e.second} {
		// test writes: a Connection is deleted only once no Integration sends through it.
		err := e.c.IntegrationsDelete(t.Context(), externalapi.IntegrationsDeleteParams{IntegrationID: id})
		require.NoError(t, err)
	}
	e.PerformEnqueuedJobs(t, integrations.ReleaseWebhookArgs{})
	// test writes: the deletion of the Connection is the operation under test.
	err := e.c.ConnectionsDelete(t.Context(), externalapi.ConnectionsDeleteParams{ConnectionID: e.connection})
	require.NoError(t, err)
	e.PerformEnqueuedJobs(t, connections.ReleaseAccountCallbackArgs{})
}

func TestExternalWhatsAppADeletedConnectionLeavesNoAppCallback(t *testing.T) {
	env := connectWhatsApp(t)
	before := env.Meta.AppCallback()

	env.deleteMetaApp(t)

	assert.NotEmpty(t, before)
	assert.Empty(t, env.Meta.AppCallback())
}

func TestExternalWhatsAppADeletedConnectionLeavesAForeignAppCallbackAlone(t *testing.T) {
	env := connectWhatsApp(t)
	env.Meta.SetAppCallback(foreignCallback)

	env.deleteMetaApp(t)

	assert.Equal(t, foreignCallback, env.Meta.AppCallback())
}
