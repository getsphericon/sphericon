package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// auditedStates returns the actions and activity state changes the Audit log recorded for one
// target, in order.
func auditedStates(t *testing.T, env *testhelper.TestEnv, targetType string, id int64) []any {
	t.Helper()
	return lo.Map(auditedEntries(t, env, targetType, id), func(e *events.AuditEntry, _ int) any {
		return []any{string(e.Action), e.Diff[automation.FieldActivityState]}
	})
}

// auditedEntries returns the Audit entries recorded for one target, in order.
func auditedEntries(t *testing.T, env *testhelper.TestEnv, targetType string, id int64) []*events.AuditEntry {
	t.Helper()
	return lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.TargetType == targetType && e.TargetID == testhelper.ID(id)
	})
}

// Publish and Deactivate of an Automation are Audited under their own actions, with the activity
// state they change (ADR 0022, ADR 0065, ADR 0100).
func TestSiteAutomationPublishAndDeactivateAreAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: idStr(fixtures.AutomationWinBackID)}

	_, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(params.AutomationID)))}, params)
	require.NoError(t, err)
	_, err = c.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams(params))
	require.NoError(t, err)

	got := auditedStates(t, env, "automation", fixtures.AutomationWinBackID)
	assert.Equal(t, []any{
		[]any{"automation.publish", events.Change("inactive", "active")},
		[]any{"automation.deactivate", events.Change("active", "inactive")},
	}, got)
}

// Revert, an edit that makes the next draft and Publish are Audited as the actions the owner sees
// (ADR 0022, ADR 0065): no column of the Automation says which version is live, so the action does.
// The draft went live and the old live version was superseded.
func TestSiteAutomationPublishAndRevertAreAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsRevertParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: idStr(fixtures.AutomationWelcomeSeriesID)}

	_, err := c.SiteAutomationsRevert(ctx, params)
	require.NoError(t, err)
	edited, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("signup_edited"))},
		siteapi.SiteAutomationsUpdateParams(params))
	require.NoError(t, err)
	draft := edited.Draft.Value
	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(siteapi.SiteAutomationsPublishParams(params).AutomationID)))}, siteapi.SiteAutomationsPublishParams(params))
	require.NoError(t, err)

	got := lo.Map(auditedEntries(t, env, "automation", fixtures.AutomationWelcomeSeriesID), func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	assert.Equal(t, []auditaction.Action{"automation.revert", "automation.update", "automation.publish"}, got, "Revert, the next draft, Publish")
	newID := versionIDOf(t, env, fixtures.AutomationWelcomeSeriesID, int(draft.Number))
	assert.Equal(t, definitionstate.PublicationStateLive, env.Unscoped.AutomationVersion.GetX(ctx, newID).PublicationState)
	assert.Equal(t, definitionstate.PublicationStateSuperseded, env.Unscoped.AutomationVersion.GetX(ctx, fixtures.AutomationWelcomeSeriesVersionID).PublicationState)
}

// An edit of an existing draft rewrites the draft in place and changes no column of the
// Automation, yet it is a change of the Automation by its actor: the Audit log records it as an
// update with no field changed, the one trace of the edit (the version rows are not audited).
func TestSiteAutomationDraftEditIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: idStr(fixtures.AutomationWelcomeSeriesID)}

	_, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("signup_edited"))}, params)
	require.NoError(t, err)

	got := lo.Map(auditedEntries(t, env, "automation", fixtures.AutomationWelcomeSeriesID), func(e *events.AuditEntry, _ int) any { return []any{string(e.Action), len(e.Diff)} })
	assert.Equal(t, []any{[]any{"automation.update", 0}}, got)
}

// versionIDOf is the id of the Automation's version with that number.
func versionIDOf(t *testing.T, env *testhelper.TestEnv, automationID int64, number int) int64 {
	t.Helper()
	id, err := env.Unscoped.AutomationVersion.Query().
		Where(automationversion.AutomationID(automationID), automationversion.Version(number)).
		OnlyID(t.Context())
	require.NoError(t, err)
	return id
}

// Publish and Deactivate of a Rule are Audited under their own actions, with the activity state
// they change (ADR 0022, ADR 0065).
func TestSiteRulePublishAndDeactivateAreAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: idStr(fixtures.RuleInactiveID)}

	_, err := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.RuleRevision(ctx, t, testhelper.Key(params.RuleID)))}, params)
	require.NoError(t, err)
	_, err = c.SiteRulesDeactivate(ctx, siteapi.SiteRulesDeactivateParams(params))
	require.NoError(t, err)

	got := auditedStates(t, env, "rule", fixtures.RuleInactiveID)
	assert.Equal(t, []any{
		[]any{"rule.publish", events.Change("inactive", "active")},
		[]any{"rule.deactivate", events.Change("active", "inactive")},
	}, got)
}
