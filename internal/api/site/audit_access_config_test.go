package site_test

import (
	"encoding/json"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Sending domain, Connection, Integration, Webhook endpoint and API token are audited through the
// scoped client, and no secret (DKIM private key, account credentials, webhook signing secret, token
// hash or its one-time value) reaches any entry.

// auditedText is every queued Audit entry as JSON text, to look for what must not be in it.
func auditedText(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	text, err := json.Marshal(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry))
	require.NoError(t, err)
	return string(text)
}

// onlyAuditEntry is the one entry of action in the Workspace.
func onlyAuditEntry(t *testing.T, env *testhelper.TestEnv, workspaceID int64, action auditaction.Action) *events.AuditEntry {
	t.Helper()
	entries := env.AuditEntries(t, workspaceID, action)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{action}, actions)
	return entries[0]
}

func TestSiteSendingDomainsCreateIsAuditedWithoutThePrivateKey(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeSendingDomainForm(gofakeit.New(1))
	form.Domain = "audited.example.com"

	_, err := john.SiteSendingDomainsCreate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.SendingDomainCreate)
	assert.Equal(t, "audited.example.com", entry.TargetName)
	assert.Equal(t, "changed", entry.Diff["dkim_private_key_encrypted"])
	log := auditedText(t, env)
	assert.NotContains(t, log, "BEGIN")
}

// The account and its first sender are made by one request, and neither entry shows the credentials.
func TestSiteConnectionsCreateIsAuditedWithoutTheCredentials(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewFixtureConnectionForm(gofakeit.New(1))
	form.Name = "Audited account"
	form.Authorization = testhelper.SiteAccess(nil, map[string]string{"apiKey": "integration-pass-9"})

	_, err := john.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	account := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.ConnectionCreate)
	assert.Equal(t, "Audited account", account.TargetName)
	assert.Equal(t, "changed", account.Diff["authorization_encrypted"])
	sender := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.IntegrationCreate)
	assert.Equal(t, "changed", sender.Diff["config_encrypted"])
	log := auditedText(t, env)
	assert.NotContains(t, log, "integration-pass-9")
}

// The URL may carry a secret, so its entry names the origin alone: a path may carry one too.
func TestSiteWebhooksCreateIsAuditedWithoutTheSecretOfItsURLOrItsSignature(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeWebhookEndpointForm(gofakeit.New(1))
	form.URL = "https://user:pw-9@example.com/audited?token=url-secret-7#frag"

	hook, err := john.SiteWebhooksCreate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.WebhookEndpointCreate)
	assert.Equal(t, "https://example.com", entry.TargetName)
	assert.Equal(t, "changed", entry.Diff["url"])
	assert.Equal(t, "changed", entry.Diff["secret_encrypted"])
	log := auditedText(t, env)
	assert.NotContains(t, log, "url-secret-7")
	assert.NotContains(t, log, "pw-9")
	assert.NotContains(t, log, hook.Secret)
}

func TestSiteTokensCreateIsAuditedWithoutTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeAPITokenForm(gofakeit.New(1))
	form.Name = "audited"

	token, err := john.SiteTokensCreate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.APITokenCreate)
	assert.Equal(t, "audited", entry.TargetName)
	assert.Equal(t, "changed", entry.Diff["secret_hash"])
	log := auditedText(t, env)
	assert.NotContains(t, log, token.Token)
}

// Workspace settings changes are recorded with the changed fields, naming the User.
func TestSiteWorkspacesUpdateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeWorkspaceUpdateForm(gofakeit.New(1))
	form.Name = "Acme Renamed"
	form.PostalAddress = siteapi.NewOptNilPostalAddressInput(siteapi.PostalAddressInput{Country: siteapi.NewOptString("IS"), Line1: siteapi.NewOptString("1 Main St")})

	_, err := john.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.WorkspaceUpdate)
	assert.Equal(t, events.ActorUser, entry.Actor.Kind)
	assert.Equal(t, testhelper.ID(fixtures.OwnerJohnID), entry.Actor.ID)
	assert.Equal(t, "Acme Renamed", entry.TargetName)
	assert.Equal(t, events.Change(fixtures.AcmeName, "Acme Renamed"), entry.Diff["name"])
	assert.Contains(t, entry.Diff, "postal_line1")
}

// Revoking a token is a bulk update by predicate; it still records one entry per row,
// with the revocation time and no secret.
func TestSiteTokensDeleteIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTokensDeleteParams{WorkspaceID: eid(fixtures.AcmeID), TokenID: eid(fixtures.ProductionTokenID)}

	err := john.SiteTokensDelete(t.Context(), params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.APITokenUpdate)
	assert.Equal(t, testhelper.ID(fixtures.ProductionTokenID), entry.TargetID)
	assert.Equal(t, fixtures.ProductionTokenName, entry.TargetName)
	assert.Contains(t, entry.Diff, "revoked_at")
	assert.NotContains(t, entry.Diff, "secret_hash")
}
