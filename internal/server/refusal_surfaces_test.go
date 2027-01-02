package server_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The refusals the server's error handler renders (review rule 15) retain the domain's message on /ui and /api, with each surface's own body.

// answer is the status and raw body of the last response a client received.
type answer struct {
	status  int
	headers http.Header
	body    string
}

// siteCapture and extCapture keep the wire answer, which the typed client decodes away: a
// response editor of each generated client.
func siteCapture(got *answer) siteapi.ClientOption {
	return siteapi.WithResponseEditor(func(_ context.Context, res *http.Response) error { return keep(got, res) })
}

func extCapture(got *answer) externalapi.ClientOption {
	return externalapi.WithResponseEditor(func(_ context.Context, res *http.Response) error { return keep(got, res) })
}

func keep(got *answer, res *http.Response) error {
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	*got = answer{status: res.StatusCode, headers: res.Header.Clone(), body: string(raw)}
	res.Body = io.NopCloser(bytes.NewReader(raw))
	return nil
}

func TestSiteDuplicateTopicNamesTheFormField(t *testing.T) {
	env := testhelper.Setup(t)
	var got answer
	client := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteCapture(&got))

	// test writes: a second Topic with the fixture's name is refused under name
	_, err := client.SiteTopicsCreate(t.Context(), &siteapi.SiteCreateTopicInput{Name: fixtures.TopicPromotionsName},
		siteapi.SiteTopicsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, http.StatusConflict, got.status)
	assert.Contains(t, got.headers.Get("Content-Type"), "application/json")
	assert.JSONEq(t, `{"fields":{"name":"a topic named \"Promotions\" already exists: choose another name"}}`, got.body)
}

func TestSiteErrorsBeforeBusinessHandlersUseTheSiteContract(t *testing.T) {
	env := testhelper.Setup(t, withSmallBodyCap())

	unsigned := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ui/me", nil))
	assert.Equal(t, http.StatusUnauthorized, unsigned.Code)
	assert.Contains(t, unsigned.Header().Get("Content-Type"), "application/json")
	assert.JSONEq(t, `{"fields":{},"form":"Unauthorized"}`, unsigned.Body.String())

	large := postJSON(t, env, "/ui/session", testhelper.Document(t, map[string]any{"password": strings.Repeat("x", bodyCap)}), nil)
	assert.Equal(t, http.StatusRequestEntityTooLarge, large.Code)
	assert.Equal(t, "application/json", large.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"fields":{},"form":"the request body is larger than the limit of 4096 bytes"}`, large.Body.String())
}

func TestSiteUnexpectedFailureHidesDiagnostics(t *testing.T) {
	env := testhelper.Setup(t, development())
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/ui/session",
		iotest.ErrReader(errors.New("private diagnostic")))
	req.Header.Set("Content-Type", "application/json")
	got := env.Serve(req)
	assert.Equal(t, http.StatusInternalServerError, got.Code)
	assert.Equal(t, "application/json", got.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"fields":{},"form":"Internal Server Error"}`, got.Body.String())
}

func TestARefusedInputAnswers400OnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	var site, ext answer
	siteClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteCapture(&site))
	extClient := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeTokensWrite, apitokens.ScopeContactsRead), extCapture(&ext))

	// test writes: the site create of a token with a blank name is refused with 400 "name must not be empty" under /name
	_, err := siteClient.SiteTokensCreate(t.Context(), &siteapi.SiteCreateTokenInput{Name: "   ", Scopes: []siteapi.APITokenScope{siteapi.APITokenScopeContactsRead}},
		siteapi.SiteTokensCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	// test writes: the API create of a token with a blank name is refused with 400 "name must not be empty" under /name
	_, err = extClient.TokensCreate(t.Context(), &externalapi.CreateAPITokenInput{Name: "   ", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeContactsRead}}, externalapi.TokensCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	siteWant := `{"fields":{"name":"name must not be empty"}}`
	want := `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"name must not be empty","errors":[{"pointer":"/name","code":"invalid_value","detail":"name must not be empty"}]}`
	assert.Equal(t, http.StatusBadRequest, site.status)
	assert.JSONEq(t, siteWant, site.body)
	assert.Equal(t, http.StatusBadRequest, ext.status)
	assert.JSONEq(t, want, ext.body)
}

func TestARemovalOfARowInUseAnswers409OnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	var site, ext answer
	siteClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteCapture(&site))
	extClient := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite), extCapture(&ext))

	// test writes: the site delete of the VIP tag a rule uses is refused with 409 and its usedBy
	err := siteClient.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TagID: testhelper.EID[siteapi.EntityID](fixtures.TagVipID)})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	// test writes: the API delete of the VIP tag a rule uses is refused with 409 and its usedBy
	err = extClient.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: testhelper.EID[externalapi.EntityID](fixtures.TagVipID)})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	assert.Equal(t, http.StatusConflict, site.status)
	assert.Equal(t, http.StatusConflict, ext.status)
	assert.Contains(t, site.headers.Get("Content-Type"), "application/json")
	assert.Contains(t, ext.headers.Get("Content-Type"), "application/problem+json")
	assert.Contains(t, site.body, `"fields":{}`)
	assert.Contains(t, ext.body, `"code":"in_use"`)
	assert.Contains(t, ext.body, `"usedBy":[{"kind":`)
	assert.Contains(t, site.body, `"usedBy":[{"kind":`)
	names := testhelper.JSONValuesOf(t, site.body, "name")
	assert.Contains(t, names, fixtures.RuleVipOnlyName)
}

// /api has no Workspace in its paths (a token is bound to one), so only /ui can address a
// Workspace the caller cannot reach; an unknown one and a foreign one answer alike.
func TestAWorkspaceTheCallerCannotReachAnswers404AlikeOnEveryOperation(t *testing.T) {
	env := testhelper.Setup(t)
	var unknown, foreign answer
	unknownClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteCapture(&unknown))
	foreignClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteCapture(&foreign))

	// test writes: the delete of a tag in an unknown workspace is refused with 404 "workspace not found"
	err := unknownClient.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](999999), TagID: testhelper.EID[siteapi.EntityID](fixtures.TagVipID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = foreignClient.SiteTokensList(t.Context(), siteapi.SiteTokensListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	want := `{"fields":{},"form":"workspace not found"}`
	assert.Equal(t, http.StatusNotFound, unknown.status)
	assert.JSONEq(t, want, unknown.body)
	assert.Equal(t, http.StatusNotFound, foreign.status)
	assert.JSONEq(t, want, foreign.body)
}

// A Membership whose Role lacks the Permission an operation needs receives a 403 with the reason.
func TestARoleWithoutThePermissionAnswers403WithItsReason(t *testing.T) {
	env := testhelper.Setup(t)
	var got answer
	member := env.SiteActorVia(t, fixtures.MemberMaryEmail, siteCapture(&got))

	// test writes: the create of a token by member Mary is refused with 403 permission_required
	_, err := member.SiteTokensCreate(t.Context(), &siteapi.SiteCreateTokenInput{Name: "script", Scopes: []siteapi.APITokenScope{siteapi.APITokenScopeContactsRead}},
		siteapi.SiteTokensCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	want := `{"code":"permission_required","fields":{},"form":"your role in this workspace does not allow managing API tokens"}`
	assert.Equal(t, http.StatusForbidden, got.status)
	assert.JSONEq(t, want, got.body)
}

// kindSurfaces is one Acme owner on /ui and an Acme token on /api, each client keeping the last
// answer it received.
type kindSurfaces struct {
	site       *siteapi.Client
	ext        *externalapi.Client
	siteAnswer *answer
	extAnswer  *answer
}

func newKindSurfaces(t *testing.T) kindSurfaces {
	t.Helper()
	env := testhelper.Setup(t)
	k := kindSurfaces{siteAnswer: &answer{}, extAnswer: &answer{}}
	k.site = env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteCapture(k.siteAnswer))
	k.ext = env.ExternalVia(t, env.ScopedBearer(t,
		apitokens.ScopeTemplatesWrite, apitokens.ScopeTemplatesRead,
		apitokens.ScopeBroadcastsWrite, apitokens.ScopeAutomationsWrite,
		apitokens.ScopeWebhooksWrite, apitokens.ScopeIntegrationsWrite,
	), extCapture(k.extAnswer))
	return k
}

// A module's sentinel refusal carries its kind, and the error handler answers the kind: not found
// 404, refused 400 (under its field when it names one, with the detail it was made With), conflict
// 409. The response bodies use their surface’s format.
func TestAModuleRefusalAnswersByItsKindOnBothSurfaces(t *testing.T) {
	const missing = 99999
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// One http Action more than a Rule runs: a refusal of the Rule, not of one of its fields.
	hook := siteapi.SiteRuleActionInput{
		Type: siteapi.RuleActionTypeHTTP, URL: siteapi.NewOptString("https://hooks.example.com/x"), Body: siteapi.NewOptString("{}"),
	}
	hookExt := externalapi.RuleActionInput{OneOf: externalapi.NewHTTPActionInputRuleActionInputSum(externalapi.HTTPActionInput{
		Type: externalapi.HTTPActionInputTypeHTTP, URL: externalapi.NewOptString("https://hooks.example.com/x"), Body: externalapi.NewOptString("{}"),
	})}
	hooks := []siteapi.SiteRuleActionInput{hook, hook, hook, hook, hook, hook}
	hooksExt := []externalapi.RuleActionInput{hookExt, hookExt, hookExt, hookExt, hookExt, hookExt}

	cases := []struct {
		name     string
		site     func(ctx context.Context, c *siteapi.Client) error
		ext      func(ctx context.Context, c *externalapi.Client) error
		status   int
		want     string
		siteWant string
	}{
		{
			name: "not found",
			site: func(ctx context.Context, c *siteapi.Client) error {
				_, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceID: ws, TemplateID: testhelper.EID[siteapi.EntityID](missing)})
				return err
			},
			ext: func(ctx context.Context, c *externalapi.Client) error {
				_, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateID: testhelper.EID[externalapi.EntityID](missing)})
				return err
			},
			status:   http.StatusNotFound,
			want:     `{"code":"not_found","status":404,"title":"Not Found","detail":"template not found"}`,
			siteWant: `{"fields":{},"form":"template not found"}`,
		},
		{
			name: "in conflict with its state",
			site: func(ctx context.Context, c *siteapi.Client) error {
				in := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastSentID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
					in.Name = "x"
				})
				// test writes: the site edit of the sent broadcast is refused with 409 invalid_state
				_, err := c.SiteEmailBroadcastsUpdate(ctx, in, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: ws, BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentID)})
				return err
			},
			ext: func(ctx context.Context, c *externalapi.Client) error {
				// test writes: the API edit of the sent broadcast is refused with 409 invalid_state
				_, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("x")},
					externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(1)), BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastSentID)})
				return err
			},
			status:   http.StatusConflict,
			want:     `{"code":"invalid_state","status":409,"title":"Conflict","detail":"only draft broadcasts can be changed"}`,
			siteWant: `{"fields":{},"form":"only draft broadcasts can be changed"}`,
		},
		{
			name: "refused with a detail",
			site: func(ctx context.Context, c *siteapi.Client) error {
				// test writes: the site create of a rule with 6 http actions is refused with 400 "a Rule has at most 5 http Actions"
				_, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{Name: siteapi.NewOptName("x"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "a"), Actions: hooks},
					siteapi.SiteRulesCreateParams{WorkspaceID: ws})
				return err
			},
			ext: func(ctx context.Context, c *externalapi.Client) error {
				// test writes: the API create of a rule with 6 http actions is refused with 400 "a Rule has at most 5 http Actions"
				_, err := c.RulesCreate(ctx, &externalapi.CreateRuleInput{Name: "x", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "a"), Actions: hooksExt}, externalapi.RulesCreateParams{})
				return err
			},
			status:   http.StatusBadRequest,
			want:     `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"invalid rule: a Rule has at most 5 http Actions"}`,
			siteWant: `{"fields":{},"form":"invalid rule: a Rule has at most 5 http Actions"}`,
		},
		{
			name: "refused on a field",
			site: func(ctx context.Context, c *siteapi.Client) error {
				// test writes: the site create of a webhook "not-a-url" is refused with 400 under /url
				_, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "not-a-url"},
					siteapi.SiteWebhooksCreateParams{WorkspaceID: ws})
				return err
			},
			ext: func(ctx context.Context, c *externalapi.Client) error {
				// test writes: the API create of a webhook "not-a-url" is refused with 400 under /url
				_, err := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "not-a-url"}, externalapi.WebhooksCreateParams{})
				return err
			},
			status: http.StatusBadRequest,
			want: `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"url must be an absolute http or https URL",
				"errors":[{"pointer":"/url","code":"invalid_value","detail":"url must be an absolute http or https URL"}]}`,
			siteWant: `{"fields":{"url":"url must be an absolute http or https URL"}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			k := newKindSurfaces(t)

			siteErr := tc.site(t.Context(), k.site)
			extErr := tc.ext(t.Context(), k.ext)

			testhelper.SiteRefusal(t, siteErr, tc.status)
			testhelper.ExternalRefusal(t, extErr, tc.status)

			assert.Equal(t, tc.status, k.siteAnswer.status)
			assert.JSONEq(t, tc.siteWant, k.siteAnswer.body)
			assert.Equal(t, tc.status, k.extAnswer.status)
			assert.JSONEq(t, tc.want, k.extAnswer.body)
		})
	}
}

// Content that cannot render is the author's to fix: 400 with the reason, alike on both surfaces.
func TestContentThatCannotRenderAnswers400OnBothSurfaces(t *testing.T) {
	k := newKindSurfaces(t)
	broken := testhelper.LinkBlocks("https://example.com/{% if %}")

	// test writes: the site create of a template with "{% if %}" in a link is refused with 400 "cannot be rendered"
	_, err := k.site.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurposeMarketing, Name: "Broken", Doc: testhelper.SiteBlocks(t, broken)},
		siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	// test writes: the API create of a template with "{% if %}" in a link is refused with 400 "cannot be rendered"
	_, err = k.ext.TemplatesCreate(t.Context(), &externalapi.CreateTemplateInput{Purpose: externalapi.TemplatePurposeMarketing, Name: "Broken", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, broken)}, externalapi.TemplatesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	assert.Equal(t, http.StatusBadRequest, k.siteAnswer.status)
	assert.Equal(t, http.StatusBadRequest, k.extAnswer.status)
	assert.Contains(t, k.siteAnswer.body, `"form":"the message content cannot be rendered: `)
	assert.Contains(t, k.extAnswer.body, `"detail":"the message content cannot be rendered: `)
}

// A blank Workspace name is refused by accounts on its field, as a create and as a rename (/ui
// only: /api has no Workspace operations).
func TestABlankWorkspaceNameIsRefusedOnItsField(t *testing.T) {
	k := newKindSurfaces(t)

	// test writes: the site create of a workspace with a blank name is refused with 400 under /name
	_, err := k.site.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "   "})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	created := *k.siteAnswer
	// test writes: the site rename of a workspace to a blank name is refused with 400 under /name
	_, err = k.site.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{Name: "   "},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	renamed := *k.siteAnswer

	want := `{"fields":{"name":"name must not be empty"}}`
	assert.Equal(t, http.StatusBadRequest, created.status)
	assert.JSONEq(t, want, created.body)
	assert.Equal(t, http.StatusBadRequest, renamed.status)
	assert.JSONEq(t, want, renamed.body)
}

// A conflict that names a request field answers 409 with the message under that field, alike on
// both surfaces: an alias key another Contact already has.
func TestAConflictOnAFieldAnswers409UnderTheFieldOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	var site, ext answer
	siteClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteCapture(&site))
	extClient := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite), extCapture(&ext))

	// test writes: the site create of a contact with Alice's email is refused with 409 already_exists under /email
	_, err := siteClient.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString(fixtures.ContactAliceEmail)},
		siteapi.SiteContactsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	// test writes: the API create of a contact with Alice's email is refused with 409 already_exists under /email
	_, err = extClient.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail)}, externalapi.ContactsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	siteWant := `{"fields":{"email":"email already exists"}}`
	want := `{"code":"already_exists","status":409,"title":"Conflict","detail":"email already exists","errors":[{"pointer":"/email","code":"already_exists","detail":"email already exists"}]}`
	assert.Equal(t, http.StatusConflict, site.status)
	assert.JSONEq(t, siteWant, site.body)
	assert.Equal(t, http.StatusConflict, ext.status)
	assert.JSONEq(t, want, ext.body)
}

// A Test send of a Workspace whose sending is held is refused with the hold's reason (400), alike
// on both surfaces: the outbound module refuses it and the error handler renders it.
func TestAHeldTestSendAnswers400OnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	var site, ext answer
	siteClient := env.SiteActorVia(t, fixtures.FrozenOwnerEmail, siteCapture(&site))
	extClient := env.ExternalVia(t, env.ScopedBearerFor(t, fixtures.FrozenID,
		apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite), extCapture(&ext))

	// test writes: the site test send of the Frozen draft is refused with 400 "sending is suspended for this workspace"
	_, err := siteClient.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.FrozenOwnerEmail},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.FrozenID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastFrozenDraftID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	// test writes: the API test send of the Frozen draft is refused with 400 "sending is suspended for this workspace"
	_, err = testhelper.TestSendEmailBroadcast(t.Context(), extClient, &externalapi.TestSendEmailBroadcastInput{Email: fixtures.FrozenOwnerEmail},
		externalapi.EmailBroadcastsTestSendParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastFrozenDraftID)})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	siteWant := `{"fields":{},"form":"the message was not sent: sending is suspended for this workspace"}`
	want := `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"the message was not sent: sending is suspended for this workspace"}`
	assert.Equal(t, http.StatusBadRequest, site.status)
	assert.JSONEq(t, siteWant, site.body)
	assert.Equal(t, http.StatusBadRequest, ext.status)
	assert.JSONEq(t, want, ext.body)
}
