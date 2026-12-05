package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixture automation AutomationWelcomeSeries is active with email, wait, email steps live and a
// draft that rewords the first email; AutomationTagOnEngagement carries apply_tag and remove_tag
// steps.
func TestExternalAutomationsRead(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	listed, err := c.AutomationsList(ctx, externalapi.AutomationsListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	kept, err := env.DB.Automation.Query().Where(automation.WorkspaceID(fixtures.AcmeID), automation.ArchivedAtIsNil()).
		Order(ent.Desc(automation.FieldID)).IDs(ctx)
	require.NoError(t, err)
	listedIDs := lo.Map(listed.Items, func(a externalapi.AutomationResource, _ int) int64 { return int64(a.ID) })
	assert.Equal(t, kept, listedIDs, "the kept Automations, newest first")
	last, err := c.AutomationsList(ctx, externalapi.AutomationsListParams{Page: externalapi.NewOptInt32(listed.TotalItems), PageSize: externalapi.NewOptInt32(1)})
	require.NoError(t, err)
	lastIDs := lo.Map(last.Items, func(a externalapi.AutomationResource, _ int) int64 { return int64(a.ID) })
	assert.Equal(t, []int64{lo.LastOrEmpty(kept)}, lastIDs, "the total counts every kept Automation: its last page of one holds the oldest")

	a, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{ID: entityIDString(fixtures.AutomationWelcomeSeriesID)})
	require.NoError(t, err)
	assert.Equal(t, "Welcome series", a.Name)
	assert.Equal(t, externalapi.AutomationStatusActive, a.Status)
	live, draft := a.Live.Value, a.Draft.Value
	liveTypes := stepTypes(live.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EmailStepAutomationStepSum, externalapi.WaitStepAutomationStepSum, externalapi.EmailStepAutomationStepSum}, liveTypes)
	assert.EqualValues(t, 1, live.Number)
	assert.Equal(t, "signup", live.Trigger.OneOf.EventTrigger.Action)
	assert.Equal(t, "Welcome to CodeBasics", live.Steps.Steps[0].OneOf.EmailStep.Subject)
	assert.EqualValues(t, 86400, live.Steps.Steps[1].OneOf.WaitStep.Seconds)
	assert.EqualValues(t, 2, draft.Number, "the draft is the version above live")
	assert.Equal(t, "Welcome aboard CodeBasics", draft.Steps.Steps[0].OneOf.EmailStep.Subject)

	tagged, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{ID: entityIDString(fixtures.AutomationTagOnEngagementID)})
	require.NoError(t, err)
	steps := tagged.Live.Value.Steps.Steps
	taggedTypes := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.ApplyTagStepAutomationStepSum, externalapi.RemoveTagStepAutomationStepSum}, taggedTypes)
	assert.Equal(t, "engaged", steps[0].OneOf.ApplyTagStep.Tag)

	_, err = c.AutomationsGet(ctx, externalapi.AutomationsGetParams{ID: 999999})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	denied := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err = denied.AutomationsList(ctx, externalapi.AutomationsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Created automations are always inactive, even for a token that may publish; steps
// are validated; update and delete are workspace-scoped.
func TestExternalAutomationsCreateUpdateDelete(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)

	a, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name:    "Tag newcomers",
		Trigger: testhelper.ExternalTrigger("newcomer"),
		Steps: testhelper.ExternalPathEdit(
			externalapi.ApplyTagStepInput{Tag: "newcomer"},
			externalapi.WaitStepInput{Seconds: 60},
		),
	})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationStatusInactive, a.Status)
	assert.True(t, a.Live.Null, "nothing is live until it is published")
	createdTypes := stepTypes(a.Draft.Value.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.ApplyTagStepAutomationStepSum, externalapi.WaitStepAutomationStepSum}, createdTypes)
	assert.Equal(t, "newcomer", a.Draft.Value.Steps.Steps[0].OneOf.ApplyTagStep.Tag)

	_, err = c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Bad", Trigger: testhelper.ExternalTrigger("x"),
		Steps: testhelper.ExternalPathEdit(externalapi.ApplyTagStepInput{Tag: "  "}),
	})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)

	updated, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(a.ID))),
		Name:  externalapi.NewOptName("Tag newcomers 2"),
		Steps: testhelper.ExternalPathEdit(externalapi.RemoveTagStepInput{Tag: "vip"}),
	}, externalapi.AutomationsUpdateParams{ID: a.ID})
	require.NoError(t, err)
	assert.Equal(t, "Tag newcomers 2", updated.Name)
	updatedTypes := stepTypes(updated.Draft.Value.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.RemoveTagStepAutomationStepSum}, updatedTypes)

	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(a.ID))),
		Steps: testhelper.ExternalPathEdit(externalapi.WaitStepInput{Seconds: -1}),
	}, externalapi.AutomationsUpdateParams{ID: a.ID})
	// A negative wait is out of the contract's bound, refused as the body is read.
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{ID: a.ID})
	require.NoError(t, err, "a never-published automation is archived")
	_, err = c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{ID: a.ID})
	require.NoError(t, err, "archiving it again changes nothing")

	readOnly := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	_, err = readOnly.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{Name: "x", Trigger: testhelper.ExternalTrigger("y")})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Publish needs automations:publish, which authoring scopes never imply (ADR 0016, ADR 0065).
// AutomationWinBack is inactive.
func TestExternalAutomationsPublishNeedsThePublishScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.AutomationWinBackID)

	authoring := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	_, err := authoring.AutomationsPublish(ctx, &externalapi.RevisionInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(id)))}, externalapi.AutomationsPublishParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	still, err := authoring.AutomationsGet(ctx, externalapi.AutomationsGetParams{ID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationStatusInactive, still.Status)

	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	on, err := c.AutomationsPublish(ctx, &externalapi.RevisionInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(id)))}, externalapi.AutomationsPublishParams{ID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationStatusActive, on.Status)
	read, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{ID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationStatusActive, read.Status)

	_, err = c.AutomationsPublish(ctx, &externalapi.RevisionInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(999999)))}, externalapi.AutomationsPublishParams{ID: 999999})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// Deactivate only stops new Enrollments, so it is authoring: automations:write is enough, and the
// publish scope alone is not. AutomationWelcomeSeries is active.
func TestExternalAutomationsDeactivateNeedsOnlyTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.AutomationWelcomeSeriesID)

	publisher := env.ExternalScoped(t, apitokens.ScopeAutomationsPublish)
	_, err := publisher.AutomationsDeactivate(ctx, externalapi.AutomationsDeactivateParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	authoring := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	off, err := authoring.AutomationsDeactivate(ctx, externalapi.AutomationsDeactivateParams{ID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationStatusInactive, off.Status)
}
