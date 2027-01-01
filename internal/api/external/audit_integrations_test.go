package external_test

import (
	"encoding/json"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// tokenActor is the actor of the fixture Acme token `ExternalScoped` hands out for scopes.
func tokenActor(t *testing.T, env *testhelper.TestEnv, scopes ...apitokens.Scope) events.Actor {
	t.Helper()
	tok := env.ScopedToken(t, fixtures.AcmeID, scopes...)
	return events.Actor{
		Kind: events.ActorAPIToken, ID: testhelper.ID(tok.ID), Name: tok.Name,
		Credential: events.Credential{Kind: events.CredentialAPIToken, TokenID: testhelper.ID(tok.ID), TokenName: tok.Name},
	}
}

// assertTokenAudited checks the queued events of one target hold exactly the wanted actions, in
// order: every entry is attributed to the token, and no secret (nor any sealed value the row
// held) reaches an entry; every entry's diff names each sensitive field, and only as "changed". The entries of
// another target (the first sender an account is saved with) are checked by the caller.
func assertTokenAudited(t *testing.T, env *testhelper.TestEnv, scopes []apitokens.Scope, targetID externalapi.EntityID, targetName string, wantActions []auditaction.Action, sensitiveFields, secrets []string) {
	t.Helper()
	queued := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	got := lo.Filter(queued, func(e *events.AuditEntry, _ int) bool {
		return e.TargetID == string(targetID)
	})
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, wantActions, actions)
	actor := tokenActor(t, env, scopes...)
	for _, e := range got {
		assert.Equal(t, actor, e.Actor)
		assert.Equal(t, string(targetID), e.TargetID)
		assert.Equal(t, targetName, e.TargetName)
		raw, err := json.Marshal(e)
		require.NoError(t, err)
		for _, secret := range secrets {
			assert.NotContains(t, string(raw), secret)
		}
		for _, field := range sensitiveFields {
			assert.Equal(t, "changed", e.Diff[field], "a sensitive field is in the diff, redacted")
		}
	}
}

var integrationAuditScopes = []apitokens.Scope{apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite}

// Integration writes through /api are audited under the token, and the credentials never
// reach the entry.
func TestExternalIntegrationCreateIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, integrationAuditScopes...)
	form := &externalapi.CreateIntegrationInput{
		Name: externalapi.Name(gofakeit.New(1).Company()), Config: smtpInput(entityIDString(fixtures.ConnectionAcmeSmtpID)),
	}

	created, err := writer.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	require.NoError(t, err)
	row := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assertTokenAudited(t, env, integrationAuditScopes, created.Response.ID, string(form.Name),
		[]auditaction.Action{"integration.create"}, []string{"config_encrypted"}, []string{smtpSecret, row.ConfigEncrypted})
}

func TestExternalIntegrationUpdateIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, integrationAuditScopes...)
	id := entityIDString(fixtures.IntegrationAcmeSmtpLoginID)
	form := &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(externalapi.IntegrationConfigInput{
		OneOf: externalapi.NewGenericConfigInputIntegrationConfigInputSum(
			genericSender("smtp", entityIDString(fixtures.ConnectionAcmeSmtpID), gofakeit.New(1).Username()+"@codebasics.dev")),
	})}
	params := updateParams(t.Context(), t, env, id)
	before := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)

	_, err := writer.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	after := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmtpLoginID)
	require.NotEqual(t, before.ConfigEncrypted, after.ConfigEncrypted, "the update sealed a new config")
	assertTokenAudited(t, env, integrationAuditScopes, id, before.Name,
		[]auditaction.Action{"integration.update"}, []string{"config_encrypted"},
		[]string{smtpSecret, before.ConfigEncrypted, after.ConfigEncrypted})
}

func TestExternalIntegrationDeleteIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, integrationAuditScopes...)
	params := externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(fixtures.IntegrationAcmeSesID)}
	before := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSesID)

	err := writer.IntegrationsDelete(t.Context(), params)

	require.NoError(t, err)
	assertTokenAudited(t, env, integrationAuditScopes, params.IntegrationID, before.Name,
		[]auditaction.Action{"integration.discard"}, nil, []string{before.ConfigEncrypted})
}

var sendingDomainAuditScopes = []apitokens.Scope{apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite}

// Sending domain writes through /api are audited under the token, and the DKIM key never reaches
// the entry.
func TestExternalSendingDomainCreateIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, sendingDomainAuditScopes...)
	form := &externalapi.CreateSendingDomainInput{Domain: "audited.example.com"}

	created, err := writer.SendingDomainsCreate(t.Context(), form, externalapi.SendingDomainsCreateParams{})

	require.NoError(t, err)
	row := env.Unscoped.SendingDomain.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assertTokenAudited(t, env, sendingDomainAuditScopes, created.Response.ID, form.Domain,
		[]auditaction.Action{"sending_domain.create"}, []string{"dkim_private_key_encrypted"},
		[]string{"PRIVATE KEY", row.DkimPrivateKeyEncrypted})
}

func TestExternalSendingDomainUpdateIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, sendingDomainAuditScopes...)
	id := entityIDString(fixtures.SendingDomainUnverifiedID)
	form := &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("s2")}
	params := externalapi.SendingDomainsUpdateParams{SendingDomainID: id}

	_, err := writer.SendingDomainsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	row := env.Unscoped.SendingDomain.GetX(t.Context(), fixtures.SendingDomainUnverifiedID)
	assertTokenAudited(t, env, sendingDomainAuditScopes, id, row.Domain,
		[]auditaction.Action{"sending_domain.update"}, nil,
		[]string{"PRIVATE KEY", row.DkimPrivateKeyEncrypted})
}

func TestExternalSendingDomainDeleteIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, sendingDomainAuditScopes...)
	id := entityIDString(fixtures.SendingDomainLostID)
	before := env.Unscoped.SendingDomain.GetX(t.Context(), fixtures.SendingDomainLostID)

	err := writer.SendingDomainsDelete(t.Context(), externalapi.SendingDomainsDeleteParams{SendingDomainID: id})

	require.NoError(t, err)
	assertTokenAudited(t, env, sendingDomainAuditScopes, id, before.Domain,
		[]auditaction.Action{"sending_domain.discard"}, nil,
		[]string{"PRIVATE KEY", before.DkimPrivateKeyEncrypted})
}

// A verify only records a check result; it is not an audited edit.
func TestExternalSendingDomainVerifyIsNotAudited(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, sendingDomainAuditScopes...)
	params := externalapi.SendingDomainsVerifyParams{SendingDomainID: entityIDString(fixtures.SendingDomainUnverifiedID)}

	_, err := writer.SendingDomainsVerify(t.Context(), params)

	require.NoError(t, err)
	queued := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Empty(t, queued)
}
