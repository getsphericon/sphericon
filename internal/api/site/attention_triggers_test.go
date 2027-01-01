package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// quietImpact is a quiet Event source input and the Automations whose quiet Triggers it explains.
type quietImpact struct {
	InputID     string
	Automations []string
}

// quietReport is what a report says of inputs and Triggers that fell quiet: a Trigger no input explains is an
// item of its own.
type quietReport struct {
	inputs   []quietImpact
	triggers []string
}

// quietWorkspaces are the Workspaces whose Triggers stopped matching, each with what its report holds.
var quietWorkspaces = map[string]struct {
	workspaceID int64
	ownerEmail  string
	want        quietReport
}{
	// Both inputs of Hushed fed Segment onboarding, and one has been quiet for too long to be an item. The
	// matches of Just matched onboarding went on, though each was skipped.
	"no input explains a Trigger": {fixtures.HushedID, fixtures.HushedOwnerEmail, quietReport{
		inputs:   []quietImpact{{string(eid(fixtures.EventSourceHushedSegmentDefaultID)), []string{}}},
		triggers: []string{string(eid(fixtures.AutomationHushedQuietID)), string(eid(fixtures.AutomationHushedSegmentOnlyID)), string(eid(fixtures.AutomationHushedMixedID))},
	}},
	// A busy sibling fed nothing, so it takes nothing from what the quiet ones explain. A publication that kept
	// the Trigger keeps its history, and one that replaced it starts anew.
	"its quiet inputs explain a Trigger": {fixtures.MuffledID, fixtures.MuffledOwnerEmail, quietReport{
		inputs: []quietImpact{
			{string(eid(fixtures.EventSourceMuffledDefaultID)), []string{string(eid(fixtures.AutomationMuffledSegmentOnlyID))}},
			{string(eid(fixtures.EventSourceMuffledServerID)), []string{string(eid(fixtures.AutomationMuffledSegmentOnlyID))}},
		},
		triggers: []string{string(eid(fixtures.AutomationMuffledMixedID)), string(eid(fixtures.AutomationMuffledRepublishedID))},
	}},
	// An input that fed the Trigger delivers again with no match, so the other one explains it no more. The
	// Trigger beside it that had its next match is well.
	"an input it was fed by delivers again": {fixtures.StirredID, fixtures.StirredOwnerEmail, quietReport{
		inputs:   []quietImpact{{string(eid(fixtures.EventSourceStirredServerID)), []string{}}},
		triggers: []string{string(eid(fixtures.AutomationStirredWaitingID))},
	}},
}

func TestSiteAttentionReportsTheQuietTriggersNoInputExplains(t *testing.T) {
	for name, tc := range quietWorkspaces {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			owner := env.SiteActor(t, tc.ownerEmail)
			params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(tc.workspaceID)}

			report, err := owner.SiteAttentionGet(t.Context(), params)

			require.NoError(t, err)
			inputs := lo.FilterMap(report.Items, func(item siteapi.SiteAttentionItem, _ int) (quietImpact, bool) {
				source, _ := item.Subject.Value.OneOf.GetSiteAttentionEventSourceSubject()
				automations := lo.Map(item.AffectedAutomations, func(a siteapi.SiteAttentionAutomationSubject, _ int) string { return string(a.ID) })
				return quietImpact{string(source.InputID), automations}, item.Kind == siteapi.AttentionKindEventSourceQuiet
			})
			triggers := lo.Filter(report.Items, func(item siteapi.SiteAttentionItem, _ int) bool {
				return item.Kind == siteapi.AttentionKindAutomationTriggerQuiet
			})
			ids := lo.Map(triggers, func(item siteapi.SiteAttentionItem, _ int) string {
				automation, _ := item.Subject.Value.OneOf.GetSiteAttentionAutomationSubject()
				return string(automation.ID)
			})
			severities := lo.Uniq(lo.Map(triggers, func(item siteapi.SiteAttentionItem, _ int) siteapi.AttentionSeverity { return item.Severity }))
			assert.ElementsMatch(t, tc.want.inputs, inputs)
			assert.ElementsMatch(t, tc.want.triggers, ids)
			assert.Equal(t, []siteapi.AttentionSeverity{siteapi.AttentionSeverityDegraded}, severities)
		})
	}
}

func TestExternalAttentionReportsTheQuietTriggersNoInputExplains(t *testing.T) {
	for name, tc := range quietWorkspaces {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, tc.workspaceID, apitokens.ScopeAttentionRead))

			report, err := reader.AttentionGet(t.Context())

			require.NoError(t, err)
			inputs := lo.FilterMap(report.Items, func(item externalapi.AttentionItem, _ int) (quietImpact, bool) {
				source, _ := item.Object.Value.OneOf.GetAttentionEventSourceObject()
				automations := lo.Map(item.AffectedAutomations, func(a externalapi.AttentionAutomationObject, _ int) string { return string(a.ID) })
				return quietImpact{string(source.InputID), automations}, item.Kind == externalapi.AttentionKindEventSourceQuiet
			})
			triggers := lo.FilterMap(report.Items, func(item externalapi.AttentionItem, _ int) (string, bool) {
				automation, _ := item.Object.Value.OneOf.GetAttentionAutomationObject()
				return string(automation.ID), item.Kind == externalapi.AttentionKindAutomationTriggerQuiet
			})
			assert.ElementsMatch(t, tc.want.inputs, inputs)
			assert.ElementsMatch(t, tc.want.triggers, triggers)
		})
	}
}

// An explained Trigger is named on the input, so a Member sees which Automation waits for it.
func TestSiteAttentionNamesTheAutomationAQuietInputHolds(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	owner := env.SiteActor(t, fixtures.MuffledOwnerEmail)

	report, err := owner.SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.MuffledID)})

	require.NoError(t, err)
	names := lo.FlatMap(report.Items, func(item siteapi.SiteAttentionItem, _ int) []string {
		return lo.Map(item.AffectedAutomations, func(a siteapi.SiteAttentionAutomationSubject, _ int) string { return a.Name })
	})
	assert.Equal(t, []string{fixtures.AutomationMuffledSegmentOnlyName, fixtures.AutomationMuffledSegmentOnlyName}, names)
}

// The report counts a match whether it enrolled or not. This Contact enrolled once, as the Automation allows, so
// the Event is kept as a skipped entry of the live version, which ends the quiet.
func TestAMatchThatIsSkippedIsKeptForTheQuietReport(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	const match = `{"type":"track","event":"quiet_onboarding","userId":"quiet-trigger-contact","messageId":"quiet-trigger-recovery"}`

	answer := deliverToInput(t, env, "/sources/segment", hushedKey, match)

	require.Equal(t, http.StatusOK, answer.Code, answer.Body.String())
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	entry, err := env.Unscoped.AutomationSkippedEntry.Query().
		Where(automationskippedentry.AutomationID(fixtures.AutomationHushedQuietID), automationskippedentry.OccurredAtGTE(env.FixturesNow().Add(-time.Hour))).
		Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, automationstep.SkipOnce, entry.Reason)
	assert.NotNil(t, entry.SourceID)
	assert.Equal(t, new(int64(fixtures.AutomationHushedQuietID)), entry.TriggerVersionID)
	input, err := env.Unscoped.EventSourceInput.Get(t.Context(), fixtures.EventSourceHushedSegmentDefaultID)
	require.NoError(t, err)
	assert.WithinDuration(t, env.FixturesNow(), *input.LastDeliveredAt, time.Minute)
}
