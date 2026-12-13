package site_test

import (
	"strings"
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationversion"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The hosts of an Automation's and a Rule's draft in their review (ADR 0132): every host the
// draft's messages reach, and the host of every HTTP step and HTTP Action URL the draft adds against
// the live version, never the URL itself.

var httpUse = []siteapi.HostUse{siteapi.HostUseHTTP}

// draftHosts is a draft review's hosts as shown.
func draftHosts(hosts []siteapi.ReviewHost) []reviewedHost {
	return lo.Map(hosts, func(h siteapi.ReviewHost, _ int) reviewedHost {
		return reviewedHost{Host: h.Host.Value, New: h.New, Uses: h.Uses, URL: h.URL.Value}
	})
}

// slackStep is the Notify Slack Automation's live HTTP step as an edit keeps it: its id and header
// name resent, its URL, header value and secret left to the stored ones.
var slackStep = siteapi.HttpStepInput{
	ID:      siteapi.NewOptStepId(siteapi.StepId(uuid.MustParse("01900000-0000-0000-0000-000000000001"))),
	Name:    "notify",
	Body:    `{"text": "New signup: {{ first_name }} {{ last_name }}"}`,
	Headers: []siteapi.AutomationHttpHeaderInput{{Name: "Authorization"}},
}

// editSlackSteps writes the steps of the Notify Slack Automation's draft in the app, as its Owner.
func editSlackSteps(t *testing.T, env *testhelper.TestEnv, steps ...any) {
	t.Helper()
	ctx := t.Context()
	id := int64(fixtures.AutomationNotifySlackID)
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(steps...),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
}

// An HTTP step the draft adds shows its host, used by HTTP, and never its path or query; the live
// version's HTTP step, kept as it is, is not listed. Fixture: Notify Slack, live with an HTTP step
// to hooks.slack.com and no draft.
func TestAnHTTPStepTheDraftAddsShowsOnlyItsHost(t *testing.T) {
	env := testhelper.Setup(t)
	editSlackSteps(t, env, slackStep, siteapi.HttpStepInput{
		Name: "orders", Body: `{}`, URL: siteapi.NewOptString("https://API.shopfront.io:8443/v1/orders?key=s3cret"),
	})

	got := draftHosts(automationReview(t, env, int64(fixtures.AutomationNotifySlackID)).Hosts)

	assert.Equal(t, []reviewedHost{{Host: "api.shopfront.io", New: true, Uses: httpUse}}, got)
}

// The live version's HTTP step resent with the same URL is not listed: the URL is compared in the
// clear, not as the ciphertext a save seals anew.
func TestAnHTTPStepResentWithTheLiveURLIsNotListed(t *testing.T) {
	env := testhelper.Setup(t)
	resent := slackStep
	resent.URL = siteapi.NewOptString("https://hooks.slack.com/services/T000/B000/XXXX")
	editSlackSteps(t, env, resent)

	got := automationReview(t, env, int64(fixtures.AutomationNotifySlackID)).Hosts

	assert.Empty(t, got)
}

// The live version's HTTP step whose URL the draft changes is listed by its new host: the step
// keeps its id, but what the draft calls is a URL the live version does not.
func TestAnHTTPStepWhoseURLTheDraftChangesIsListed(t *testing.T) {
	env := testhelper.Setup(t)
	changed := slackStep
	changed.URL = siteapi.NewOptString("https://hooks.slack.com/services/T000/B000/YYYY")
	editSlackSteps(t, env, changed)

	got := draftHosts(automationReview(t, env, int64(fixtures.AutomationNotifySlackID)).Hosts)

	assert.Equal(t, []reviewedHost{{Host: "hooks.slack.com", New: true, Uses: httpUse}}, got)
}

// editRuleActions writes the Actions of the Acme Rule id's draft in the app, as its Owner.
func editRuleActions(t *testing.T, env *testhelper.TestEnv, id int64, actions ...siteapi.SiteRuleActionInput) {
	t.Helper()
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	edit := ruleEdit(t, c, testhelper.EID[siteapi.EntityId](id))
	edit.Actions = lo.Map(actions, func(a siteapi.SiteRuleActionInput, _ int) siteapi.SiteRuleActionEdit { return actionEdit(a) })
	_, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
}

// liveHookAction is the HTTP Execution Rule's live http Action as an edit keeps it: its id resent,
// its URL left to the stored one.
var liveHookAction = siteapi.SiteRuleActionInput{
	Type: siteapi.RuleActionTypeHTTP, ID: siteapi.NewOptString("01J00000000000000000000001"), Body: siteapi.NewOptString("{}"),
}

// An http Action added to a Rule's draft shows its host, used by HTTP, and never its path or query;
// the live version's Action, kept, is not listed. Fixture: Execute HTTP actions, live with an http
// Action to hooks.example.com and no draft.
func TestAnHTTPActionTheRuleDraftAddsShowsOnlyItsHost(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.RuleHTTPExecutionID)
	editRuleActions(t, env, id, liveHookAction, siteapi.SiteRuleActionInput{
		Type: siteapi.RuleActionTypeHTTP, Body: siteapi.NewOptString("{}"),
		URL: siteapi.NewOptString("https://crm.shopfront.io/hooks/contacts?token=s3cret"),
	})

	got := draftHosts(ruleReview(t, env, id).Hosts)

	assert.Equal(t, []reviewedHost{{Host: "crm.shopfront.io", New: true, Uses: httpUse}}, got)
}

// editWelcomeSteps writes the steps of the Welcome series' draft in the app, as its Owner.
func editWelcomeSteps(t *testing.T, env *testhelper.TestEnv, steps ...any) {
	t.Helper()
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(steps...),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
}

// storeWelcomeEmailBody stores html as the body of the email Step at i of the Welcome series'
// draft. The review reads the stored body, so the test gives it the hosts it is about, as
// writeBody does a Broadcast's.
func storeWelcomeEmailBody(t *testing.T, env *testhelper.TestEnv, i int, html string) {
	t.Helper()
	ctx := t.Context()
	draft, err := env.Unscoped.AutomationVersion.Query().
		Where(automationversion.AutomationID(fixtures.AutomationWelcomeSeriesID)).
		Order(ent.Desc(automationversion.FieldVersion)).
		First(ctx)
	require.NoError(t, err)
	email := storedEmail(t, draft.Steps, i)
	email.Body = html
	draft.Steps.Steps[i].Payload = email
	env.Unscoped.AutomationVersion.UpdateOne(draft).SetSteps(draft.Steps).ExecX(ctx)
}

// welcomeEmail is an email Step of the Welcome series, written in the editor.
var welcomeEmail = siteapi.EmailStepInput{Subject: "Welcome", Doc: siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Welcome"))}

// An email Step's link to a new host is listed as new in the Automation's draft review, beside a
// known host, its image and a link whose host is a merge tag. Fixture: Acme knows acme.com.
func TestAnEmailStepsLinkToANewHostIsListedNew(t *testing.T) {
	env := testhelper.Setup(t)
	editWelcomeSteps(t, env, welcomeEmail)
	storeWelcomeEmailBody(t, env, 0, `<p><a href="https://news.shopfront.io/">read</a><img src="https://acme.com/logo.png">`+
		`<a href="https://{{ shop_host }}/offer">yours</a></p>`)

	got := draftHosts(automationReview(t, env, int64(fixtures.AutomationWelcomeSeriesID)).Hosts)

	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: imageUse},
		{Host: "news.shopfront.io", New: true, Uses: linkUse},
		{URL: "https://{{ shop_host }}/offer", New: false, Uses: linkUse},
	}, got)
}

// The SMS and Telegram Steps of a draft list their hosts: an SMS's links, a Telegram message's
// links, buttons and image.
func TestTheSMSAndTelegramStepsOfADraftListTheirHosts(t *testing.T) {
	env := testhelper.Setup(t)
	editWelcomeSteps(t, env,
		siteapi.SmsStepInput{Text: "Sale: https://shop.shopfront.io/sale"},
		siteapi.TelegramStepInput{
			Text:     `The <a href="https://learn.shopfront.io/sql">course</a>`,
			ImageUrl: siteapi.NewOptString("https://cdn.shopfront.io/cover.png"),
			Buttons:  []siteapi.TelegramButtonInput{{Label: "Enroll", URL: "https://enroll.shopfront.io/sql"}},
		})

	got := draftHosts(automationReview(t, env, int64(fixtures.AutomationWelcomeSeriesID)).Hosts)

	assert.Equal(t, []reviewedHost{
		{Host: "cdn.shopfront.io", New: true, Uses: imageUse},
		{Host: "enroll.shopfront.io", New: true, Uses: linkUse},
		{Host: "learn.shopfront.io", New: true, Uses: linkUse},
		{Host: "shop.shopfront.io", New: true, Uses: linkUse},
	}, got)
}

// welcomeDraftReaching makes the Welcome series' draft link to news.shopfront.io in an email and
// call api.shopfront.io in an HTTP step.
func welcomeDraftReaching(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	editWelcomeSteps(t, env,
		welcomeEmail,
		siteapi.HttpStepInput{Name: "crm", Body: `{}`, URL: siteapi.NewOptString("https://api.shopfront.io/v1/contacts?key=s3cret")})
	storeWelcomeEmailBody(t, env, 0, `<p><a href="https://news.shopfront.io/">read</a></p>`)
}

// knownToABroadcast is which of hosts a Broadcast's review marks new once its body links to each:
// the Known hosts of the Workspace, read through a send that is no Publish.
func knownToABroadcast(t *testing.T, env *testhelper.TestEnv, hosts ...string) []string {
	t.Helper()
	id := int64(fixtures.BroadcastDraftID)
	links := lo.Map(hosts, func(h string, _ int) string { return `<a href="https://` + h + `/">x</a>` })
	writeBody(t, env, id, "<p>"+strings.Join(links, "")+"</p>")
	return newHosts(reviewOf(t, env, id))
}

// Publish by a User in the app makes the draft's hosts known, those of its messages and of the
// HTTP step it adds: a Broadcast that links to them marks none new.
func TestPublishInTheAppMakesTheDraftsHostsKnown(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	welcomeDraftReaching(t, env)

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsPublish(ctx,
		&siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, id))},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	known := knownToABroadcast(t, env, "news.shopfront.io", "api.shopfront.io")
	assert.Empty(t, known)
}

// Publish confirms only the hosts the review listed: the host of the HTTP step the draft adds
// becomes known, while the host the live version already called, which the review did not list,
// stays as it was.
func TestPublishConfirmsOnlyTheHostsTheReviewListed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationNotifySlackID)
	editSlackSteps(t, env, slackStep, siteapi.HttpStepInput{
		Name: "orders", Body: `{}`, URL: siteapi.NewOptString("https://api.shopfront.io/v1/orders?key=s3cret"),
	})

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsPublish(ctx,
		&siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, id))},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	known := knownToABroadcast(t, env, "hooks.slack.com", "api.shopfront.io")
	assert.Equal(t, []string{"hooks.slack.com"}, known)
}

// The same Publish through an Agent connection with mcp:send, a Personal token or the Workspace's API
// token makes no host known (ADR 0132): an agent cannot make its own host familiar.
func TestPublishByATokenOrAnAgentConnectionMakesNoHostKnown(t *testing.T) {
	scopes := []apitokens.Scope{apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish}
	cases := []struct {
		name   string
		bearer func(env *testhelper.TestEnv) string
	}{
		{"an agent connection with mcp:send", func(env *testhelper.TestEnv) string {
			return env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, append(scopes, apitokens.ScopeMcpSend)...)
		}},
		{"a personal token", func(env *testhelper.TestEnv) string {
			return env.PersonalBearer(t, fixtures.OwnerJohnEmail, scopes...)
		}},
		{"the workspace's api token", func(env *testhelper.TestEnv) string {
			return env.ScopedBearer(t, scopes...)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			id := int64(fixtures.AutomationWelcomeSeriesID)
			welcomeDraftReaching(t, env)

			_, err := env.ExternalWithToken(t, tc.bearer(env)).AutomationsPublish(ctx,
				externalapi.AutomationsPublishParams{ID: testhelper.EID[externalapi.EntityId](id), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, id))})
			require.NoError(t, err)

			known := knownToABroadcast(t, env, "news.shopfront.io", "api.shopfront.io")
			assert.Equal(t, []string{"api.shopfront.io", "news.shopfront.io"}, known)
		})
	}
}

// Publish of a Rule by a User in the app makes the host of the http Action its draft adds known.
func TestPublishOfARuleInTheAppMakesItsHTTPHostKnown(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.RuleHTTPExecutionID)
	editRuleActions(t, env, id, liveHookAction, siteapi.SiteRuleActionInput{
		Type: siteapi.RuleActionTypeHTTP, Body: siteapi.NewOptString("{}"), URL: siteapi.NewOptString("https://crm.shopfront.io/hooks"),
	})

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteRulesPublish(ctx,
		&siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, id))},
		siteapi.SiteRulesPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	known := knownToABroadcast(t, env, "crm.shopfront.io", "shop.shopfront.io")
	assert.Equal(t, []string{"shop.shopfront.io"}, known)
}
