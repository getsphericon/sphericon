package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// cannotSend is the Workspace's active Automations that cannot send, by id, with what holds each.
func cannotSend(t *testing.T, env *testhelper.TestEnv, workspaceID int64) map[int64]holdreason.Reason {
	t.Helper()
	s := scoped.New(env.DB, workspaceID)
	ws, err := s.Workspace(t.Context())
	require.NoError(t, err)
	unsendable, err := testhelper.Module[*automations.Module](env).CannotSend(t.Context(), s, ws)
	require.NoError(t, err)
	return lo.SliceToMap(unsendable, func(u automations.Unsendable) (int64, holdreason.Reason) { return u.Automation.ID, u.Hold })
}

// Fixtures: Lapsed's default sender sends from hello@codebasics.dev, whose Sending domain lost its
// verification; both its active Automations send an email through it.
func TestAnActiveAutomationWhoseFromDomainIsNotVerifiedCannotSend(t *testing.T) {
	env := testhelper.Setup(t)

	held := cannotSend(t, env, fixtures.LapsedID)

	assert.Equal(t, holdreason.UnverifiedDomain, held[fixtures.AutomationLapsedActiveID])
	assert.Equal(t, holdreason.UnverifiedDomain, held[fixtures.AutomationLapsedActiveSecondID], "every Automation that cannot send is one of its own")
}

func TestAnActiveAutomationWhoseProviderStoppedTheAccountCannotSend(t *testing.T) {
	env := testhelper.Setup(t)

	held := cannotSend(t, env, fixtures.MeridianID)

	assert.Equal(t, holdreason.ProviderStopped, held[fixtures.AutomationMeridianStoppedID])
}

// Fixtures: the provider stopped the Integration each of Meridian's Automations below sends through,
// so each Automation left out is left out for what it is.
func TestOnlyAnActiveAutomationThatSendsEmailInAWorkspaceThatSendsCannotSend(t *testing.T) {
	env := testhelper.Setup(t)

	held := cannotSend(t, env, fixtures.MeridianID)

	assert.NotContains(t, held, int64(fixtures.AutomationMeridianInactiveID), "a paused Automation sends nothing")
	assert.NotContains(t, held, int64(fixtures.AutomationMeridianArchivedID), "an archived Automation sends nothing")
	assert.NotContains(t, held, int64(fixtures.AutomationMeridianNoEmailID), "an Automation with no email step sends through no Integration")
	assert.Contains(t, held, int64(fixtures.AutomationMeridianStoppedID), "an active one with an email step cannot send")
}

// Fixtures: Meridian's draft-only Automation has a live version with a wait step and a draft with an
// email step through an Integration its provider stopped.
func TestAnEmailStepOnlyInTheDraftDoesNotKeepAnAutomationFromSending(t *testing.T) {
	env := testhelper.Setup(t)

	held := cannotSend(t, env, fixtures.MeridianID)

	assert.NotContains(t, held, int64(fixtures.AutomationMeridianDraftOnlyID), "a draft sends nothing until it is published")
}

// Fixtures: Silenced is suspended and its provider stopped the Integration its Automation sends through,
// so the suspension is what leaves every Automation out: a Workspace-level hold is no hold of an Automation's own source.
func TestNoAutomationOfASuspendedWorkspaceCannotSendForItsOwnSource(t *testing.T) {
	env := testhelper.Setup(t)

	held := cannotSend(t, env, fixtures.SilencedID)

	assert.Empty(t, held)
}

// failedRuns is the failed runs of the Workspace's kept Automations since the moment, by Automation
// id.
func failedRuns(t *testing.T, env *testhelper.TestEnv, workspaceID int64, since time.Time) map[int64]automations.FailedRuns {
	t.Helper()
	failed, err := testhelper.Module[*automations.Module](env).FailedRunsSince(t.Context(), scoped.New(env.DB, workspaceID), since)
	require.NoError(t, err)
	return lo.KeyBy(failed, func(f automations.FailedRuns) int64 { return f.Automation.ID })
}

// Fixtures: two Enrollments of Meridian's welcome failed within the last hours, a third eight days
// ago; an Enrollment of its archived Automation failed within the last hour.
func TestTheFailedRunsOfAKeptAutomationAreCountedFromTheMomentAsked(t *testing.T) {
	env := testhelper.Setup(t)

	week := failedRuns(t, env, fixtures.MeridianID, time.Now().AddDate(0, 0, -7))
	longer := failedRuns(t, env, fixtures.MeridianID, time.Now().AddDate(0, 0, -9))

	require.Contains(t, week, int64(fixtures.AutomationMeridianWelcomeID))
	assert.Equal(t, 2, week[fixtures.AutomationMeridianWelcomeID].Count, "the run of eight days ago is before the week")
	assert.Equal(t, 3, longer[fixtures.AutomationMeridianWelcomeID].Count)
	assert.Equal(t, fixtures.AutomationMeridianWelcomeName, week[fixtures.AutomationMeridianWelcomeID].Automation.Name)
	assert.NotContains(t, week, int64(fixtures.AutomationMeridianArchivedID), "an archived Automation asks for no attention")
}

// The list reads the hold of a row as Needs attention does: the reason CannotSend gives.
func TestListGivesTheHoldCannotSendGives(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.LapsedID)

	page, err := testhelper.Module[*automations.Module](env).List(t.Context(), s, pagination.Params{Page: 1, PageSize: 100}, automations.ListFilter{})

	require.NoError(t, err)
	whole := cannotSend(t, env, fixtures.LapsedID)
	got := lo.FilterMap(page.Items, func(l automations.Listed, _ int) (lo.Entry[int64, holdreason.Reason], bool) {
		return lo.Entry[int64, holdreason.Reason]{Key: l.Automation.ID, Value: lo.FromPtr(l.Hold)}, l.Hold != nil
	})
	assert.Equal(t, whole, lo.FromEntries(got))
}
