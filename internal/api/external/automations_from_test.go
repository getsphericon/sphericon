package external_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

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

	_, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationLapsedWinBackID), IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, fixtures.AutomationLapsedWinBackID))})

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, externalapi.ProblemCodeUnverifiedFrom, refused.Code)
	assert.Contains(t, refused.Detail.Value, fixtures.IntegrationLapsedDefaultName)
	assert.Contains(t, refused.Detail.Value, "hello@"+fixtures.SendingDomainLapsedDomain)
	stored := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationLapsedWinBackID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}

// A send step through a verified Sending domain is published.
func TestExternalPublishingAnAutomationIsAcceptedThroughAVerifiedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationWinBackID), IfMatch: testhelper.ETag(1)}

	published, err := c.AutomationsPublish(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateActive, published.Response.ActivityState)
}

// A Test inbox keeps its messages inside, so its From is never refused, even with no verified
// Sending domain at all: Globex has none, and keeps a Test inbox.
func TestExternalPublishingAnAutomationIsAcceptedThroughTheTestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish))
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationInboxDraftID), IfMatch: testhelper.ETag(1)}

	published, err := c.AutomationsPublish(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateActive, published.Response.ActivityState)
}

func TestExternalPublishingAnAutomationWithANameOnlyItsWorkspaceSeesIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationUnnamedForRecipientsID), IfMatch: testhelper.ETag(1)}

	_, err := c.AutomationsPublish(t.Context(), params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/publicName")
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationUnnamedForRecipientsID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}

func TestExternalAutomationPublicNameIsSavedTrimmed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.UpdateAutomationInput{PublicName: externalapi.NewOptNilName("  Welcome messages  ")}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationUnnamedForRecipientsID), IfMatch: testhelper.ETag(1)}

	updated, err := c.AutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilName("Welcome messages"), updated.Response.PublicName)
	assertStoredAutomation(t, env, &updated.Response, "Internal campaign label")
}

// The Public name belongs to the Automation, not to a version: renaming a published one writes no
// draft and keeps the live version.
func TestExternalPublishedAutomationPublicNameChangesWithoutADraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.UpdateAutomationInput{PublicName: externalapi.NewOptNilName("Getting started")}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationJobsGreetingID), IfMatch: testhelper.ETag(1)}

	renamed, err := c.AutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilName("Getting started"), renamed.Response.PublicName)
	assert.Equal(t, int32(1), renamed.Response.Live.Value.Number)
	assert.True(t, renamed.Response.Draft.Null)
	assertStoredAutomation(t, env, &renamed.Response, fixtures.AutomationJobsGreetingName)
}

func TestExternalPublishedSendingAutomationKeepsAPublicName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.UpdateAutomationInput{PublicName: externalapi.NewOptNilNameFromPtr(nil)}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationJobsGreetingID), IfMatch: testhelper.ETag(1)}
	before := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationJobsGreetingID)

	_, err := c.AutomationsUpdate(t.Context(), form, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/publicName")
	after := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationJobsGreetingID)
	assert.Equal(t, before.PublicName, after.PublicName)
}

func TestExternalPublishingAnAutomationWithoutSendStepsAllowsAnUnsetPublicName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationSealedDraftID), IfMatch: testhelper.ETag(1)}

	published, err := c.AutomationsPublish(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, published.Response.PublicName.Null)
}

// A published Automation that sends nothing may clear its Public name, and the change writes no
// draft. The Jobs system tag one holds a name.
func TestExternalPublishedAutomationWithoutSendStepsClearsItsPublicName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.UpdateAutomationInput{PublicName: externalapi.NewOptNilNameFromPtr(nil)}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationJobsSystemTagID), IfMatch: testhelper.ETag(1)}

	cleared, err := c.AutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, cleared.Response.PublicName.Null)
	assert.True(t, cleared.Response.Draft.Null)
}
