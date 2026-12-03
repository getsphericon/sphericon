package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/providers"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// cannotSend is the Workspace's active Automations that cannot send, by id, with what holds each.
func cannotSend(t *testing.T, env *testhelper.TestEnv, workspaceID int64) map[int64]holdreason.Reason {
	t.Helper()
	s := env.DB.Scoped(workspaceID)
	ws, err := s.Workspace(t.Context())
	require.NoError(t, err)
	unsendable, err := testhelper.Module[*automations.Module](env).CannotSend(t.Context(), s, ws)
	require.NoError(t, err)
	return lo.SliceToMap(unsendable, func(u automations.Unsendable) (int64, holdreason.Reason) { return u.Automation.ID, u.Hold })
}

// Fixtures: the Workspace default's sender sends from hello@codebasics.dev.
func TestAnActiveAutomationWhoseFromDomainIsNotVerifiedCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, env.DB.Scoped(fixtures.AcmeID).SendingDomain().UpdateOneID(fixtures.SendingDomainCodebasicsID).
		SetVerificationLostAt(time.Now()).Exec(t.Context()))

	held := cannotSend(t, env, fixtures.AcmeID)

	assert.Equal(t, holdreason.UnverifiedDomain, held[fixtures.AutomationWelcomeSeriesID])
	assert.Contains(t, held, int64(fixtures.AutomationHoldDemoID), "every Automation that cannot send is one of its own")
}

func TestAnActiveAutomationWhoseProviderStoppedTheAccountCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, env.DB.IntegrationProviderState.Update().Where(integrationproviderstate.IntegrationID(fixtures.IntegrationAcmeDefaultID)).
		SetProviderEnforcement(providers.EnforcementShutdown).Exec(t.Context()))

	held := cannotSend(t, env, fixtures.AcmeID)

	assert.Equal(t, holdreason.ProviderStopped, held[fixtures.AutomationWelcomeSeriesID])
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

// The default is stopped too, so the suspension is what leaves every Automation out: a
// Workspace-level hold is no hold of an Automation's own source.
func TestNoAutomationOfASuspendedWorkspaceCannotSendForItsOwnSource(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, env.DB.IntegrationProviderState.Update().Where(integrationproviderstate.IntegrationID(fixtures.IntegrationAcmeDefaultID)).
		SetProviderEnforcement(providers.EnforcementShutdown).Exec(t.Context()))
	suspended, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.AcmeID, suspension.SuspendInput{By: suspension.System, Reason: "abuse"})
	require.NoError(t, err)
	require.True(t, suspended)

	held := cannotSend(t, env, fixtures.AcmeID)

	assert.Empty(t, held)
}

// failedRuns is the failed runs of the Workspace's kept Automations since the moment, by Automation
// id.
func failedRuns(t *testing.T, env *testhelper.TestEnv, workspaceID int64, since time.Time) map[int64]automations.FailedRuns {
	t.Helper()
	failed, err := testhelper.Module[*automations.Module](env).FailedRunsSince(t.Context(), env.DB.Scoped(workspaceID), since)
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
