package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/knownhost"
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

// knownHostsOf are the hosts a person confirmed for the Workspace, which no answer of a Publish shows.
func knownHostsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	known, err := env.Unscoped.KnownHost.Query().Where(knownhost.WorkspaceID(workspaceID)).Order(ent.Asc(knownhost.FieldHost)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(known, func(h *ent.KnownHost, _ int) string { return h.Host })
}

// An HTTP step the draft adds shows its host, used by HTTP, and never its path or query. The live
// version's HTTP step is not listed though its URL is sealed anew in the draft: the URL is compared in the
// clear, not as the ciphertext.
func TestAnHTTPStepTheDraftAddsShowsOnlyItsHost(t *testing.T) {
	review := sableAutomationReview(t, fixtures.AutomationSableHttpID)

	hosts := draftHosts(review.Hosts)
	assert.Equal(t, []reviewedHost{{Host: "api.shopfront.io", New: true, Uses: httpUse}}, hosts)
}

// The live version's HTTP step whose URL the draft changes is listed by its new host: the step
// keeps its id, but what the draft calls is a URL the live version does not.
func TestAnHTTPStepWhoseURLTheDraftChangesIsListed(t *testing.T) {
	review := sableAutomationReview(t, fixtures.AutomationSableMovedID)

	hosts := draftHosts(review.Hosts)
	assert.Equal(t, []reviewedHost{{Host: "hooks.slack.com", New: true, Uses: httpUse}}, hosts)
}

// The SMS and Telegram Steps of a draft list their hosts: an SMS's links, a Telegram message's
// links, buttons and image.
func TestTheSMSAndTelegramStepsOfADraftListTheirHosts(t *testing.T) {
	review := sableAutomationReview(t, fixtures.AutomationSableTextsID)

	hosts := draftHosts(review.Hosts)
	assert.Equal(t, []reviewedHost{
		{Host: "cdn.shopfront.io", New: true, Uses: imageUse},
		{Host: "enroll.shopfront.io", New: true, Uses: linkUse},
		{Host: "learn.shopfront.io", New: true, Uses: linkUse},
		{Host: "shop.shopfront.io", New: true, Uses: linkUse},
	}, hosts)
}

// An http Action added to a Rule's draft shows its host, used by HTTP, and never its path or query;
// the live version's Action, kept, is not listed.
func TestAnHTTPActionTheRuleDraftAddsShowsOnlyItsHost(t *testing.T) {
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteRulesReviewParams{WorkspaceID: eid(fixtures.SableID), RuleID: eid(fixtures.RuleSableHttpID)}

	review, err := sofia.SiteRulesReview(t.Context(), params)

	require.NoError(t, err)
	hosts := draftHosts(review.Hosts)
	assert.Equal(t, []reviewedHost{{Host: "crm.shopfront.io", New: true, Uses: httpUse}}, hosts)
}

// An email Step's link to a new host is listed as new in the Automation's draft review, beside a
// known host, its image and a link whose host is a merge tag. Fixture: Acme knows acme.com, and
// the Review hosts messages Automation holds the draft.
func TestAnEmailStepsLinkToANewHostIsListedNew(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsReviewParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationReviewMessagesID)}

	review, err := john.SiteAutomationsReview(t.Context(), params)

	require.NoError(t, err)
	hosts := draftHosts(review.Hosts)
	assert.Equal(t, []reviewedHost{
		{Host: "acme.com", New: false, Uses: imageUse},
		{Host: "news.shopfront.io", New: true, Uses: linkUse},
		{URL: "https://{{ shop_host }}/offer", New: false, Uses: linkUse},
	}, hosts)
}

// Publish by a User in the app makes the draft's hosts known, those of its messages and of the
// HTTP step it adds.
func TestPublishInTheAppMakesTheDraftsHostsKnown(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationReviewPublishingID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := john.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	known := knownHostsOf(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"acme.com", "api.shopfront.io", "news.shopfront.io"}, known)
}

// Publish confirms only the hosts the review listed: the host of the HTTP step the draft adds
// becomes known, while the host the live version already called, which the review did not list,
// stays as it was.
func TestPublishConfirmsOnlyTheHostsTheReviewListed(t *testing.T) {
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.SableID), AutomationID: eid(fixtures.AutomationSableHttpID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := sofia.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	known := knownHostsOf(t, env, fixtures.SableID)
	assert.Equal(t, []string{"api.shopfront.io"}, known)
}

// The same Publish through an Agent connection with mcp:send, a Personal token or the Workspace's API
// token makes no host known (ADR 0132): an agent cannot make its own host familiar.
func TestPublishByATokenOrAnAgentConnectionMakesNoHostKnown(t *testing.T) {
	scopes := []apitokens.Scope{apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish}
	for name, bearer := range map[string]func(t *testing.T, env *testhelper.TestEnv) string{
		"an agent connection with mcp:send": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, append(scopes, apitokens.ScopeMcpSend)...)
		},
		"a personal token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.PersonalBearer(t, fixtures.OwnerJohnEmail, scopes...)
		},
		"the workspace's api token": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearer(t, scopes...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			agent := env.ExternalOverMCP(t, bearer(t, env))
			params := externalapi.AutomationsPublishParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationReviewPublishingID), IfMatch: testhelper.ETag(1)}

			// test writes: the external publish is the operation under test: which hosts it makes known
			_, err := agent.AutomationsPublish(t.Context(), params)

			require.NoError(t, err)
			known := knownHostsOf(t, env, fixtures.AcmeID)
			assert.Equal(t, []string{"acme.com"}, known)
		})
	}
}

// Publish of a Rule by a User in the app makes the host of the http Action its draft adds known.
func TestPublishOfARuleInTheAppMakesItsHTTPHostKnown(t *testing.T) {
	env := testhelper.Setup(t)
	sofia := env.SiteActor(t, fixtures.SableOwnerSofiaEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.SableID), RuleID: eid(fixtures.RuleSableHttpID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := sofia.SiteRulesPublish(t.Context(), form, params)

	require.NoError(t, err)
	known := knownHostsOf(t, env, fixtures.SableID)
	assert.Equal(t, []string{"crm.shopfront.io"}, known)
}
