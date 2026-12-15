package site_test

import (
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The Split report's goal rate (ADR 0192): Acme's shoppers are enrolled by an Event and sent down a
// path by the hash, the module clock moves on, the goal Event arrives on its own, and the Owner reads
// the report on /site.

// holdouts is a Split of the given paths, each sending nothing, whose goal is the plain Event
// boughtAction.
func holdouts(paths ...pathSpec) splitSpec {
	return splitSpec{paths: paths, goal: boughtAction}
}

// Only an Enrollment that left the Split at least the Conversion window ago is counted, and it is
// converted when its Contact recorded the goal Event within the window after leaving, whatever its
// Enrollment did afterwards: it had completed. A goal Event after the window and one of an Enrollment
// not yet counted do not convert, and a send that was Skipped (the shopper left only a phone number)
// keeps the Enrollment on its path. With three Enrollments or fewer the comparison is collecting.
func TestAPathCountsEnrollmentsPastTheWindowAndConvertsThemWithinIt(t *testing.T) {
	spec := twoEmails
	spec.goal = boughtAction
	w := newAcmeSplitOf(t, spec)
	byPath, texters := w.shoppersByPath(t, 60), w.phoneOnly(t, 12)
	control, variant, texter := byPath[0][:4], byPath[1][:4], texters[1][0]
	w.reach(t, slices.Concat(control[:3], variant[:3]))
	w.reachByPhone(t, []string{texter})
	w.clock.Advance(oneDay)
	w.achieve(t, []string{control[0], variant[0], variant[1]})
	w.clock.Advance(2 * oneDay)
	w.reach(t, []string{control[3], variant[3]})
	w.achieve(t, []string{control[3], variant[3]})
	w.clock.Advance(5 * oneDay)
	w.achieve(t, []string{control[1]})

	got := w.report(t)

	assert.EqualValues(t, 7, got.ConversionWindowDays)
	assert.Equal(t, siteapi.AutomationSplitPathFigures{PathId: pathOf(controlPath, got).PathId, Enrollments: 4, Counted: 3, Conversions: siteapi.NewOptInt32(1)},
		pathOf(controlPath, got), "the fourth Enrollment is five days old; the second shopper bought on the eighth day")
	assert.Equal(t, siteapi.AutomationSplitPathFigures{PathId: pathOf(variantPath, got).PathId, Enrollments: 5, Counted: 4, Conversions: siteapi.NewOptInt32(2)},
		pathOf(variantPath, got), "the shopper with no email stays on the path, converting nobody")
	goal := comparisonOf(siteapi.ComparedFigureGoalRate, got)
	assert.Equal(t, siteapi.ComparisonStatusCollecting, goal.Status)
	assert.Equal(t, siteapi.OptComparisonDirection{}, goal.Direction)
	assert.EqualValues(t, 3, goal.Control.Count)
	assert.EqualValues(t, 4, goal.Path.Count)
	assert.InDelta(t, 0.5-1.0/3, goal.Difference, 1e-9, "the estimate is given while collecting")
}

// Past 100 counted Enrollments and 10 conversions a path, each path is compared with the first at
// 5% over the two comparisons: 25 of 110 against 60 of 110 is significant and better, 25 against 26
// is not significant.
func TestAPathPastTheMinimumsIsComparedWithTheControlOnTheGoalRate(t *testing.T) {
	w := newAcmeSplitOf(t, holdouts(pathSpec{controlPath, 34, ""}, pathSpec{variantPath, 33, ""}, pathSpec{thirdPath, 33, ""}))
	byPath := w.shoppersByPath(t, 500)
	control, variant, third := byPath[0][:110], byPath[1][:110], byPath[2][:110]
	w.reach(t, slices.Concat(control, variant, third))
	w.clock.Advance(oneDay)
	w.achieve(t, slices.Concat(control[:25], variant[:60], third[:26]))
	w.clock.Advance(7 * oneDay)

	got := w.report(t)

	assert.Equal(t, []int32{110, 110, 110}, lo.Map(got.Paths, func(p siteapi.AutomationSplitPathFigures, _ int) int32 { return p.Counted }))
	better, same := comparisonFor(variantPath, got), comparisonFor(thirdPath, got)
	assert.Equal(t, siteapi.ComparisonStatusSignificant, better.Status)
	assert.Equal(t, siteapi.NewOptComparisonDirection(siteapi.ComparisonDirectionBetter), better.Direction)
	assert.EqualValues(t, 25, better.Control.Successes)
	assert.EqualValues(t, 60, better.Path.Successes)
	assert.InDelta(t, 0.3182, better.Difference, 1e-4)
	assert.InDelta(t, 0.0611, better.Lower.Value, 1e-4, "read at 2.5%, the 5% over two comparisons")
	assert.InDelta(t, 0.5753, better.Upper.Value, 1e-4)
	assert.Equal(t, siteapi.ComparisonStatusNotSignificant, same.Status)
	assert.Equal(t, siteapi.OptComparisonDirection{}, same.Direction)
	assert.InDelta(t, 0.0091, same.Difference, 1e-4)
	assert.InDelta(t, -0.2276, same.Lower.Value, 1e-4)
	assert.InDelta(t, 0.2458, same.Upper.Value, 1e-4)
}

// The report reads the live version by default and an earlier one on request; a version published
// again starts at zero, though the Split did not change.
func TestTheSplitIsReadPerVersionAndANewVersionStartsAtZero(t *testing.T) {
	w := newAcmeSplitOf(t, holdouts(pathSpec{controlPath, 50, ""}, pathSpec{variantPath, 50, ""}))
	byPath := w.shoppersByPath(t, 20)
	w.reach(t, slices.Concat(byPath[0][:2], byPath[1][:2]))
	w.clock.Advance(8 * oneDay)
	first := w.report(t)
	// test writes: the Owner publishing the Automation again, its Split unchanged but for the Event that enrolls, is the new version whose figures start again
	_, err := w.owner.SiteAutomationsUpdate(t.Context(), &siteapi.SiteUpdateAutomationInput{Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("cart_abandoned"))},
		siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: w.id})
	require.NoError(t, err)
	w.publish(t)

	live := w.report(t)
	earlier := w.reportOf(t, new(first.Version))

	assert.Equal(t, first.Version+1, live.Version)
	assert.Equal(t, siteapi.AutomationSplitPathFigures{PathId: pathOf(controlPath, live).PathId, Conversions: siteapi.NewOptInt32(0)}, pathOf(controlPath, live))
	require.NotEmpty(t, earlier.Splits)
	assert.Equal(t, first.Version, earlier.Splits[0].Version)
	assert.EqualValues(t, 2, pathOf(controlPath, earlier.Splits[0]).Enrollments)
	assert.EqualValues(t, 2, pathOf(variantPath, earlier.Splits[0]).Enrollments)
}

// An Automation with no goal lists the goal rate absent, with its reason, and has no conversions.
func TestASplitOfAnAutomationWithNoGoalHasNoGoalRate(t *testing.T) {
	w := newAcmeSplitOf(t, splitSpec{paths: []pathSpec{{controlPath, 50, ""}, {variantPath, 50, ""}}})
	w.reach(t, w.shoppersByPath(t, 10)[0][:2])
	w.clock.Advance(8 * oneDay)

	got := w.report(t)

	assert.Contains(t, got.Absent, siteapi.AbsentFigure{Figure: siteapi.ComparedFigureGoalRate, Reason: siteapi.AbsentFigureReasonNoGoal})
	assert.Empty(t, got.Comparisons)
	assert.False(t, pathOf(controlPath, got).Conversions.Set)
}

// An Event loaded as history converts nobody, though dated inside the window; the same Event arriving
// live does.
func TestLoadedHistoryConvertsNobody(t *testing.T) {
	w := newAcmeSplitOf(t, holdouts(pathSpec{controlPath, 50, ""}, pathSpec{variantPath, 50, ""}))
	byPath := w.shoppersByPath(t, 20)
	control := byPath[0][:2]
	w.reach(t, control)
	w.clock.Advance(2 * oneDay)
	w.achieveFromHistory(t, control[:1], w.clock.Now().Add(-oneDay))
	w.achieve(t, control[1:])
	w.clock.Advance(6 * oneDay)

	got := w.report(t)

	assert.Equal(t, siteapi.AutomationSplitPathFigures{PathId: pathOf(controlPath, got).PathId, Enrollments: 2, Counted: 2, Conversions: siteapi.NewOptInt32(1)}, pathOf(controlPath, got))
}

// An Enrollment that exited (the Contact unsubscribed from the Automation while it waited after the
// Split) still converts on a goal Event within the window after it left the Split.
func TestAnExitedEnrollmentConvertsOnAGoalEventWithinTheWindow(t *testing.T) {
	spec := holdouts(pathSpec{controlPath, 50, ""}, pathSpec{variantPath, 50, ""})
	spec.wait = true
	w := newAcmeSplitOf(t, spec)
	control := w.shoppersByPath(t, 20)[0][:2]
	shop := w.env.ExternalWithToken(t, w.env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeEventsWrite))
	in := &externalapi.RecordEventsInput{}
	for _, email := range control {
		in.Events = append(in.Events, externalapi.EventInput{SubjectId: "shopper-" + email, Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), Action: "cart_left"})
	}
	// test writes: the Event enrolls them; only the Split's step is run, so each stands on the Wait
	require.NoError(t, testhelper.RecordEvents(t.Context(), shop, in))
	w.env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	w.env.RunNextStep(t, w.env.Steps())
	w.env.RunNextStep(t, w.env.Steps())
	w.clock.Advance(oneDay)
	for _, email := range control {
		c := w.env.Unscoped.Contact.Query().Where(contact.Email(emailaddress.Address(email))).OnlyX(t.Context())
		// test writes: the unsubscribe from the Automation is what exits the Enrollment
		exited, err := w.env.ExitEnrollment(t.Context(), w.env.DB.Scoped(fixtures.AcmeID), testhelper.Key(w.id), c.ID)
		require.NoError(t, err)
		require.True(t, exited)
	}
	w.achieve(t, control[:1])
	w.clock.Advance(7 * oneDay)

	got := w.report(t)

	assert.Equal(t, siteapi.AutomationSplitPathFigures{PathId: pathOf(controlPath, got).PathId, Enrollments: 2, Counted: 2, Conversions: siteapi.NewOptInt32(1)}, pathOf(controlPath, got))
}
