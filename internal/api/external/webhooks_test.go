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
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalWebhooksCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	ctx := t.Context()

	hook, err := c.WebhooksGet(ctx, externalapi.WebhooksGetParams{ID: entityIDString(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)
	assert.Equal(t, "https://codebasics.dev/webhooks/sphericon", hook.URL)
	assert.Equal(t, []string{systemevent.ContactCreated, systemevent.EmailOpened, systemevent.EmailClicked, events.NameAttentionResolved}, hook.EventTypes)

	_, err = c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "not-a-url"})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)

	created, err := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{
		URL: "https://example.com/hook", EventTypes: []string{systemevent.ContactCreated},
	})
	require.NoError(t, err)
	res := created
	assert.True(t, res.Enabled)
	assert.Equal(t, []string{systemevent.ContactCreated}, res.EventTypes)

	// A signing secret was generated and stored encrypted, just not exposed.
	row, err := env.DB.WebhookEndpoint.Query().Where(webhookendpoint.URL("https://example.com/hook")).Only(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, row.SecretEncrypted)

	updated, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Revision: externalapi.Revision(env.WebhookRevision(ctx, t, int64(res.ID))),
		Enabled: externalapi.NewOptBool(false), EventTypes: []string{},
	}, externalapi.WebhooksUpdateParams{ID: res.ID})
	require.NoError(t, err)
	assert.False(t, updated.Enabled)
	assert.Empty(t, updated.EventTypes)
	after, err := env.DB.WebhookEndpoint.Get(ctx, row.ID)
	require.NoError(t, err)
	assert.Equal(t, row.SecretEncrypted, after.SecretEncrypted, "update keeps the secret")

	_, err = c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Revision: externalapi.Revision(env.WebhookRevision(ctx, t, int64(res.ID))), URL: externalapi.NewOptString("ftp://x")},
		externalapi.WebhooksUpdateParams{ID: res.ID})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)

	err = c.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{ID: res.ID})
	require.NoError(t, err)
	_, err = c.WebhooksGet(ctx, externalapi.WebhooksGetParams{ID: res.ID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// The signing secret is never part of any /api response: not on list, get,
// create or update, neither in clear nor sealed.
func TestExternalWebhooksNeverReturnSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.ScopedBearer(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	doer := env.Transport(map[string]string{"Authorization": "Bearer " + token})

	cases := []struct{ name, method, path, body string }{
		{"list", http.MethodGet, "/api/webhooks", ""},
		{"get", http.MethodGet, "/api/webhooks/" + testhelper.ID(fixtures.WebhookCodebasicsID), ""},
		{"create", http.MethodPost, "/api/webhooks", `{"url":"https://example.com/h"}`},
		{"update", http.MethodPut, "/api/webhooks/" + testhelper.ID(fixtures.WebhookCodebasicsID), `{"revision":1,"enabled":false}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tc.method, "http://local"+tc.path, strings.NewReader(tc.body))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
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
	_, err = ro.WebhooksGet(ctx, externalapi.WebhooksGetParams{ID: entityIDString(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)

	_, err = ro.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://example.com/x"})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Revision: externalapi.Revision(env.WebhookRevision(ctx, t, int64(entityIDString(fixtures.WebhookCodebasicsID))))}, externalapi.WebhooksUpdateParams{ID: entityIDString(fixtures.WebhookCodebasicsID)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	err = ro.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{ID: entityIDString(fixtures.WebhookCodebasicsID)})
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
	_, err = c.WebhooksGet(ctx, externalapi.WebhooksGetParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Revision: externalapi.Revision(env.WebhookRevision(ctx, t, int64(id))), Enabled: externalapi.NewOptBool(false)}, externalapi.WebhooksUpdateParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	err = c.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// audit.entry is selectable on a Webhook endpoint only with an Enterprise license,
// through /api as through /site (ADR 0022).
func TestExternalWebhookSelectsAuditEntryOnlyUnderLicense(t *testing.T) {
	ctx := t.Context()
	auditTypes := []string{"audit.entry"}

	licensed := testhelper.Setup(t).ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	_, err := licensed.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: auditTypes})
	require.NoError(t, err)

	env := testhelper.Setup(t, testhelper.WithoutLicense())
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	_, err = c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://x.test/audit", EventTypes: auditTypes})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)

	_, err = c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Revision: externalapi.Revision(env.WebhookRevision(ctx, t, int64(entityIDString(fixtures.WebhookCodebasicsID)))), EventTypes: auditTypes},
		externalapi.WebhooksUpdateParams{ID: entityIDString(fixtures.WebhookCodebasicsID)})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
}
