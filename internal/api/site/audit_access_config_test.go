package site_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Sending domain, Integration, Webhook endpoint and API token are audited through the
// scoped client, and no secret (DKIM private key, Integration credentials, webhook
// signing secret, token hash or its one-time value) reaches any entry.
func TestAccessAndConfigEntitiesAreAuditedWithoutSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	_, err := c.SiteSendingDomainsCreate(ctx, &siteapi.CreateSendingDomainInput{Domain: "audited.example.com"},
		siteapi.SiteSendingDomainsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	_, err = c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName("Audited SMTP"),
		Config: smtpInputAt(t, c, workspaceID, "smtp", "smtp.example.com", "integration-pass-9"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	hook, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "https://user:pw-9@example.com/audited?token=url-secret-7#frag"},
		siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	hookResp := hook

	token, err := c.SiteTokensCreate(ctx, &siteapi.SiteCreateTokenInput{Name: "audited", Scopes: []siteapi.APITokenScope{siteapi.APITokenScopeContactsRead}},
		siteapi.SiteTokensCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	tokenResp := token

	actions := map[auditaction.Action]*events.AuditEntry{}
	var all strings.Builder
	for _, e := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		actions[e.Action] = e
		b, merr := json.Marshal(e)
		require.NoError(t, merr)
		all.Write(b)
	}
	for _, action := range []auditaction.Action{"sending_domain.create", "integration.create", "webhook_endpoint.create", "api_token.create"} {
		assert.Contains(t, actions, action)
	}
	assert.Equal(t, "changed", actions["sending_domain.create"].Diff["dkim_private_key_encrypted"])
	assert.Equal(t, "changed", actions["integration.create"].Diff["config_encrypted"])
	assert.Equal(t, "changed", actions["webhook_endpoint.create"].Diff["secret_encrypted"])
	assert.Equal(t, "changed", actions["api_token.create"].Diff["secret_hash"])
	assert.Equal(t, "changed", actions["webhook_endpoint.create"].Diff["url"], "the URL may carry a secret")
	assert.Equal(t, "https://example.com", actions["webhook_endpoint.create"].TargetName, "the origin alone: a path may carry a secret")
	assert.Equal(t, "audited.example.com", actions["sending_domain.create"].TargetName)
	assert.Equal(t, "Audited SMTP", actions["integration.create"].TargetName)

	log := all.String()
	assert.NotContains(t, log, "integration-pass-9")
	assert.NotContains(t, log, "BEGIN")
	assert.NotContains(t, log, "url-secret-7")
	assert.NotContains(t, log, "pw-9")
	assert.NotContains(t, log, tokenResp.Token)
	assert.NotContains(t, log, hookResp.Secret)
}

// Workspace settings changes are recorded with the changed fields, naming the User.
func TestWorkspaceSettingsChangeIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteWorkspacesUpdate(t.Context(),
		&siteapi.SiteUpdateWorkspaceInput{Name: "Acme Renamed", PostalAddress: siteapi.NewOptNilPostalAddressInput(siteapi.PostalAddressInput{Country: siteapi.NewOptString("IS"), Line1: siteapi.NewOptString("1 Main St")})},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	gotActions := auditActions(got)
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, gotActions)
	e := got[0]
	assert.Equal(t, events.ActorUser, e.Actor.Kind)
	assert.Equal(t, "Acme Renamed", e.TargetName)
	assert.Equal(t, map[string]any{"from": fixtures.AcmeName, "to": "Acme Renamed"}, e.Diff["name"])
	assert.Contains(t, e.Diff, "postal_line1")
}

// Revoking a token is a bulk update by predicate; it still records one entry per row,
// with the revocation time and no secret.
func TestApiTokenRevocationIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	err := c.SiteTokensDelete(ctx, siteapi.SiteTokensDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TokenID: testhelper.EID[siteapi.EntityID](fixtures.ProductionTokenID)})
	require.NoError(t, err)

	updates := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == "api_token.update"
	})
	require.NotEmpty(t, updates, "revocation emits api_token.update")
	revoke := updates[len(updates)-1]
	assert.Equal(t, fixtures.ProductionTokenName, revoke.TargetName)
	assert.Contains(t, revoke.Diff, "revoked_at")
	assert.NotContains(t, revoke.Diff, "secret_hash")
}
