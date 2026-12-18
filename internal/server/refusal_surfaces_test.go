package server_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	ht "github.com/ogen-go/ogen/http"
	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The refusals the server's error handler renders (review rule 15) answer the same status and
// body on /site and /api: the handlers return the module's error and the problem is written once.

// answer is the status and raw body of the last response a client received.
type answer struct {
	status int
	body   string
}

// answerCapture keeps the wire answer, which the typed client decodes away.
type answerCapture struct {
	inner ht.Client
	got   *answer
}

func (c answerCapture) Do(r *http.Request) (*http.Response, error) {
	res, err := c.inner.Do(r)
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	*c.got = answer{status: res.StatusCode, body: string(raw)}
	res.Body = io.NopCloser(strings.NewReader(string(raw)))
	return res, nil
}

// capture wraps a transport so that got holds each answer.
func capture(got *answer) func(ht.Client) ht.Client {
	return func(inner ht.Client) ht.Client { return answerCapture{inner: inner, got: got} }
}

func TestARefusedInputAnswers400AlikeOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	var site, ext answer
	siteClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, capture(&site))
	extClient := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeTokensWrite, apitokens.ScopeContactsRead), capture(&ext))

	// test writes: the site create of a token with a blank name is refused with 400 "name must not be empty" under /name
	_, err := siteClient.SiteTokensCreate(t.Context(), &siteapi.SiteCreateTokenInput{Name: "   ", Scopes: []siteapi.ApiTokenScope{siteapi.ApiTokenScopeContactsRead}},
		siteapi.SiteTokensCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	// test writes: the API create of a token with a blank name is refused with 400 "name must not be empty" under /name
	_, err = extClient.AuthTokensCreate(t.Context(), &externalapi.CreateApiTokenInput{Name: "   ", Scopes: []externalapi.ApiTokenScope{externalapi.ApiTokenScopeContactsRead}}, externalapi.AuthTokensCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	want := `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"name must not be empty","errors":[{"pointer":"/name","code":"invalid_value","detail":"name must not be empty"}]}`
	assert.Equal(t, http.StatusBadRequest, site.status)
	assert.JSONEq(t, want, site.body)
	assert.Equal(t, http.StatusBadRequest, ext.status)
	assert.JSONEq(t, want, ext.body)
}

func TestARemovalOfARowInUseAnswers409AlikeOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	var site, ext answer
	siteClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, capture(&site))
	extClient := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite), capture(&ext))

	// test writes: the site delete of the VIP tag a rule uses is refused with 409 and its usedBy
	err := siteClient.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.TagVipID)})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	// test writes: the API delete of the VIP tag a rule uses is refused with 409 and its usedBy
	err = extClient.TagsDelete(t.Context(), externalapi.TagsDeleteParams{ID: testhelper.EID[externalapi.EntityId](fixtures.TagVipID)})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	assert.Equal(t, http.StatusConflict, site.status)
	assert.Equal(t, http.StatusConflict, ext.status)
	assert.JSONEq(t, site.body, ext.body)
	assert.Contains(t, site.body, `"usedBy":[{"kind":`)
	assert.Contains(t, site.body, `"name":"`+fixtures.RuleVipOnlyName+`"`)
}

// /api has no Workspace in its paths (a token is bound to one), so only /site can address a
// Workspace the caller cannot reach; an unknown one and a foreign one answer alike.
func TestAWorkspaceTheCallerCannotReachAnswers404AlikeOnEveryOperation(t *testing.T) {
	env := testhelper.Setup(t)
	var unknown, foreign answer
	unknownClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, capture(&unknown))
	foreignClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, capture(&foreign))

	// test writes: the delete of a tag in an unknown workspace is refused with 404 "workspace not found"
	err := unknownClient.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999), ID: testhelper.EID[siteapi.EntityId](fixtures.TagVipID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = foreignClient.SiteTokensList(t.Context(), siteapi.SiteTokensListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	want := `{"code":"not_found","status":404,"title":"Not Found","detail":"workspace not found"}`
	assert.Equal(t, http.StatusNotFound, unknown.status)
	assert.JSONEq(t, want, unknown.body)
	assert.Equal(t, http.StatusNotFound, foreign.status)
	assert.JSONEq(t, want, foreign.body)
}

// A Membership whose Role lacks the Permission an operation needs answers 403 with code
// permission_required (ADR 0061), apart from the other 403s. Permissions are a /site matter: an
// API token's counterpart is its scope.
func TestARoleWithoutThePermissionAnswers403WithItsCode(t *testing.T) {
	env := testhelper.Setup(t)
	var got answer
	member := env.SiteActorVia(t, fixtures.MemberMaryEmail, capture(&got))

	// test writes: the create of a token by member Mary is refused with 403 permission_required
	_, err := member.SiteTokensCreate(t.Context(), &siteapi.SiteCreateTokenInput{Name: "script", Scopes: []siteapi.ApiTokenScope{siteapi.ApiTokenScopeContactsRead}},
		siteapi.SiteTokensCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	want := `{"code":"permission_required","status":403,"title":"Forbidden","detail":"your role in this workspace does not allow managing API tokens"}`
	assert.Equal(t, http.StatusForbidden, got.status)
	assert.JSONEq(t, want, got.body)
}

// kindSurfaces is one Acme owner on /site and an Acme token on /api, each client keeping the last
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
	k.site = env.SiteActorVia(t, fixtures.OwnerJohnEmail, capture(k.siteAnswer))
	k.ext = env.ExternalVia(t, env.ScopedBearer(t,
		apitokens.ScopeTemplatesWrite, apitokens.ScopeTemplatesRead,
		apitokens.ScopeBroadcastsWrite, apitokens.ScopeAutomationsWrite,
		apitokens.ScopeWebhooksWrite, apitokens.ScopeIntegrationsWrite,
	), capture(k.extAnswer))
	return k
}

// A module's sentinel refusal carries its kind, and the error handler answers the kind: not found
// 404, refused 400 (under its field when it names one, with the detail it was made With), conflict
// 409. /site and /api answer the same status and body.
func TestAModuleRefusalAnswersByItsKindAlikeOnBothSurfaces(t *testing.T) {
	const missing = 99999
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// One http Action more than a Rule runs: a refusal of the Rule, not of one of its fields.
	hook := siteapi.SiteRuleActionInput{
		Type: siteapi.RuleActionTypeHTTP, URL: siteapi.NewOptString("https://hooks.example.com/x"), Body: siteapi.NewOptString("{}"),
	}
	hookExt := externalapi.RuleActionInput{OneOf: externalapi.NewHttpActionInputRuleActionInputSum(externalapi.HttpActionInput{
		Type: externalapi.HttpActionInputTypeHTTP, URL: externalapi.NewOptString("https://hooks.example.com/x"), Body: externalapi.NewOptString("{}"),
	})}
	hooks := []siteapi.SiteRuleActionInput{hook, hook, hook, hook, hook, hook}
	hooksExt := []externalapi.RuleActionInput{hookExt, hookExt, hookExt, hookExt, hookExt, hookExt}

	cases := []struct {
		name   string
		site   func(ctx context.Context, c *siteapi.Client) error
		ext    func(ctx context.Context, c *externalapi.Client) error
		status int
		want   string
	}{
		{
			name: "not found",
			site: func(ctx context.Context, c *siteapi.Client) error {
				_, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: ws, ID: testhelper.EID[siteapi.EntityId](missing)})
				return err
			},
			ext: func(ctx context.Context, c *externalapi.Client) error {
				_, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: testhelper.EID[externalapi.EntityId](missing)})
				return err
			},
			status: http.StatusNotFound,
			want:   `{"code":"not_found","status":404,"title":"Not Found","detail":"template not found"}`,
		},
		{
			name: "in conflict with its state",
			site: func(ctx context.Context, c *siteapi.Client) error {
				in := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastSentID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
					in.Name = "x"
				})
				// test writes: the site edit of the sent broadcast is refused with 409 invalid_state
				_, err := c.SiteEmailBroadcastsUpdate(ctx, in, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: ws, ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentID)})
				return err
			},
			ext: func(ctx context.Context, c *externalapi.Client) error {
				// test writes: the API edit of the sent broadcast is refused with 409 invalid_state
				_, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("x")},
					externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(1)), ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastSentID)})
				return err
			},
			status: http.StatusConflict,
			want:   `{"code":"invalid_state","status":409,"title":"Conflict","detail":"only draft broadcasts can be changed"}`,
		},
		{
			name: "refused with a detail",
			site: func(ctx context.Context, c *siteapi.Client) error {
				// test writes: the site create of a rule with 6 http actions is refused with 400 "a Rule has at most 5 http Actions"
				_, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{Name: siteapi.NewOptName("x"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "a"), Actions: hooks},
					siteapi.SiteRulesCreateParams{WorkspaceId: ws})
				return err
			},
			ext: func(ctx context.Context, c *externalapi.Client) error {
				// test writes: the API create of a rule with 6 http actions is refused with 400 "a Rule has at most 5 http Actions"
				_, err := c.RulesCreate(ctx, &externalapi.CreateRuleInput{Name: "x", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "a"), Actions: hooksExt}, externalapi.RulesCreateParams{})
				return err
			},
			status: http.StatusBadRequest,
			want:   `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"invalid rule: a Rule has at most 5 http Actions"}`,
		},
		{
			name: "refused on a field",
			site: func(ctx context.Context, c *siteapi.Client) error {
				// test writes: the site create of a webhook "not-a-url" is refused with 400 under /url
				_, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "not-a-url"},
					siteapi.SiteWebhooksCreateParams{WorkspaceId: ws})
				return err
			},
			ext: func(ctx context.Context, c *externalapi.Client) error {
				// test writes: the API create of a webhook "not-a-url" is refused with 400 under /url
				_, err := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "not-a-url"}, externalapi.WebhooksCreateParams{})
				return err
			},
			status: http.StatusBadRequest,
			want: `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"url must be an absolute http or https URL",` +
				`"errors":[{"pointer":"/url","code":"invalid_value","detail":"url must be an absolute http or https URL"}]}`,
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
			assert.JSONEq(t, tc.want, k.siteAnswer.body)
			assert.Equal(t, tc.status, k.extAnswer.status)
			assert.JSONEq(t, tc.want, k.extAnswer.body)
		})
	}
}

func TestAConflictRefusalAnswers409AlikeOnBothSurfaces(t *testing.T) {
	// Globex keeps its Test inbox (a fixture), so a second one is the conflict.
	env := testhelper.Setup(t)
	k := kindSurfaces{siteAnswer: &answer{}, extAnswer: &answer{}}
	k.site = env.SiteActorVia(t, fixtures.OwnerJaneEmail, capture(k.siteAnswer))
	k.ext = env.ExternalVia(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeIntegrationsWrite), capture(k.extAnswer))
	inbox := siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewInboxConfigInputSiteCreateIntegrationConfigInputSum(
		siteapi.InboxConfigInput{Kind: siteapi.InboxConfigInputKindInbox})}
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)}

	// test writes: the site create of a second Test inbox is refused with 409 "at most one Test inbox"
	_, err := k.site.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Name: siteapi.NewOptName("Second inbox"), Config: inbox}, params)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	// test writes: the API create of a second Test inbox is refused with 409 "at most one Test inbox"
	_, err = k.ext.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{Name: "Second inbox", Config: externalapi.CreateIntegrationConfigInput{
		OneOf: externalapi.NewInboxConfigInputCreateIntegrationConfigInputSum(externalapi.InboxConfigInput{Kind: externalapi.InboxConfigInputKindInbox}),
	}}, externalapi.IntegrationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	want := `{"code":"invalid_state","status":409,"title":"Conflict","detail":"a workspace has at most one Test inbox: use the one it has, or archive it first"}`
	assert.Equal(t, http.StatusConflict, k.siteAnswer.status)
	assert.JSONEq(t, want, k.siteAnswer.body)
	assert.Equal(t, http.StatusConflict, k.extAnswer.status)
	assert.JSONEq(t, want, k.extAnswer.body)
}

// Content that cannot render is the author's to fix: 400 with the reason, alike on both surfaces.
func TestContentThatCannotRenderAnswers400AlikeOnBothSurfaces(t *testing.T) {
	k := newKindSurfaces(t)
	broken := testhelper.ParagraphBlocks("{% if %}")

	// test writes: the site create of a template with "{% if %}" is refused with 400 "cannot be rendered"
	_, err := k.site.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurposeMarketing, Name: "Broken", Doc: testhelper.SiteBlocks(t, broken)},
		siteapi.SiteTemplatesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	// test writes: the API create of a template with "{% if %}" is refused with 400 "cannot be rendered"
	_, err = k.ext.TemplatesCreate(t.Context(), &externalapi.CreateTemplateInput{Purpose: externalapi.TemplatePurposeMarketing, Name: "Broken", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, broken)}, externalapi.TemplatesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	assert.Equal(t, http.StatusBadRequest, k.siteAnswer.status)
	assert.Equal(t, http.StatusBadRequest, k.extAnswer.status)
	assert.JSONEq(t, k.siteAnswer.body, k.extAnswer.body)
	assert.Contains(t, k.siteAnswer.body, `"detail":"the message content cannot be rendered: `)
}

// A blank Workspace name is refused by accounts on its field, as a create and as a rename (/site
// only: /api has no Workspace operations).
func TestABlankWorkspaceNameIsRefusedOnItsField(t *testing.T) {
	k := newKindSurfaces(t)

	// test writes: the site create of a workspace with a blank name is refused with 400 under /name
	_, err := k.site.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "   "})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	created := *k.siteAnswer
	// test writes: the site rename of a workspace to a blank name is refused with 400 under /name
	_, err = k.site.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{Name: "   "},
		siteapi.SiteWorkspacesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	renamed := *k.siteAnswer

	want := `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"name must not be empty","errors":[{"pointer":"/name","code":"invalid_value","detail":"name must not be empty"}]}`
	assert.Equal(t, http.StatusBadRequest, created.status)
	assert.JSONEq(t, want, created.body)
	assert.Equal(t, http.StatusBadRequest, renamed.status)
	assert.JSONEq(t, want, renamed.body)
}

// A conflict that names a request field answers 409 with the message under that field, alike on
// both surfaces: an alias key another Contact already has.
func TestAConflictOnAFieldAnswers409UnderTheFieldAlikeOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	var site, ext answer
	siteClient := env.SiteActorVia(t, fixtures.OwnerJohnEmail, capture(&site))
	extClient := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite), capture(&ext))

	// test writes: the site create of a contact with Alice's email is refused with 409 already_exists under /email
	_, err := siteClient.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString(fixtures.ContactAliceEmail)},
		siteapi.SiteContactsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	// test writes: the API create of a contact with Alice's email is refused with 409 already_exists under /email
	_, err = extClient.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail)}, externalapi.ContactsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	want := `{"code":"already_exists","status":409,"title":"Conflict","detail":"email already exists","errors":[{"pointer":"/email","code":"already_exists","detail":"email already exists"}]}`
	assert.Equal(t, http.StatusConflict, site.status)
	assert.JSONEq(t, want, site.body)
	assert.Equal(t, http.StatusConflict, ext.status)
	assert.JSONEq(t, want, ext.body)
}

// A Test send of a Workspace whose sending is held is refused with the hold's reason (400), alike
// on both surfaces: the outbound module refuses it and the error handler renders it.
func TestAHeldTestSendAnswers400AlikeOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	var site, ext answer
	siteClient := env.SiteActorVia(t, fixtures.FrozenOwnerEmail, capture(&site))
	extClient := env.ExternalVia(t, env.ScopedBearerFor(t, fixtures.FrozenID,
		apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite), capture(&ext))

	// test writes: the site test send of the Frozen draft is refused with 400 "sending is suspended for this workspace"
	_, err := siteClient.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.FrozenOwnerEmail},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.FrozenID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastFrozenDraftID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	// test writes: the API test send of the Frozen draft is refused with 400 "sending is suspended for this workspace"
	_, err = testhelper.TestSendEmailBroadcast(t.Context(), extClient, &externalapi.TestSendEmailBroadcastInput{Email: fixtures.FrozenOwnerEmail},
		externalapi.BroadcastsTestSendParams{ID: testhelper.EID[externalapi.EntityId](fixtures.BroadcastFrozenDraftID)})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	want := `{"code":"invalid_request","status":400,"title":"Bad Request","detail":"the message was not sent: sending is suspended for this workspace"}`
	assert.Equal(t, http.StatusBadRequest, site.status)
	assert.JSONEq(t, want, site.body)
	assert.Equal(t, http.StatusBadRequest, ext.status)
	assert.JSONEq(t, want, ext.body)
}
