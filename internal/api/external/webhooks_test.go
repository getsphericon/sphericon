package external_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestExternalWebhooksCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	ctx := t.Context()

	hook, err := c.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)
	assert.Equal(t, "https://codebasics.dev/webhooks/sphericon", hook.Response.URL)
	assert.Equal(t, []string{systemevent.ContactCreated, systemevent.EmailOpened, systemevent.MessageClicked, orchestrationevents.NameAttentionResolved}, externalWebhookActions(hook.Response.EventTypes))

	_, err = c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "not-a-url"}, externalapi.WebhooksCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	created, err := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{
		URL: "https://example.com/hook", EventTypes: []externalapi.WebhookEventSelectionInput{testhelper.ExternalSystemWebhook(systemevent.ContactCreated)},
	}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)
	res := created
	assert.True(t, res.Response.Enabled)
	assert.Equal(t, []string{systemevent.ContactCreated}, externalWebhookActions(res.Response.EventTypes))

	// A signing secret was generated and stored encrypted, just not exposed.
	row, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.URL("https://example.com/hook")).Only(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, row.SecretEncrypted)

	updated, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(false), EventTypes: []externalapi.WebhookEventSelectionInput{}}, externalapi.WebhooksUpdateParams{WebhookID: res.Response.ID, IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, testhelper.Key(res.Response.ID)))})
	require.NoError(t, err)
	assert.False(t, updated.Response.Enabled)
	assert.Empty(t, updated.Response.EventTypes)
	after, err := env.Unscoped.WebhookEndpoint.Get(ctx, row.ID)
	require.NoError(t, err)
	assert.Equal(t, row.SecretEncrypted, after.SecretEncrypted, "update keeps the secret")

	_, err = c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{URL: externalapi.NewOptString("ftp://x")},
		externalapi.WebhooksUpdateParams{WebhookID: res.Response.ID, IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, testhelper.Key(res.Response.ID)))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	err = c.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{WebhookID: res.Response.ID})
	require.NoError(t, err)
	_, err = c.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: res.Response.ID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// The signing secret is never part of any /api response: not on list, get,
// create or update, neither in clear nor sealed.
func TestExternalWebhooksNeverReturnSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.ScopedBearer(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	doer := env.Transport(map[string]string{"Authorization": "Bearer " + token})

	// An update is a merge patch conditional on the ETag the Webhook was read with (ADR 0222).
	patchHeaders := map[string]string{
		"Content-Type": "application/merge-patch+json",
		"If-Match":     testhelper.ETag(env.WebhookRevision(t.Context(), t, fixtures.WebhookCodebasicsID)),
	}
	jsonHeaders := map[string]string{"Content-Type": "application/json"}
	cases := []struct {
		name, method, path, body string
		headers                  map[string]string
	}{
		{"list", http.MethodGet, "/api/webhooks", "", jsonHeaders},
		{"get", http.MethodGet, "/api/webhooks/" + testhelper.ID(fixtures.WebhookCodebasicsID), "", jsonHeaders},
		{"create", http.MethodPost, "/api/webhooks", `{"url":"https://example.com/h"}`, jsonHeaders},
		{"update", http.MethodPatch, "/api/webhooks/" + testhelper.ID(fixtures.WebhookCodebasicsID), `{"enabled":false}`, patchHeaders},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tc.method, "http://local"+tc.path, strings.NewReader(tc.body))
			require.NoError(t, err)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			resp, err := doer.Do(req)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()
			raw, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			require.Less(t, resp.StatusCode, 300, string(raw))
			assert.NotContains(t, strings.ToLower(string(raw)), "secret")
			assert.NotContains(t, string(raw), "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw")
		})
	}
}

func TestExternalWebhooksScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalAnonymous(t).WebhooksList(ctx, externalapi.WebhooksListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)

	// Template scopes do not grant webhooks.
	other := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	_, err = other.WebhooksList(ctx, externalapi.WebhooksListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	ro := env.ExternalScoped(t, apitokens.ScopeWebhooksRead)
	_, err = ro.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)

	_, err = ro.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://example.com/x"}, externalapi.WebhooksCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{}, externalapi.WebhooksUpdateParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID), IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, testhelper.Key(entityIDString(fixtures.WebhookCodebasicsID))))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	err = ro.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalWebhooksAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	id := entityIDString(fixtures.WebhookGlobexID)

	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	list, err := c.WebhooksList(ctx, externalapi.WebhooksListParams{})
	require.NoError(t, err)
	for _, it := range list.Items {
		assert.NotEqual(t, fixtures.WebhookGlobexURL, it.URL)
	}
	_, err = c.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(false)}, externalapi.WebhooksUpdateParams{WebhookID: id, IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	err = c.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{WebhookID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// audit.entry is selectable on a Webhook endpoint only with an Enterprise license,
// through /api as through /site (ADR 0022).
func TestExternalWebhookSelectsAuditEntryOnlyUnderLicense(t *testing.T) {
	ctx := t.Context()
	auditTypes := []externalapi.WebhookEventSelectionInput{testhelper.ExternalOperationalWebhook("audit.entry")}

	licensed := testhelper.Setup(t).ExternalScoped(t, apitokens.ScopeAuditRead, apitokens.ScopeWebhooksWrite)
	_, err := licensed.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: auditTypes}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)

	env := testhelper.Setup(t, testhelper.WithoutLicense())
	c := env.ExternalScoped(t, apitokens.ScopeAuditRead, apitokens.ScopeWebhooksWrite)
	_, err = c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: auditTypes}, externalapi.WebhooksCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{EventTypes: auditTypes},
		externalapi.WebhooksUpdateParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID), IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, testhelper.Key(entityIDString(fixtures.WebhookCodebasicsID))))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// audit.entry carries the Audit log, so a token selects it, at creation or in an update, only with
// audit:read.
func TestExternalWebhookSelectsAuditEntryOnlyWithAuditRead(t *testing.T) {
	ctx := t.Context()
	auditTypes := []externalapi.WebhookEventSelectionInput{testhelper.ExternalOperationalWebhook("audit.entry")}
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	id := entityIDString(fixtures.WebhookCodebasicsID)

	_, created := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: auditTypes}, externalapi.WebhooksCreateParams{})
	_, updated := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{EventTypes: auditTypes},
		externalapi.WebhooksUpdateParams{WebhookID: id, IfMatch: testhelper.ETag(env.WebhookRevision(ctx, t, testhelper.Key(id)))})

	testhelper.ExternalRefusal(t, created, http.StatusForbidden)
	testhelper.ExternalRefusal(t, updated, http.StatusForbidden)
}

func externalWebhookActions(selections []externalapi.WebhookEventSelection) []string {
	actions := make([]string, 0, len(selections))
	for i := range selections {
		selection := &selections[i]
		if system, ok := selection.OneOf.GetSystemEventSelection(); ok {
			actions = append(actions, string(system.Action))
		}
		if operational, ok := selection.OneOf.GetOperationalWebhookSelection(); ok {
			actions = append(actions, string(operational.Action))
		}
	}
	return actions
}
