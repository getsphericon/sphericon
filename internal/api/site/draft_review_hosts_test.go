package site_test

import (
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	// test writes: the Automation draft edit is the operation under test: every caller asserts the hosts the review lists or the publish confirms
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(steps...),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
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
	// test writes: the Rule draft edit is the operation under test: both callers assert the host the review lists or the publish makes known
	_, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), RuleId: testhelper.EID[siteapi.EntityId](id)})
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
	// test writes: the Automation draft edit is the operation under test: the caller asserts the hosts the review lists for its SMS and Telegram steps
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(steps...),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
}

// An email Step's link to a new host is listed as new in the Automation's draft review, beside a
// known host, its image and a link whose host is a merge tag. Fixture: Acme knows acme.com, and
// the Review hosts messages Automation holds the draft.
func TestAnEmailStepsLinkToANewHostIsListedNew(t *testing.T) {
	env := testhelper.Setup(t)

	got := draftHosts(automationReview(t, env, int64(fixtures.AutomationReviewMessagesID)).Hosts)

	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: imageUse},
		{Host: "news.shopfront.io", New: true, Uses: linkUse},
		{URL: "https://{{ shop_host }}/offer", New: false, Uses: linkUse},
	}, got)
}

// The SMS and Telegram Steps of a draft list their hosts: an SMS's links, a Telegram message's
// links, buttons and image. The SMS Step names Acme's Twilio account, which is not its Channel's
// default: a draft with no route to send by has no review, as its Publish is refused.
func TestTheSMSAndTelegramStepsOfADraftListTheirHosts(t *testing.T) {
	env := testhelper.Setup(t)
	editWelcomeSteps(t, env,
		siteapi.SmsStepInput{
			Text:          "Sale: https://shop.shopfront.io/sale",
			IntegrationId: siteapi.NewOptNilEntityId(testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeSmsID)),
		},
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

// knownToABroadcast is which of the hosts a Broadcast's review marks new: the Known hosts of the
// Workspace, read through a send that is no Publish. The Broadcast's body links to each host.
func knownToABroadcast(t *testing.T, env *testhelper.TestEnv, id int64) []string {
	t.Helper()
	return newHosts(reviewOf(t, env, id))
}

// Publish by a User in the app makes the draft's hosts known, those of its messages and of the
// HTTP step it adds: a Broadcast that links to them marks none new.
func TestPublishInTheAppMakesTheDraftsHostsKnown(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.AutomationReviewPublishingID)

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsPublish(ctx,
		&siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, id))},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	known := knownToABroadcast(t, env, int64(fixtures.BroadcastReviewNewsApiID))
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
		siteapi.SiteAutomationsPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	known := knownToABroadcast(t, env, int64(fixtures.BroadcastReviewSlackApiID))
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
			id := int64(fixtures.AutomationReviewPublishingID)

			// test writes: the external publish is the operation under test: which hosts it makes known
			_, err := env.ExternalWithToken(t, tc.bearer(env)).AutomationsPublish(ctx,
				externalapi.AutomationsPublishParams{AutomationId: testhelper.EID[externalapi.EntityId](id), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, id))})
			require.NoError(t, err)

			known := knownToABroadcast(t, env, int64(fixtures.BroadcastReviewNewsApiID))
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
		siteapi.SiteRulesPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), RuleId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	known := knownToABroadcast(t, env, int64(fixtures.BroadcastReviewCrmShopID))
	assert.Equal(t, []string{"shop.shopfront.io"}, known)
}
