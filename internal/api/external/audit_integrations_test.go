package external_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
// held) reaches an entry; a sensitive field appears in a diff only as "changed". The entries of
// another target (the first sender an account is saved with) are checked by the caller.
func assertTokenAudited(t *testing.T, env *testhelper.TestEnv, scopes []apitokens.Scope, targetID externalapi.EntityID, targetName string, wantActions, sensitiveFields, secrets []string) {
	t.Helper()
	queued := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	got := lo.Filter(queued, func(e *events.AuditEntry, _ int) bool {
		return e.TargetID == string(targetID)
	})
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) string { return e.Action })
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
			if v, ok := e.Diff[field]; ok {
				assert.Equal(t, "changed", v, "a sensitive field is redacted")
			}
		}
	}
}

// Integration writes through /api are audited under the token, and the credentials never
// reach the entry.
func TestExternalIntegrationWritesAreAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	scoped := env.DB.Scoped(fixtures.AcmeID)

	created := createSMTP(t, c, "Audited mailer", false)
	row, err := scoped.Integration().Get(ctx, testhelper.Key(created.ID))
	require.NoError(t, err)

	cfg, connected := created.Config.OneOf.GetGenericConfig()
	require.True(t, connected)
	_, err = c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{
		Config: externalapi.NewOptIntegrationConfigInput(externalapi.IntegrationConfigInput{
			OneOf: externalapi.NewGenericConfigInputIntegrationConfigInputSum(genericSender("smtp", cfg.ConnectionID.Value, "another@example.com")),
		}),
	},
		externalapi.IntegrationsUpdateParams{IntegrationID: created.ID, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(created.ID)))})
	require.NoError(t, err)
	updated, err := scoped.Integration().Get(ctx, row.ID)
	require.NoError(t, err)
	require.NotEqual(t, row.ConfigEncrypted, updated.ConfigEncrypted, "the update sealed a new config")
	err = c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationID: created.ID})
	require.NoError(t, err)

	// The account the Integration sends through is saved with its first sender (#3410): a Connection
	// and one more Integration, created by the token, that the entries below are not about.
	queued := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	others := lo.FilterMap(queued, func(e *events.AuditEntry, _ int) (string, bool) {
		return e.Action, e.TargetID != string(created.ID)
	})
	require.Equal(t, []string{"connection.create", "integration.create"}, others)
	assertTokenAudited(t, env, []apitokens.Scope{apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite}, created.ID, "Audited mailer",
		[]string{"integration.create", "integration.update", "integration.discard"},
		[]string{"config_encrypted"},
		[]string{smtpSecret, row.ConfigEncrypted, updated.ConfigEncrypted})
}

// Sending domain writes through /api, are audited under the
// token, the DKIM key never reaches the entry, and the owner reads the entries on /site.
func TestExternalSendingDomainWritesAreAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite)
	scoped := env.DB.Scoped(fixtures.AcmeID)

	created := createDomain(t, c, externalapi.CreateSendingDomainInput{Domain: "audited.example.com"})
	row, err := scoped.SendingDomain().Get(ctx, testhelper.Key(created.ID))
	require.NoError(t, err)

	_, err = c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("s2")},
		externalapi.SendingDomainsUpdateParams{SendingDomainID: created.ID})
	require.NoError(t, err)
	updated, err := scoped.SendingDomain().Get(ctx, row.ID)
	require.NoError(t, err)
	// A verify only records a check result; it is not an audited edit.
	_, err = c.SendingDomainsVerify(ctx, externalapi.SendingDomainsVerifyParams{SendingDomainID: created.ID})
	require.NoError(t, err)
	err = c.SendingDomainsDelete(ctx, externalapi.SendingDomainsDeleteParams{SendingDomainID: created.ID})
	require.NoError(t, err)

	assertTokenAudited(t, env, []apitokens.Scope{apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite}, created.ID, "audited.example.com",
		[]string{"sending_domain.create", "sending_domain.update", "sending_domain.discard"},
		[]string{"dkim_private_key_encrypted"},
		[]string{"PRIVATE KEY", row.DkimPrivateKeyEncrypted, updated.DkimPrivateKeyEncrypted})

	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	page, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAuditList(ctx, siteapi.SiteAuditListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	domainEntries := lo.Filter(page.Items, func(item siteapi.AuditEntryResource, _ int) bool {
		return strings.HasPrefix(string(item.Action), "sending_domain.")
	})
	domainActions := lo.Map(domainEntries, func(item siteapi.AuditEntryResource, _ int) string { return string(item.Action) })
	assert.Equal(t, []string{"sending_domain.discard", "sending_domain.update", "sending_domain.create"}, domainActions, "newest first")
	for _, item := range domainEntries {
		assert.Equal(t, siteapi.AuditActorKindAPIToken, item.Actor.Kind)
	}
}
