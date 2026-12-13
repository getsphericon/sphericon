package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Automation is not published from a From on no verified Sending domain (ADR 0233): the external
// API, and so MCP, refuses with the problem code unverified_from naming the Integration and its From.
func TestExternalPublishingAnAutomationFromAnUnverifiedFromIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LapsedID, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish))

	_, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{ID: entityIDString(fixtures.AutomationLapsedWinBackID), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, fixtures.AutomationLapsedWinBackID))})

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeUnverifiedFrom, refused.Code)
	assert.Contains(t, refused.Detail.Value, fixtures.IntegrationLapsedDefaultName)
	assert.Contains(t, refused.Detail.Value, "hello@"+fixtures.SendingDomainLapsedDomain)
}

// A send step through a verified Sending domain is published, and so is one through a Test inbox,
// which keeps its messages inside, so its From is never refused, even with no verified Sending
// domain at all: Globex has none, and keeps a Test inbox.
func TestExternalPublishingAnAutomationIsAcceptedThroughAVerifiedDomainAndTheTestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	globex := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish))
	inbox := externalapi.NewOptNilEntityId(entityIDString(fixtures.IntegrationGlobexInboxID))
	created, err := globex.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Through the inbox", Trigger: testhelper.ExternalTrigger("signup"), Steps: testhelper.ExternalPathEdit(emailStepVia(inbox)),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	verified, verifiedErr := acme.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{ID: entityIDString(fixtures.AutomationWinBackID), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, fixtures.AutomationWinBackID))})
	kept, keptErr := globex.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{ID: created.Response.ID, IfMatch: testhelper.ETag(int64(created.Response.Revision))})

	require.NoError(t, verifiedErr)
	require.NoError(t, keptErr)
	assert.Equal(t, externalapi.AutomationActivityStateActive, verified.Response.ActivityState)
	assert.Equal(t, externalapi.AutomationActivityStateActive, kept.Response.ActivityState)
}
