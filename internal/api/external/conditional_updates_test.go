package external_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// conditionalResource is a resource of the external API whose update is a merge PATCH conditional on
// If-Match (ADR 0222): where it is read, a patch that changes it, and a field the patch may clear.
type conditionalResource struct {
	name   string
	path   string // the resource's path, /api/v1/<path>/{id}
	id     int64
	scopes []apitokens.Scope
	patch  string // a valid merge patch that changes something
	kept   string // a field the patch leaves out and the answer keeps
	// readAt is where the ETag is read: the resource itself, or its list when it has no read.
	list bool
}

func conditionalResources() []conditionalResource {
	return []conditionalResource{
		{"template", "templates", fixtures.TemplateWelcomeID, []apitokens.Scope{apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite}, `{"subject":"Patched"}`, "name", false},
		{"segment", "segments", fixtures.SegmentActiveID, []apitokens.Scope{apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite}, `{"name":"Patched"}`, "condition", false},
		{"rule", "rules", fixtures.RuleTagClickedID, []apitokens.Scope{apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite}, `{"name":"Patched"}`, "status", false},
		{"automation", "automations", fixtures.AutomationWelcomeSeriesID, []apitokens.Scope{apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite}, `{"name":"Patched"}`, "status", false},
		{"integration", "integrations", fixtures.IntegrationAcmeGenericAID, []apitokens.Scope{apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite}, `{"name":"Patched"}`, "enabled", false},
		{"webhook", "webhooks", fixtures.WebhookCodebasicsID, []apitokens.Scope{apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite}, `{"enabled":false}`, "url", false},
		{"custom field", "custom-fields", fixtures.CustomFieldAcmePlanID, []apitokens.Scope{apitokens.ScopeCustomFieldsRead, apitokens.ScopeCustomFieldsWrite}, `{"name":"Patched"}`, "key", true},
	}
}

// send is a request of the external API with the bearer, the body and the headers given.
func send(t *testing.T, env *testhelper.TestEnv, bearer, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+bearer)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return env.Serve(req)
}

func bodyOf(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return body
}

// readETag is the ETag the resource is read with. A resource with no read of its own is read in its
// list, whose items carry the revision.
func (r conditionalResource) readETag(t *testing.T, env *testhelper.TestEnv, bearer string) (etag string, body map[string]any) {
	t.Helper()
	id := strconv.FormatInt(r.id, 10)
	if !r.list {
		rec := send(t, env, bearer, http.MethodGet, "/api/v1/"+r.path+"/"+id, "", nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		etag = rec.Header().Get("ETag")
		require.NotEmpty(t, etag, "a read answers the resource's ETag")
		return etag, bodyOf(t, rec)
	}
	rec := send(t, env, bearer, http.MethodGet, "/api/v1/"+r.path, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	for _, item := range bodyOf(t, rec)["items"].([]any) {
		item := item.(map[string]any)
		if item["id"] == id {
			return testhelper.ETag(int64(item["revision"].(float64))), item
		}
	}
	require.Failf(t, "not listed", "%s %s", r.name, id)
	return "", nil
}

func (r conditionalResource) patchHeaders(etag string) map[string]string {
	headers := map[string]string{"Content-Type": mergePatch}
	if etag != "" {
		headers["If-Match"] = etag
	}
	return headers
}

// Every update of the external API is a merge PATCH conditional on If-Match (ADR 0222): without the
// header a 428, with a stale one a 412, neither writing anything; with the current one a 200 whose
// ETag is the new Revision and whose fields the patch left out are kept. There is no PUT.
func TestExternalUpdatesAreConditionalMergePatches(t *testing.T) {
	for _, r := range conditionalResources() {
		t.Run(r.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, r.scopes...)
			path := "/api/v1/" + r.path + "/" + strconv.FormatInt(r.id, 10)
			stale, before := r.readETag(t, env, bearer)

			missing := send(t, env, bearer, http.MethodPatch, path, r.patch, r.patchHeaders(""))
			assert.Equal(t, http.StatusPreconditionRequired, missing.Code, missing.Body.String())
			missingCode := bodyOf(t, missing)["code"]
			assert.Equal(t, "precondition_required", missingCode)

			put := send(t, env, bearer, http.MethodPut, path, r.patch, map[string]string{"Content-Type": "application/json", "If-Match": stale})
			assert.Equal(t, http.StatusMethodNotAllowed, put.Code, "an update is no PUT: %s", put.Body.String())

			patched := send(t, env, bearer, http.MethodPatch, path, r.patch, r.patchHeaders(stale))
			require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
			next := patched.Header().Get("ETag")
			assert.NotEmpty(t, next)
			assert.NotEqual(t, stale, next, "an update moves the Revision")
			keptAfter := bodyOf(t, patched)[r.kept]
			assert.Equal(t, before[r.kept], keptAfter, "a field the patch leaves out is kept")

			old := send(t, env, bearer, http.MethodPatch, path, r.patch, r.patchHeaders(stale))
			assert.Equal(t, http.StatusPreconditionFailed, old.Code, old.Body.String())
			oldCode := bodyOf(t, old)["code"]
			assert.Equal(t, "revision_changed", oldCode)

			current, _ := r.readETag(t, env, bearer)
			assert.Equal(t, next, current, "a refused update changes nothing")
		})
	}
}

// An update input carries no revision: the contract does not declare it, so a body that names one is
// refused as any unknown property, and the If-Match is the only place a Revision is named.
func TestExternalUpdatesTakeNoRevisionInTheBody(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	path := "/api/v1/templates/" + strconv.FormatInt(fixtures.TemplateWelcomeID, 10)
	read := send(t, env, bearer, http.MethodGet, path, "", nil)

	rec := send(t, env, bearer, http.MethodPatch, path, `{"subject":"Patched","revision":999}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})

	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), "/revision")
}

// A null clears a field of an update and an absent one keeps it (RFC 7396): an Integration's provider
// limit is cleared by null and kept when the patch names another field.
func TestExternalIntegrationMergePatchClearsNullAndKeepsAbsent(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	path := "/api/v1/integrations/" + strconv.FormatInt(fixtures.IntegrationAcmeGenericAID, 10)
	read := send(t, env, bearer, http.MethodGet, path, "", nil)
	limited := send(t, env, bearer, http.MethodPatch, path, `{"maxPerSecond":5}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, limited.Code, limited.Body.String())

	renamed := send(t, env, bearer, http.MethodPatch, path, `{"name":"Renamed"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": limited.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, renamed.Code, renamed.Body.String())
	limitBefore := bodyOf(t, limited)["providerLimit"]
	limitKept := bodyOf(t, renamed)["providerLimit"]
	assert.Equal(t, limitBefore, limitKept, "an absent field is kept")

	cleared := send(t, env, bearer, http.MethodPatch, path, `{"maxPerSecond":null}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": renamed.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, cleared.Code, cleared.Body.String())
	limitCleared := bodyOf(t, cleared)["providerLimit"]
	assert.NotEqual(t, limitKept, limitCleared, "null clears the limit")
}

// Publish and Revert of a Rule and of an Automation are conditional on If-Match too (ADR 0222): a 428
// without it and a 412 with a stale one, and they take no body.
func TestExternalPublishAndRevertAreConditionalOnIfMatch(t *testing.T) {
	cases := []struct {
		name, path string
		id         int64
	}{
		{"rule", "rules", fixtures.RuleTagClickedID},
		{"automation", "automations", fixtures.AutomationWelcomeSeriesID},
	}
	for _, c := range cases {
		for _, action := range []string{"publish", "revert"} {
			t.Run(c.name+" "+action, func(t *testing.T) {
				env := testhelper.Setup(t)
				bearer := env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
				base := "/api/v1/" + c.path + "/" + strconv.FormatInt(c.id, 10)
				read := send(t, env, bearer, http.MethodGet, base, "", nil)
				stale := read.Header().Get("ETag")
				require.NotEmpty(t, stale)
				moved := send(t, env, bearer, http.MethodPatch, base, `{"name":"Moved"}`,
					map[string]string{"Content-Type": mergePatch, "If-Match": stale})
				require.Equal(t, http.StatusOK, moved.Code, moved.Body.String())

				missing := send(t, env, bearer, http.MethodPost, base+"/"+action, "", nil)
				assert.Equal(t, http.StatusPreconditionRequired, missing.Code, missing.Body.String())
				missingCode := bodyOf(t, missing)["code"]
				assert.Equal(t, "precondition_required", missingCode)

				old := send(t, env, bearer, http.MethodPost, base+"/"+action, "", map[string]string{"If-Match": stale})
				assert.Equal(t, http.StatusPreconditionFailed, old.Code, old.Body.String())
				oldCode := bodyOf(t, old)["code"]
				assert.Equal(t, "revision_changed", oldCode)
			})
		}
	}
}
