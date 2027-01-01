package sources_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// settledTrack is one Track of the Segment source.
var settledTrack = delivery{
	path: segmentPath, key: segmentKey,
	body: `{"type":"track","event":"License Checked","userId":"user-1","messageId":"settle-1"}`,
}

// cancelsAfter is a hook that lets the write through and then ends the request's context, as a
// sender that closes the connection right after it does.
func cancelsAfter(cancel context.CancelFunc) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			value, err := next.Mutate(ctx, m)
			cancel()
			return value, err
		})
	}
}

func settledAttempts(t *testing.T, env *testhelper.TestEnv) []*ent.TrackingAttempt {
	t.Helper()
	rows, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.ClientEventID("settle-1")).All(t.Context())
	require.NoError(t, err)
	return rows
}

func recordedLicenseCheck(t *testing.T, env *testhelper.TestEnv) bool {
	t.Helper()
	recorded, err := scoped.New(env.DB, fixtures.StarkID).Event().Query().Where(event.Action("License Checked")).Exist(t.Context())
	require.NoError(t, err)
	return recorded
}

func TestADeliveryCutOffAfterItsEventWasCommittedReadsAccepted(t *testing.T) {
	env := setup(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	// The input's last delivery is written after the Event is committed and before the attempt is settled.
	env.Unscoped.EventSourceInput.Use(hook.On(cancelsAfter(cancel), ent.OpUpdate))

	deliverUnder(ctx, env, settledTrack)

	require.ErrorIs(t, ctx.Err(), context.Canceled)
	recorded := recordedLicenseCheck(t, env)
	require.True(t, recorded)
	attempts := settledAttempts(t, env)
	outcomes := lo.Map(attempts, func(a *ent.TrackingAttempt, _ int) string { return a.Outcome })
	require.Equal(t, []string{"accepted"}, outcomes)
	require.NotNil(t, attempts[0].ContactID)
	assert.Equal(t, int64(fixtures.ContactStarkFullID), *attempts[0].ContactID)
}

func TestADeliveryCutOffBeforeItsEventWasCommittedReadsRejected(t *testing.T) {
	env := setup(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	env.Unscoped.TrackingAttempt.Use(hook.On(cancelsAfter(cancel), ent.OpCreate))

	deliverUnder(ctx, env, settledTrack)

	require.ErrorIs(t, ctx.Err(), context.Canceled)
	recorded := recordedLicenseCheck(t, env)
	require.False(t, recorded)
	attempts := settledAttempts(t, env)
	outcomes := lo.Map(attempts, func(a *ent.TrackingAttempt, _ int) string { return a.Outcome })
	require.Equal(t, []string{"rejected"}, outcomes)
	assert.Equal(t, "Tracking request failed", attempts[0].Reason)
}

func TestAFailureToSettleTheAttemptOfADeliveryIsLoggedWithItsError(t *testing.T) {
	env := setup(t)
	env.Unscoped.TrackingAttempt.Use(hook.On(hook.FixedError(errors.New("the log is down")), ent.OpUpdate))
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{ReplaceAttr: dropVaryingAttrs})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	rec := deliver(t, env, settledTrack)

	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	lines := lo.Filter(strings.Split(logs.String(), "\n"), func(line string, _ int) bool {
		return strings.Contains(line, "could not finish tracking attempt")
	})
	assert.Equal(t, []string{`level=WARN msg="could not finish tracking attempt" attempts=1 error="the log is down"`}, lines)
}

// dropVaryingAttrs leaves of a log line what is the same on every run.
func dropVaryingAttrs(_ []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey || a.Key == "request_id" {
		return slog.Attr{}
	}
	return a
}
