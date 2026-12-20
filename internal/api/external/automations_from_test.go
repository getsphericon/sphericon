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

	_, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationId: entityIDString(fixtures.AutomationLapsedWinBackID), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, fixtures.AutomationLapsedWinBackID))})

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
		Name: "Through the inbox", PublicName: externalapi.NewOptName("Welcome messages"), Trigger: testhelper.ExternalTrigger("signup"), Steps: testhelper.ExternalPathEdit(emailStepVia(inbox)),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	verified, verifiedErr := acme.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationId: entityIDString(fixtures.AutomationWinBackID), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, fixtures.AutomationWinBackID))})
	kept, keptErr := globex.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationId: created.Response.ID, IfMatch: testhelper.ETag(int64(created.Response.Revision))})

	require.NoError(t, verifiedErr)
	require.NoError(t, keptErr)
	assert.Equal(t, externalapi.AutomationActivityStateActive, verified.Response.ActivityState)
	assert.Equal(t, externalapi.AutomationActivityStateActive, kept.Response.ActivityState)
}

func TestExternalPublishingAnAutomationWithANameOnlyItsWorkspaceSeesIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish))
	inbox := externalapi.NewOptNilEntityId(entityIDString(fixtures.IntegrationGlobexInboxID))

	// test writes: create and publish the sending Automation whose missing Public name is under test
	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Internal campaign label", Trigger: testhelper.ExternalTrigger("signup"), Steps: testhelper.ExternalPathEdit(emailStepVia(inbox)),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	_, err = c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationId: created.Response.ID, IfMatch: created.ETag})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/publicName")

	params := externalapi.AutomationsUpdateParams{AutomationId: created.Response.ID, IfMatch: created.ETag}
	updated, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		PublicName: externalapi.NewOptNilName("  Welcome messages  "),
	}, params)
	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilName("Welcome messages"), updated.Response.PublicName)

	published, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationId: created.Response.ID, IfMatch: updated.ETag})
	require.NoError(t, err)
	require.False(t, published.Response.Live.Null)

	params.IfMatch = published.ETag
	renamed, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		PublicName: externalapi.NewOptNilName("Getting started"),
	}, params)
	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilName("Getting started"), renamed.Response.PublicName)
	assert.Equal(t, published.Response.Live.Value.Number, renamed.Response.Live.Value.Number)
	assert.True(t, renamed.Response.Draft.Null)

	params.IfMatch = renamed.ETag
	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		PublicName: externalapi.NewOptNilNameFromPtr(nil),
	}, params)
	refused = testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/publicName")
}

func TestExternalPublishingAnAutomationWithoutSendStepsAllowsAnUnsetPublicName(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish))

	// test writes: publish a non-sending Automation without a Public name, then set and clear its name
	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Apply a tag later", Trigger: testhelper.ExternalTrigger("signup"),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	published, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationId: created.Response.ID, IfMatch: created.ETag})
	require.NoError(t, err)
	assert.True(t, published.Response.PublicName.Null)

	params := externalapi.AutomationsUpdateParams{AutomationId: created.Response.ID, IfMatch: published.ETag}
	named, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		PublicName: externalapi.NewOptNilName("Welcome messages"),
	}, params)
	require.NoError(t, err)
	params.IfMatch = named.ETag
	cleared, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		PublicName: externalapi.NewOptNilNameFromPtr(nil),
	}, params)
	require.NoError(t, err)
	assert.True(t, cleared.Response.PublicName.Null)
	assert.True(t, cleared.Response.Draft.Null)
}
