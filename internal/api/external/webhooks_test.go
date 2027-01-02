package external_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestExternalWebhookReadsItsURLAndEvents(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead)

	hook, err := c.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID)})

	require.NoError(t, err)
	assert.Equal(t, "https://codebasics.dev/webhooks/sphericon", hook.Response.URL)
	actions := externalWebhookActions(hook.Response.EventTypes)
	assert.Equal(t, []string{systemevent.ContactCreated, systemevent.EmailOpened, systemevent.MessageClicked, orchestrationevents.NameAttentionResolved}, actions)
}

// A created endpoint is enabled and has a signing secret, stored sealed.
func TestExternalWebhookCreate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	form := &externalapi.CreateWebhookInput{
		URL: "https://example.com/hook", EventTypes: []externalapi.WebhookEventSelectionInput{testhelper.ExternalSystemWebhook(systemevent.ContactCreated)},
	}

	created, err := c.WebhooksCreate(t.Context(), form, externalapi.WebhooksCreateParams{})

	require.NoError(t, err)
	assert.True(t, created.Response.Enabled)
	assert.Equal(t, []string{systemevent.ContactCreated}, externalWebhookActions(created.Response.EventTypes))
	row := env.Unscoped.WebhookEndpoint.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.Equal(t, form.URL, row.URL)
	assert.Equal(t, []string{systemevent.ContactCreated}, row.EventTypes)
	assert.NotEmpty(t, row.SecretEncrypted)
}

func TestExternalWebhookCreateRefusesAnInvalidURL(t *testing.T) {
	for name, url := range map[string]string{
		"no URL at all":    "not-a-url",
		"another scheme":   "ftp://example.com/hook",
		"no scheme":        "example.com/hook",
		"no host":          "https://",
		"a relative one":   "/relative",
		"an empty one":     "",
		"a malformed host": "http://%zz",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)

			_, err := c.WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{URL: url}, externalapi.WebhooksCreateParams{})

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{"/url"}, lo.Keys(testhelper.FieldDetails(problem.Errors)))
			stored := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.URL(url)).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

func TestExternalWebhookUpdateKeepsTheSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookCodebasicsID)
	params := externalapi.WebhooksUpdateParams{WebhookID: entityIDString(before.ID), IfMatch: testhelper.ETag(before.Revision)}
	form := &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(false), EventTypes: []externalapi.WebhookEventSelectionInput{}}

	updated, err := c.WebhooksUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, updated.Response.Enabled)
	assert.Empty(t, updated.Response.EventTypes)
	after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), before.ID)
	assert.NotNil(t, after.DisabledAt)
	assert.Empty(t, after.EventTypes)
	assert.Equal(t, before.SecretEncrypted, after.SecretEncrypted)
}

func TestExternalWebhookUpdateRefusesAnInvalidURL(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)
	before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookCodebasicsID)
	params := externalapi.WebhooksUpdateParams{WebhookID: entityIDString(before.ID), IfMatch: testhelper.ETag(before.Revision)}

	_, err := c.WebhooksUpdate(t.Context(), &externalapi.UpdateWebhookInput{URL: externalapi.NewOptString("ftp://x")}, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), before.ID)
	assert.Equal(t, before.URL, after.URL)
	assert.Equal(t, before.Revision, after.Revision)
}

func TestExternalWebhookDelete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite)

	err := c.WebhooksDelete(t.Context(), externalapi.WebhooksDeleteParams{WebhookID: entityIDString(fixtures.WebhookCodebasicsID)})

	require.NoError(t, err)
	left := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).IDsX(t.Context())
	assert.Empty(t, left)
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
		{"get", http.MethodGet, apilinks.WebhooksGet(testhelper.ID(fixtures.WebhookCodebasicsID)).String(), "", jsonHeaders},
		{"create", http.MethodPost, "/api/webhooks", `{"url":"https://example.com/h"}`, jsonHeaders},
		{"update", http.MethodPatch, apilinks.WebhooksGet(testhelper.ID(fixtures.WebhookCodebasicsID)).String(), `{"enabled":false}`, patchHeaders},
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

func TestExternalWebhooksRefuseAnAnonymousCaller(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalAnonymous(t).WebhooksList(t.Context(), externalapi.WebhooksListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

// Template scopes do not grant webhooks, and the read scope writes none.
func TestExternalWebhooksScopes(t *testing.T) {
	id := entityIDString(fixtures.WebhookCodebasicsID)
	templates := []apitokens.Scope{apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite}
	reading := []apitokens.Scope{apitokens.ScopeWebhooksRead}
	for name, tc := range map[string]struct {
		scopes []apitokens.Scope
		call   func(context.Context, *externalapi.Client, string) error
	}{
		"list with template scopes": {templates, func(ctx context.Context, c *externalapi.Client, _ string) error {
			_, err := c.WebhooksList(ctx, externalapi.WebhooksListParams{})
			return err
		}},
		"create with the read scope": {reading, func(ctx context.Context, c *externalapi.Client, _ string) error {
			_, err := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://example.com/x"}, externalapi.WebhooksCreateParams{})
			return err
		}},
		"update with the read scope": {reading, func(ctx context.Context, c *externalapi.Client, etag string) error {
			_, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(false)}, externalapi.WebhooksUpdateParams{WebhookID: id, IfMatch: etag})
			return err
		}},
		"delete with the read scope": {reading, func(ctx context.Context, c *externalapi.Client, _ string) error {
			return c.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{WebhookID: id})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, tc.scopes...)
			before := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.WorkspaceID(fixtures.AcmeID)).Order(ent.Asc(webhookendpoint.FieldID)).AllX(t.Context())

			err := tc.call(t.Context(), c, testhelper.ETag(env.WebhookRevision(t.Context(), t, fixtures.WebhookCodebasicsID)))

			testhelper.ExternalRefusal(t, err, http.StatusForbidden)
			after := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.WorkspaceID(fixtures.AcmeID)).Order(ent.Asc(webhookendpoint.FieldID)).AllX(t.Context())
			kept := func(e *ent.WebhookEndpoint, _ int) [2]int64 { return [2]int64{e.ID, e.Revision} }
			assert.Equal(t, lo.Map(before, kept), lo.Map(after, kept))
		})
	}
}

func TestExternalWebhooksListIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead)

	list, err := c.WebhooksList(t.Context(), externalapi.WebhooksListParams{PageSize: externalapi.NewOptInt32(100)})

	require.NoError(t, err)
	want := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())
	require.NotEmpty(t, want)
	ids := lo.Map(list.Items, func(e externalapi.WebhookResource, _ int) int64 { return testhelper.Key(e.ID) })
	assert.ElementsMatch(t, want, ids)
}

func TestExternalWebhooksOfAnotherWorkspaceAreNotFound(t *testing.T) {
	id := entityIDString(fixtures.WebhookGlobexID)
	for name, call := range map[string]func(context.Context, *externalapi.Client, string) error{
		"get": func(ctx context.Context, c *externalapi.Client, _ string) error {
			_, err := c.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: id})
			return err
		},
		"update": func(ctx context.Context, c *externalapi.Client, etag string) error {
			_, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{Enabled: externalapi.NewOptBool(false)}, externalapi.WebhooksUpdateParams{WebhookID: id, IfMatch: etag})
			return err
		},
		"delete": func(ctx context.Context, c *externalapi.Client, _ string) error {
			return c.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{WebhookID: id})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
			before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookGlobexID)

			err := call(t.Context(), c, testhelper.ETag(before.Revision))

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookGlobexID)
			assert.Equal(t, before.Revision, after.Revision)
			assert.Equal(t, before.DisabledAt, after.DisabledAt)
		})
	}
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
