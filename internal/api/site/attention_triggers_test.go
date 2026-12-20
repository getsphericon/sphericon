package site_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestQuietTriggerNeedsAttentionUntilTheNextMatchEvenWhenSkipped(t *testing.T) {
	env, _, _ := setupQuiet(t)
	c := env.SiteActor(t, fixtures.HushedOwnerEmail)
	const quietKind = siteapi.AttentionKindAutomationTriggerQuiet

	before, ok := testhelper.AttentionItemAbout(attentionOf(t, c, hushed()), quietKind, fixtures.AutomationHushedQuietID)
	require.True(t, ok)
	assert.Equal(t, siteapi.AttentionSeverityDegraded, before.Severity)

	const track = `{"type":"track","event":"quiet_onboarding","userId":"quiet-trigger-contact","messageId":%q}`
	// test writes: the next matching Event clears the warning even though the Contact enrolled once.
	postToSegment(t, env, track, "quiet-trigger-recovery", http.StatusOK)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	_, ok = testhelper.AttentionItemAbout(attentionOf(t, c, hushed()), quietKind, fixtures.AutomationHushedQuietID)
	assert.False(t, ok)
}

func TestQuietTriggerHistoryFollowsThePublishedMatcher(t *testing.T) {
	env, _, _ := setupQuiet(t)
	c := env.SiteActor(t, fixtures.HushedOwnerEmail)
	ctx := t.Context()
	const kind = siteapi.AttentionKindAutomationTriggerQuiet
	id := testhelper.EID[siteapi.EntityId](fixtures.AutomationHushedQuietID)
	visible := func() bool {
		t.Helper()
		_, ok := testhelper.AttentionItemAbout(attentionOf(t, c, hushed()), kind, fixtures.AutomationHushedQuietID)
		return ok
	}
	publish := func(action string) {
		t.Helper()
		// test writes: publish a version with the same or a replaced Trigger and read Needs attention.
		_, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
			Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger(action)),
			Steps:   testhelper.SitePathEdit(siteapi.WaitStepInput{Seconds: 60}),
		}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: hushed(), AutomationId: id})
		require.NoError(t, err)
		_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{
			Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(id))),
		}, siteapi.SiteAutomationsPublishParams{WorkspaceId: hushed(), AutomationId: id})
		require.NoError(t, err)
	}

	require.True(t, visible())
	publish("quiet_onboarding")
	assert.True(t, visible())
	publish("replacement_onboarding")
	assert.False(t, visible())
}

func TestQuietInputsReportOnlyTheAutomationsTheyExplain(t *testing.T) {
	env, clock, _ := setupQuiet(t)
	clock.Advance(-48 * time.Hour)
	c := env.SiteActor(t, fixtures.HushedOwnerEmail)
	bearer := env.ScopedBearerFor(t, fixtures.HushedID, apitokens.ScopeAttentionRead)
	external := env.ExternalWithToken(t, bearer)

	const mobileKey = "omes_hushedmobile_hushed-mobile-test-secret-00000000000000"
	// test writes: a delivery from an unrelated sibling leaves grouping intact.
	postEventSourceInput(t, env, mobileKey, fmt.Sprintf(trackCall, "mobile-busy"), http.StatusOK)
	assertQuietTriggerReports(t, c, external, map[int64][]int64{
		fixtures.EventSourceHushedSegmentDefaultID: {fixtures.AutomationHushedSegmentOnlyID},
		fixtures.EventSourceHushedSegmentServerID:  {fixtures.AutomationHushedSegmentOnlyID},
	}, fixtures.AutomationHushedQuietID, fixtures.AutomationHushedMixedID)

	// test writes: a contributing input resumes without matching and no longer explains the warning.
	postToSegment(t, env, trackCall, "contributing-input-resumes", http.StatusOK)
	assertQuietTriggerReports(t, c, external, map[int64][]int64{
		fixtures.EventSourceHushedSegmentServerID: {},
	}, fixtures.AutomationHushedQuietID, fixtures.AutomationHushedMixedID, fixtures.AutomationHushedSegmentOnlyID)

	const match = `{"type":"track","event":"source_onboarding","userId":"quiet-trigger-contact","messageId":%q}`
	// test writes: the next match clears the Trigger warnings.
	postToSegment(t, env, match, "onboarding-resumes", http.StatusOK)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	assertQuietTriggerReports(t, c, external, map[int64][]int64{
		fixtures.EventSourceHushedSegmentServerID: {},
	}, fixtures.AutomationHushedQuietID)
}

func assertQuietTriggerReports(t *testing.T, c *siteapi.Client, external *externalapi.Client, affected map[int64][]int64, separate ...int64) {
	t.Helper()
	type inputImpact struct {
		InputID     string
		Automations []string
	}
	siteItems := attentionOf(t, c, hushed())
	siteSources := lo.FilterMap(siteItems, func(item siteapi.SiteAttentionItem, _ int) (siteapi.SiteAttentionItem, bool) {
		return item, item.Kind == siteapi.AttentionKindEventSourceQuiet
	})
	gotSite := lo.Map(siteSources, func(item siteapi.SiteAttentionItem, _ int) inputImpact {
		source, ok := item.Subject.Value.OneOf.GetSiteAttentionEventSourceSubject()
		assert.True(t, ok)
		automations := lo.Map(item.AffectedAutomations, func(a siteapi.SiteAttentionAutomationSubject, _ int) string {
			assert.Equal(t, fixtures.AutomationHushedSegmentOnlyName, a.Name)
			return string(a.ID)
		})
		return inputImpact{InputID: string(source.InputId), Automations: automations}
	})
	siteSeparate := lo.FilterMap(siteItems, func(item siteapi.SiteAttentionItem, _ int) (string, bool) {
		automation, ok := item.Subject.Value.OneOf.GetSiteAttentionAutomationSubject()
		return string(automation.ID), ok && item.Kind == siteapi.AttentionKindAutomationTriggerQuiet
	})

	report, err := external.AttentionGet(t.Context())
	require.NoError(t, err)
	externalSources := lo.FilterMap(report.Items, func(item externalapi.AttentionItem, _ int) (externalapi.AttentionItem, bool) {
		return item, item.Kind == externalapi.AttentionKindEventSourceQuiet
	})
	gotExternal := lo.Map(externalSources, func(item externalapi.AttentionItem, _ int) inputImpact {
		source, ok := item.Object.Value.OneOf.GetAttentionEventSourceObject()
		assert.True(t, ok)
		automations := lo.Map(item.AffectedAutomations, func(a externalapi.AttentionAutomationObject, _ int) string {
			return string(a.ID)
		})
		return inputImpact{InputID: string(source.InputId), Automations: automations}
	})
	externalSeparate := lo.FilterMap(report.Items, func(item externalapi.AttentionItem, _ int) (string, bool) {
		automation, ok := item.Object.Value.OneOf.GetAttentionAutomationObject()
		return string(automation.ID), ok && item.Kind == externalapi.AttentionKindAutomationTriggerQuiet
	})
	encodeID := func(id int64, _ int) string { return testhelper.EID[string](id) }
	wantAffected := lo.MapToSlice(affected, func(id int64, automations []int64) inputImpact {
		return inputImpact{InputID: testhelper.EID[string](id), Automations: lo.Map(automations, encodeID)}
	})
	assert.ElementsMatch(t, wantAffected, gotSite)
	assert.ElementsMatch(t, wantAffected, gotExternal)
	assert.ElementsMatch(t, lo.Map(separate, encodeID), siteSeparate)
	assert.ElementsMatch(t, lo.Map(separate, encodeID), externalSeparate)
}
