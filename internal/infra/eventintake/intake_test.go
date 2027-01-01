package eventintake_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

var trackerLabels = map[string]string{"channel": "tracker", "platform": "none"}

func trackerRefusals(reason string) map[string]string {
	return map[string]string{"channel": "tracker", "platform": "none", "reason": reason}
}

// An error that is no refusal of the call is the Instance's own failure: the Events are counted
// received and refused as failed.
func TestAnIntakeThatFailsWithNoRefusalIsCountedFailed(t *testing.T) {
	metricstest.StartMetrics(t)

	err := eventintake.Intake(t.Context(), intakemetrics.TrackerEntry, 3, func(context.Context) error { return errors.New("database down") })

	require.ErrorContains(t, err, "database down")
	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 3, value("ingest_events_received_total", trackerLabels), 0)
	assert.InDelta(t, 3, value("ingest_refusals_total", trackerRefusals("failed")), 0)
	assert.Zero(t, value("ingest_refusals_total", trackerRefusals("invalid")))
}

// A refusal of the call is counted under its own reason.
func TestAnIntakeThatIsRefusedIsCountedUnderTheReasonOfTheRefusal(t *testing.T) {
	metricstest.StartMetrics(t)

	for _, err := range []error{eventintake.Reject(i18n.Raw("no")), eventintake.CheckAction("message.sent"), validation.Items(fieldname.Events, 0, 1, 10)} {
		require.ErrorIs(t, eventintake.Intake(t.Context(), intakemetrics.TrackerEntry, 1, func(context.Context) error { return err }), err)
	}

	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, value("ingest_refusals_total", trackerRefusals("rejected")), 0)
	assert.InDelta(t, 1, value("ingest_refusals_total", trackerRefusals("reserved_action")), 0)
	assert.InDelta(t, 1, value("ingest_refusals_total", trackerRefusals("invalid")), 0)
}

// An intake that took in some of its Events before it failed refuses only the rest, and hands back
// the error it failed with.
func TestAnIntakeThatFailedPartwayRefusesOnlyTheRest(t *testing.T) {
	metricstest.StartMetrics(t)
	boom := errors.New("database down")

	err := eventintake.Intake(t.Context(), intakemetrics.TrackerEntry, 5, func(context.Context) error { return &eventintake.PartialError{Done: 2, Err: boom} })

	require.ErrorIs(t, err, boom)
	require.NotErrorAs(t, err, new(*eventintake.PartialError))
	value := metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 3, value("ingest_refusals_total", trackerRefusals("failed")), 0)
}

// An Event is counted written once its transaction committed: in one that rolls back it is not
// counted, so it is never both written and refused.
func TestAnEventIsCountedWrittenOnlyOnceItsTransactionCommitted(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	ctx := intakemetrics.WithEntry(t.Context(), intakemetrics.TrackerEntry)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	publish := func(action string, after error) error {
		return env.Bus.WithinScopedTx(ctx, acme, func(ts *scoped.Scoped) error {
			ev := &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, VisitorID: "v-1", Action: action}
			err := env.Bus.ReserveAndPublishIn(ctx, ts, ev, func(context.Context, bool) (bool, error) { return true, nil })
			require.NoError(t, err)
			return after
		})
	}

	require.ErrorContains(t, publish("rolled back", errors.New("later step failed")), "later step failed")
	written := metricstest.ScrapeMetrics(t).Reader(t)
	assert.Zero(t, written("ingest_events_written_total", trackerLabels), "a rollback counts nothing")

	require.NoError(t, publish("committed", nil))
	written = metricstest.ScrapeMetrics(t).Reader(t)
	assert.InDelta(t, 1, written("ingest_events_written_total", trackerLabels), 0)
}
