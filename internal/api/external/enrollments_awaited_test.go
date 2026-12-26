package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// recordFor publishes the Event of the action of Eli, the Contact of the fixture Enrolling Workspace,
// occurred at FixturesNow, which stores its row, and hands the stored Event to the Automations as its
// trigger job does. The fixture Wait for event takes it until an hour after that instant, which the
// wall clock has passed in a test reached later in the run. A test calls it for the Event it asserts
// the effect of.
func recordFor(t *testing.T, env *testhelper.TestEnv, action string, properties map[string]any) {
	t.Helper()
	ev := &events.CollectedEvent{WorkspaceID: fixtures.EnrollingID, ContactID: fixtures.ContactEnrollingEliID, Action: action, Properties: properties, OccurredAt: env.FixturesNow()}
	require.NoError(t, env.Publisher().Publish(t.Context(), ev))
	stored := env.StoredEvents(t, action)
	require.NotEmpty(t, stored)
	last := stored[len(stored)-1]
	in := automations.OnEventInput{ContactID: fixtures.ContactEnrollingEliID, Event: automations.Event{Action: last.Action, SourceID: *last.SourceID, OccurredAt: last.OccurredAt}}
	// test writes: callers assert the Enrollment after it: the awaited Event kept, or exited with what it kept cleared
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.EnrollingID), in))
}

// An Enrollment returns the Event its Wait for event arrived on by the Step's name while it runs,
// in the list and alone, and no longer once it ends.
func TestExternalEnrollmentsReturnTheKeptEventWhileTheEnrollmentRuns(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead))
	// Eli's Enrollment in AutomationEnrollingPurchase stands on its Wait for event, for an hour (fixtures).
	automationID, runID := int64(fixtures.AutomationEnrollingPurchaseID), int64(fixtures.AutomationRunEnrollingPurchaseWaitingID)
	get := externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(runID)}

	waiting, err := c.EnrollmentsGet(ctx, get)
	require.NoError(t, err)
	// test writes: the arrival of order.created on the Wait for event is the operation under test.
	recordFor(t, env, "order.created", map[string]any{"product": "Lamp"})
	running, err := c.EnrollmentsGet(ctx, get)
	require.NoError(t, err)
	listed, err := c.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{AutomationID: entityIDString(automationID)})
	require.NoError(t, err)
	// test writes: the exit on subscription.cancelled is the operation under test.
	recordFor(t, env, "subscription.cancelled", nil)
	ended, err := c.EnrollmentsGet(ctx, get)
	require.NoError(t, err)

	assert.Empty(t, waiting.Awaited, "nothing arrived yet")
	awaited := lo.Map(running.Awaited, func(e externalapi.KeptEvent, _ int) string { return e.Name })
	require.Equal(t, []string{"purchase"}, awaited)
	kept := running.Awaited[0]
	assert.Equal(t, "order.created", kept.Action)
	assert.JSONEq(t, `"Lamp"`, string(kept.Properties["product"]))
	listedIDs := lo.Map(listed.Items, func(e externalapi.EnrollmentResource, _ int) int64 { return testhelper.Key(e.ID) })
	require.Equal(t, []int64{runID}, listedIDs)
	assert.Equal(t, running.Awaited, listed.Items[0].Awaited, "the list returns it too")
	assert.Equal(t, externalapi.EnrollmentProgressStateExited, ended.ProgressState)
	assert.Empty(t, ended.Awaited, "cleared when it ended")
}
