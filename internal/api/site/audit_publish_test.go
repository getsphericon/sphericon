package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// auditedEntries returns the Audit entries recorded for one target, in order.
func auditedEntries(t *testing.T, env *testhelper.TestEnv, targetType string, id int64) []*events.AuditEntry {
	t.Helper()
	return lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.TargetType == targetType && e.TargetID == testhelper.ID(id)
	})
}

// Publish and Deactivate of an Automation are Audited under their own actions, with the activity
// state they change (ADR 0022, ADR 0065, ADR 0100).

func TestSiteAutomationsPublishIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWinBackID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := john.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	entries := auditedEntries(t, env, "automation", fixtures.AutomationWinBackID)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.AutomationPublish}, actions)
	assert.Equal(t, events.Change("inactive", "active"), entries[0].Diff[automation.FieldActivityState])
}

func TestSiteAutomationsDeactivateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsDeactivateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}

	_, err := john.SiteAutomationsDeactivate(t.Context(), params)

	require.NoError(t, err)
	entries := auditedEntries(t, env, "automation", fixtures.AutomationWelcomeSeriesID)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.AutomationDeactivate}, actions)
	assert.Equal(t, events.Change("active", "inactive"), entries[0].Diff[automation.FieldActivityState])
}

// Revert, an edit that makes the next draft and Publish are Audited as the actions the owner sees
// (ADR 0022, ADR 0065): no column of the Automation says which version is live, so the action does.

func TestSiteAutomationsRevertIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsRevertParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}

	_, err := john.SiteAutomationsRevert(t.Context(), params)

	require.NoError(t, err)
	entries := auditedEntries(t, env, "automation", fixtures.AutomationWelcomeSeriesID)
	actions := auditActions(entries)
	assert.Equal(t, []auditaction.Action{auditaction.AutomationRevert}, actions)
}

// The draft goes live and the old live version is superseded.
func TestSiteAutomationsPublishOfTheNextDraftIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := john.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	entries := auditedEntries(t, env, "automation", fixtures.AutomationWelcomeSeriesID)
	actions := auditActions(entries)
	assert.Equal(t, []auditaction.Action{auditaction.AutomationPublish}, actions)
	draft, err := env.Unscoped.AutomationVersion.Get(t.Context(), fixtures.AutomationWelcomeSeriesDraftVersionID)
	require.NoError(t, err)
	assert.Equal(t, definitionstate.PublicationStateLive, draft.PublicationState)
	former, err := env.Unscoped.AutomationVersion.Get(t.Context(), fixtures.AutomationWelcomeSeriesVersionID)
	require.NoError(t, err)
	assert.Equal(t, definitionstate.PublicationStateSuperseded, former.PublicationState)
}

// An edit changes no column of the Automation, whether it rewrites the draft in place (the Welcome series) or
// makes the next one (the Course completion, all published). It is a change of the Automation by its actor all
// the same: the Audit log records it as an update with no field changed, the one trace of the edit (the version
// rows are not audited).
func TestSiteAutomationsUpdateOfTheDraftIsAudited(t *testing.T) {
	for name, automationID := range map[string]int64{
		"that exists": fixtures.AutomationWelcomeSeriesID, "that the edit makes": fixtures.AutomationCourseCompletionID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(automationID)}
			form := &siteapi.SiteUpdateAutomationInput{Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("signup_edited"))}

			_, err := john.SiteAutomationsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			entries := auditedEntries(t, env, "automation", automationID)
			actions := auditActions(entries)
			require.Equal(t, []auditaction.Action{auditaction.AutomationUpdate}, actions)
			assert.Empty(t, entries[0].Diff)
		})
	}
}

// Publish and Deactivate of a Rule are Audited under their own actions, with the activity state
// they change (ADR 0022, ADR 0065).

func TestSiteRulesPublishIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesPublishParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleInactiveID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := john.SiteRulesPublish(t.Context(), form, params)

	require.NoError(t, err)
	entries := auditedEntries(t, env, "rule", fixtures.RuleInactiveID)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.RulePublish}, actions)
	assert.Equal(t, events.Change("inactive", "active"), entries[0].Diff[automation.FieldActivityState])
}

func TestSiteRulesDeactivateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesDeactivateParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleTagClickedID)}

	_, err := john.SiteRulesDeactivate(t.Context(), params)

	require.NoError(t, err)
	entries := auditedEntries(t, env, "rule", fixtures.RuleTagClickedID)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.RuleDeactivate}, actions)
	assert.Equal(t, events.Change("active", "inactive"), entries[0].Diff[automation.FieldActivityState])
}
