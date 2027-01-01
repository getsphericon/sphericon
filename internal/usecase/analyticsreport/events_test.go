package analyticsreport_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func eventActions(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period) []analyticsreport.EventAction {
	t.Helper()
	report, err := newReport(env, env.FixturesNow).Events(t.Context(), scoped.New(env.DB, ws), p)
	require.NoError(t, err)
	return report.Actions
}

func actionRow(t *testing.T, rows []analyticsreport.EventAction, action string) analyticsreport.EventAction {
	t.Helper()
	row, ok := lo.Find(rows, func(r analyticsreport.EventAction) bool { return r.Action == action })
	require.True(t, ok, action)
	return row
}

func actionNames(rows []analyticsreport.EventAction) []string {
	return lo.Map(rows, func(r analyticsreport.EventAction, _ int) string { return r.Action })
}

// Fixtures (events.yml, Eventide): report_view has four Events of two Contacts and an anonymous
// visitor, so the anonymous one counts as an occurrence and not as a Contact.
func TestEventsReportCountsOccurrencesAndDistinctContactsPerAction(t *testing.T) {
	env := testhelper.Setup(t)
	rows := eventActions(t, env, fixtures.EventideID, reportday.Last(7))

	view := actionRow(t, rows, "report_view")
	assert.Equal(t, 4, view.Count)
	assert.Equal(t, 2, view.Contacts)
}

func TestEventsReportLastOccurrenceIsTheNewestOccurredAt(t *testing.T) {
	env := testhelper.Setup(t)
	rows := eventActions(t, env, fixtures.EventideID, reportday.Last(7))

	newest := env.Unscoped.Event.GetX(t.Context(), fixtures.EventEventideReportViewNewestID)
	view := actionRow(t, rows, "report_view")
	assert.True(t, newest.OccurredAt.Equal(view.LastAt), "last %s, newest %s", view.LastAt, newest.OccurredAt)
}

func TestEventsReportFollowsWhenItHappenedNotWhenItWasRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	week := actionNames(eventActions(t, env, fixtures.EventideID, reportday.Last(7)))
	month := actionNames(eventActions(t, env, fixtures.EventideID, reportday.Last(30)))
	quarter := actionNames(eventActions(t, env, fixtures.EventideID, reportday.Last(90)))

	assert.NotContains(t, week, "report_backfill")
	assert.Contains(t, month, "report_backfill")
	assert.NotContains(t, month, "report_old")
	assert.Contains(t, quarter, "report_old")
}

func TestEventsReportListsReservedActionsAndLeavesMachineOpensOut(t *testing.T) {
	env := testhelper.Setup(t)
	rows := eventActions(t, env, fixtures.EventideID, reportday.Last(7))

	opened := actionRow(t, rows, systemevent.EmailOpened)
	// Three human opens of one Contact; Emma's machine open is left out.
	assert.Equal(t, 3, opened.Count)
	assert.Equal(t, 1, opened.Contacts)
	sent := actionRow(t, rows, systemevent.MessageSent)
	assert.Equal(t, 1, sent.Count)
}

func TestEventsReportIsOrderedByCountThenAction(t *testing.T) {
	env := testhelper.Setup(t)
	rows := eventActions(t, env, fixtures.EventideID, reportday.Last(90))

	counts := lo.Map(rows, func(r analyticsreport.EventAction, _ int) int { return r.Count })
	assert.IsNonIncreasing(t, counts)
	// Four human clicks and four report views tie, so the action orders them.
	tied := actionNames(lo.Filter(rows, func(r analyticsreport.EventAction, _ int) bool { return r.Count == 4 }))
	assert.Equal(t, []string{systemevent.MessageClicked, fixtures.EventEventideReportViewNewestAction}, tied)
}

func TestEventsReportStaysInItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	rows := eventActions(t, env, fixtures.AcmeID, reportday.Last(90))

	assert.NotContains(t, actionNames(rows), "globex_only")
}
