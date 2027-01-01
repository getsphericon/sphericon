package external_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// conditionalResource is a resource of the external API whose update is a merge PATCH conditional on
// If-Match (ADR 0222): where it is read, a patch that changes it, and a field the patch may clear.
type conditionalResource struct {
	name   string
	path   string // the resource's path, /api/<path>/{id}
	id     int64
	scopes []apitokens.Scope
	patch  string // a valid merge patch that changes something
	kept   string // a field the patch leaves out and the answer keeps
	value  string // the kept field of the fixture, as JSON
	// revisedIn and revised are a Workspace and a resource of it at its second revision.
	revisedIn, revised int64
	// revision is the stored Revision of the resource.
	revision func(context.Context, *testhelper.TestEnv, int64) int64
}

func conditionalResources() []conditionalResource {
	return []conditionalResource{
		{"template", "templates", fixtures.TemplateWelcomeID, []apitokens.Scope{apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite}, `{"subject":"Patched"}`, "name", `"Welcome"`, fixtures.PeopleDeskID, fixtures.TemplatePeopleDeskRevisedID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.EmailTemplate.GetX(ctx, id).Revision
			}},
		{"segment", "segments", fixtures.SegmentActiveID, []apitokens.Scope{apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite}, `{"name":"Patched"}`, "condition", `{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"presence","operator":"set"}}]}`, fixtures.PeopleDeskID, fixtures.SegmentPeopleDeskRevisedID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.Segment.GetX(ctx, id).Revision
			}},
		{"topic", "topics", fixtures.TopicPromotionsID, []apitokens.Scope{apitokens.ScopeTopicsRead, apitokens.ScopeTopicsWrite}, `{"name":"Patched"}`, "archivedAt", `null`, fixtures.PeopleDeskID, fixtures.TopicPeopleDeskRevisedID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.Topic.GetX(ctx, id).Revision
			}},
		{"workspace result", "workspace-results", fixtures.WorkspaceResultAcmeID, []apitokens.Scope{apitokens.ScopeResultsRead, apitokens.ScopeResultsWrite}, `{"name":"Patched"}`, "matcher", `{"selection":{"kind":"customer","action":"Demo Booked"}}`, fixtures.PeopleDeskID, fixtures.WorkspaceResultPeopleDeskRevisedID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.WorkspaceResult.GetX(ctx, id).Revision
			}},
		{"rule", "rules", fixtures.RuleTagClickedID, []apitokens.Scope{apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite}, `{"name":"Patched"}`, "activityState", `"active"`, fixtures.RereadID, fixtures.RuleRereadID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.Rule.GetX(ctx, id).Revision
			}},
		{"automation", "automations", fixtures.AutomationWelcomeSeriesID, []apitokens.Scope{apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite}, `{"name":"Patched"}`, "activityState", `"active"`, fixtures.RereadID, fixtures.AutomationRereadID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.Automation.GetX(ctx, id).Revision
			}},
		{"integration", "integrations", fixtures.IntegrationAcmeGenericAID, []apitokens.Scope{apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite}, `{"name":"Patched"}`, "enabled", `true`, fixtures.RereadID, fixtures.IntegrationRereadID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.Integration.GetX(ctx, id).Revision
			}},
		{"webhook", "webhooks", fixtures.WebhookCodebasicsID, []apitokens.Scope{apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite}, `{"enabled":false}`, "url", `"https://codebasics.dev/webhooks/sphericon"`, fixtures.RereadID, fixtures.WebhookRereadID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.WebhookEndpoint.GetX(ctx, id).Revision
			}},
		{"contact", "contacts", fixtures.ContactAliceID, []apitokens.Scope{apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite}, `{"firstName":"Patched"}`, "lastName", `"Smith"`, fixtures.RereadID, fixtures.ContactRereadID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.Contact.GetX(ctx, id).Revision
			}},
		{"custom field", "custom-fields", fixtures.CustomFieldAcmePlanID, []apitokens.Scope{apitokens.ScopeCustomFieldsRead, apitokens.ScopeCustomFieldsWrite}, `{"name":"Patched"}`, "key", `"plan"`, fixtures.RereadID, fixtures.CustomFieldRereadID,
			func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
				return env.Unscoped.CustomField.GetX(ctx, id).Revision
			}},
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

// bodyOf is the JSON object a response answered.
func bodyOf(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return body
}

// assertPreconditions is the contract of every write conditional on If-Match (ADR 0222): without the
// header a 428 precondition_required, with the stale one a 412 revision_changed. headers are those
// the write carries besides If-Match.
func assertPreconditions(t *testing.T, env *testhelper.TestEnv, bearer, method, path, body string, headers map[string]string, stale string) {
	t.Helper()
	missing := send(t, env, bearer, method, path, body, headers)
	assert.Equal(t, http.StatusPreconditionRequired, missing.Code, "%s %s without If-Match: %s", method, path, missing.Body.String())
	missingCode := bodyOf(t, missing)["code"]
	assert.Equal(t, "precondition_required", missingCode, "%s %s", method, path)

	old := send(t, env, bearer, method, path, body, lo.Assign(headers, map[string]string{"If-Match": stale}))
	assert.Equal(t, http.StatusPreconditionFailed, old.Code, "%s %s with a stale If-Match: %s", method, path, old.Body.String())
	oldCode := bodyOf(t, old)["code"]
	assert.Equal(t, "revision_changed", oldCode, "%s %s", method, path)
}

func (r conditionalResource) patchHeaders(etag string) map[string]string {
	headers := map[string]string{"Content-Type": mergePatch}
	if etag != "" {
		headers["If-Match"] = etag
	}
	return headers
}

// Every update of the external API is a merge PATCH conditional on If-Match (ADR 0222): with the
// current one a 200 whose ETag is the new Revision and whose fields the patch left out are kept,
// without the header a 428 and with a stale one a 412, neither writing anything. There is no PUT.
func TestExternalUpdatesAreConditionalMergePatches(t *testing.T) {
	for _, r := range conditionalResources() {
		path := applink.At(paths.API, r.path, testhelper.ID(r.id)).String()
		t.Run(r.name+" has no PUT", func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, r.scopes...)
			revision := r.revision(t.Context(), env, r.id)

			put := send(t, env, bearer, http.MethodPut, path, r.patch, map[string]string{"Content-Type": "application/json", "If-Match": testhelper.ETag(revision)})

			assert.Equal(t, http.StatusMethodNotAllowed, put.Code, put.Body.String())
		})
		t.Run(r.name+" with the current Revision", func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, r.scopes...)
			revision := r.revision(t.Context(), env, r.id)

			patched := send(t, env, bearer, http.MethodPatch, path, r.patch, r.patchHeaders(testhelper.ETag(revision)))

			require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
			next := r.revision(t.Context(), env, r.id)
			assert.NotEqual(t, revision, next, "an update moves the Revision")
			assert.Equal(t, testhelper.ETag(next), patched.Header().Get("ETag"))
			kept := testhelper.JSONFieldsOf(t, patched.Body.String())[r.kept]
			assert.JSONEq(t, r.value, string(kept), "a field the patch leaves out is kept")
		})
		t.Run(r.name+" without If-Match", func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, r.scopes...)
			revision := r.revision(t.Context(), env, r.id)

			rec := send(t, env, bearer, http.MethodPatch, path, r.patch, r.patchHeaders(""))

			assert.Equal(t, http.StatusPreconditionRequired, rec.Code, rec.Body.String())
			code := bodyOf(t, rec)["code"]
			assert.Equal(t, "precondition_required", code)
			after := r.revision(t.Context(), env, r.id)
			assert.Equal(t, revision, after, "a refused update changes nothing")
		})
		// The Revision named was the resource's until its last change.
		t.Run(r.name+" with a stale If-Match", func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearerFor(t, r.revisedIn, r.scopes...)
			revised := applink.At(paths.API, r.path, testhelper.ID(r.revised)).String()

			rec := send(t, env, bearer, http.MethodPatch, revised, r.patch, r.patchHeaders(testhelper.ETag(1)))

			assert.Equal(t, http.StatusPreconditionFailed, rec.Code, rec.Body.String())
			code := bodyOf(t, rec)["code"]
			assert.Equal(t, "revision_changed", code)
			after := r.revision(t.Context(), env, r.revised)
			assert.Equal(t, int64(2), after, "a refused update changes nothing")
		})
	}
}

// An update input carries no revision: the contract does not declare it, so a body that names one is
// refused as any unknown property, and the If-Match is the only place a Revision is named.
func TestExternalUpdatesTakeNoRevisionInTheBody(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTemplatesWrite)
	path := apilinks.TemplatesGet(testhelper.ID(fixtures.TemplateWelcomeID)).String()
	revision := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID).Revision

	rec := send(t, env, bearer, http.MethodPatch, path, `{"subject":"Patched","revision":999}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": testhelper.ETag(revision)})

	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Contains(t, rec.Body.String(), "/revision")
}

// Publish and Revert of a Rule and of an Automation are conditional on If-Match too (ADR 0222): a 428
// without it and a 412 with a stale one, and they take no body.
func TestExternalPublishAndRevertAreConditionalOnIfMatch(t *testing.T) {
	cases := []struct {
		name, path string
		id         int64
		revision   func(context.Context, *testhelper.TestEnv, int64) int64
	}{
		{"rule", "rules", fixtures.RuleRereadID, func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
			return env.Unscoped.Rule.GetX(ctx, id).Revision
		}},
		{"automation", "automations", fixtures.AutomationRereadID, func(ctx context.Context, env *testhelper.TestEnv, id int64) int64 {
			return env.Unscoped.Automation.GetX(ctx, id).Revision
		}},
	}
	preconditions := map[string]struct {
		match  string
		status int
		code   string
	}{
		"without If-Match":      {"", http.StatusPreconditionRequired, "precondition_required"},
		"with a stale If-Match": {testhelper.ETag(1), http.StatusPreconditionFailed, "revision_changed"},
	}
	for _, c := range cases {
		for _, action := range []string{"publish", "revert"} {
			for name, tc := range preconditions {
				t.Run(c.name+" "+action+" "+name, func(t *testing.T) {
					env := testhelper.Setup(t)
					bearer := env.ScopedBearerFor(t, fixtures.RereadID, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
					base := applink.At(paths.API, c.path, testhelper.ID(c.id)).String()
					revision := c.revision(t.Context(), env, c.id)
					headers := lo.Ternary(tc.match == "", nil, map[string]string{"If-Match": tc.match})

					rec := send(t, env, bearer, http.MethodPost, applink.At(base, action).String(), "", headers)

					assert.Equal(t, tc.status, rec.Code, rec.Body.String())
					code := bodyOf(t, rec)["code"]
					assert.Equal(t, tc.code, code)
					after := c.revision(t.Context(), env, c.id)
					assert.Equal(t, revision, after)
				})
			}
		}
	}
}
