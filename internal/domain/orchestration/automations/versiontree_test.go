package automations_test

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	entgo "entgo.io/ent"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// versionLoads is the ids of the Automation versions read with their steps, in the order read.
type versionLoads struct {
	mu  sync.Mutex
	ids []int64
}

// recordStepLoads records every read of an Automation version that loads its steps.
func recordStepLoads(env *testhelper.TestEnv) *versionLoads {
	loads := &versionLoads{}
	env.Unscoped.AutomationVersion.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			v, err := next.Query(ctx, q)
			if qc := entgo.QueryFromContext(ctx); qc != nil && (len(qc.Fields) == 0 || slices.Contains(qc.Fields, automationversion.FieldSteps)) {
				versions, _ := v.([]*ent.AutomationVersion)
				loads.add(versions)
			}
			return v, err
		})
	}))
	return loads
}

func (l *versionLoads) add(versions []*ent.AutomationVersion) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, v := range versions {
		l.ids = append(l.ids, v.ID)
	}
}

// all is the ids of the versions read so far.
func (l *versionLoads) all() []int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.ids)
}

// pendingHTTPStep is the fixture Enrollment waiting on its HTTP step, the call answered with a 429
// so that every execution leaves it where it is.
func pendingHTTPStep(t *testing.T, env *testhelper.TestEnv, cipher *secrets.Cipher) (*automations.StepExecution, automations.ExecuteHTTPInput) {
	t.Helper()
	steps := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil, noFence, cipher,
		httpResponse{status: http.StatusTooManyRequests, retryAfter: "120"}, executionNow)
	runID := int64(fixtures.AutomationRunHTTPPendingID)
	return steps, automations.ExecuteHTTPInput{RunID: runID, StepID: env.StepIDAt(t, runID, 0), Attempt: executionAttempt()}
}

// The steps of the version an Enrollment stands on are read and decoded once and served to its next
// steps until the version is written again, which the next step reads.
func TestAStepReadsItsVersionsStepsOncePerWrite(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	// The test's own read of the version comes before the recording starts.
	version, err := s.AutomationVersion().Get(ctx, fixtures.AutomationHTTPExecutionVersionID)
	require.NoError(t, err)
	steps, in := pendingHTTPStep(t, env, env.Cipher)
	loads := recordStepLoads(env)

	for range 3 {
		decision, err := steps.ExecuteHTTP(ctx, s, in)
		require.NoError(t, err)
		assert.Equal(t, jobrun.Outcome{Wait: 120 * time.Second}, decision)
	}
	loaded := loads.all()
	assert.Equal(t, []int64{version.ID}, loaded, "an unwritten version's steps are read once")

	// test writes: the write is what the cache must notice: a version written again is read again
	require.NoError(t, s.AutomationVersion().UpdateOneID(version.ID).SetSteps(version.Steps).Exec(ctx))
	_, err = steps.ExecuteHTTP(ctx, s, in)
	require.NoError(t, err)
	loaded = loads.all()
	assert.Equal(t, []int64{version.ID, version.ID}, loaded, "a written version's steps are read again")
}

// The Secret re-encryption sweep rewrites a version's sealed fields in place: a step after it opens
// them as the sweep wrote them, under a cipher that holds the new key only, and not as the step
// before it read them.
func TestAStepOpensTheSealedFieldsTheSweepRewrote(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	rotatedKeyset, err := secrets.Rotate(cfg.EncryptionKey)
	require.NoError(t, err)
	rotated, err := secrets.NewCipher(rotatedKeyset)
	require.NoError(t, err)
	retiredKeyset, err := secrets.Retire(rotatedKeyset)
	require.NoError(t, err)
	retired, err := secrets.NewCipher(retiredKeyset)
	require.NoError(t, err)
	steps, in := pendingHTTPStep(t, env, retired)

	_, err = steps.ExecuteHTTP(ctx, s, in)
	require.Error(t, err, "the version is sealed under the key the cipher no longer holds")

	sweeps := automations.SecretSweeps(env.Unscoped)
	columns := lo.Map(sweeps, func(sw secrets.Sweep, _ int) string { return sw.Column })
	require.Equal(t, []string{automationversion.Table + "." + automationversion.FieldSteps}, columns)
	outcome, err := sweeps[0].Rewrite(ctx, rotated, fixtures.AutomationHTTPExecutionVersionID)
	require.NoError(t, err)
	require.Equal(t, secrets.RowRewritten, outcome)

	decision, err := steps.ExecuteHTTP(ctx, s, in)
	require.NoError(t, err, "the step reads the version as the sweep rewrote it")
	assert.Equal(t, jobrun.Outcome{Wait: 120 * time.Second}, decision)
}

// One kept tree serves the steps that run on its version at once: they only read it.
func TestAKeptTreeServesConcurrentSteps(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	steps, in := pendingHTTPStep(t, env, env.Cipher)
	_, err := steps.ExecuteHTTP(ctx, s, in)
	require.NoError(t, err)

	decisions := make([]jobrun.Outcome, 8)
	errs := make([]error, len(decisions))
	var wg sync.WaitGroup
	for i := range decisions {
		wg.Go(func() { decisions[i], errs[i] = steps.ExecuteHTTP(ctx, s, in) })
	}
	wg.Wait()
	for i := range decisions {
		require.NoError(t, errs[i])
		assert.Equal(t, jobrun.Outcome{Wait: 120 * time.Second}, decisions[i])
	}
}
