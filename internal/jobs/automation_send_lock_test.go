package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// An Event a write through an Agent connection without mcp:send published ends an Enrollment, and the
// automation.exited that ending publishes carries the mark: it enrolls no one in an Automation
// triggered by it, which an unmarked exit does (ADR 0132). Fixtures: the exit probe, Bob's Enrollment in which
// jb_exit_probe_end exits, and the Automation that starts on its exit alone.
func TestAnEnrollmentEndedByASendLockedEventEnrollsNoOneElsewhere(t *testing.T) {
	for name, c := range map[string]struct {
		sendLocked bool
		want       []int
	}{
		"send-locked": {sendLocked: true, want: nil},
		"unmarked":    {sendLocked: false, want: []int{fixtures.ContactBobID}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			acme := scoped.New(env.DB, fixtures.AcmeID)
			steps := testhelper.Module[*automations.StepExecution](env)
			on := func(action string, sendLocked bool) {
				t.Helper()
				ev := automations.Event{Action: action, OccurredAt: time.Now(), SendLocked: sendLocked}
				occurrence := testhelper.PublishedAutomationOccurrence(ctx, t, env, fixtures.AcmeID, automations.OnEventInput{
					ContactID: fixtures.ContactBobID, Event: ev,
				})
				// test writes: the exit must carry the send lock into the next Automation.
				err := steps.OnEvent(ctx, acme, occurrence)
				require.NoError(t, err)
			}

			// Bob's Enrollment in the probe is active in the fixtures.
			on("jb_exit_probe_end", c.sendLocked)
			env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
			exited, err := env.Unscoped.AutomationRun.Query().
				Where(automationrun.AutomationID(fixtures.AutomationJbExitProbeID), automationrun.ContactID(fixtures.ContactBobID)).
				Only(ctx)
			require.NoError(t, err)
			enrolled, err := env.Unscoped.AutomationRun.Query().
				Where(automationrun.AutomationID(fixtures.AutomationJbAfterExitID)).
				Select(automationrun.FieldContactID).
				Ints(ctx)
			require.NoError(t, err)

			assert.Equal(t, runstate.ProgressStateExited, exited.ProgressState)
			assert.ElementsMatch(t, c.want, enrolled, "the Contacts enrolled after the exit")
		})
	}
}
