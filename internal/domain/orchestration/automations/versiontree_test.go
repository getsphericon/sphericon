package automations_test

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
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
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// stepLoads counts the reads of an Automation version that load its steps.
func stepLoads(env *testhelper.TestEnv) *atomic.Int32 {
	var n atomic.Int32
	env.DB.AutomationVersion.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			if qc := entgo.QueryFromContext(ctx); qc != nil && (len(qc.Fields) == 0 || slices.Contains(qc.Fields, automationversion.FieldSteps)) {
				n.Add(1)
			}
			return next.Query(ctx, q)
		})
	}))
	return &n
}

// pendingHTTPStep is the fixture Enrollment waiting on its HTTP step, the call answered with a 429
// so that every execution leaves it where it is.
func pendingHTTPStep(t *testing.T, env *testhelper.TestEnv, cipher *secrets.Cipher) (*automations.StepExecution, automations.ExecuteHTTPInput) {
	t.Helper()
	steps := automations.NewStepExecution(env.Bus, env.OutboundModule(), testhelper.Module[*contacts.Module](env), noFence, cipher,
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
	steps, in := pendingHTTPStep(t, env, env.Cipher)
	loads := stepLoads(env)

	for range 3 {
		decision, err := steps.ExecuteHTTP(ctx, s, in)
		require.NoError(t, err)
		assert.Equal(t, httpcall.Execution{Wait: 120 * time.Second}, decision)
	}
	assert.EqualValues(t, 1, loads.Load(), "an unwritten version's steps are read once")

	version, err := s.AutomationVersion().Get(ctx, fixtures.AutomationHTTPExecutionVersionID)
	require.NoError(t, err)
	require.NoError(t, s.AutomationVersion().UpdateOneID(version.ID).SetSteps(version.Steps).Exec(ctx))
	read := loads.Load()
	_, err = steps.ExecuteHTTP(ctx, s, in)
	require.NoError(t, err)
	assert.Equal(t, read+1, loads.Load(), "a written version's steps are read again")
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

	sweeps := automations.SecretSweeps(env.DB)
	columns := lo.Map(sweeps, func(sw secrets.Sweep, _ int) string { return sw.Column })
	require.Equal(t, []string{automationversion.Table + "." + automationversion.FieldSteps}, columns)
	outcome, err := sweeps[0].Rewrite(ctx, rotated, fixtures.AutomationHTTPExecutionVersionID)
	require.NoError(t, err)
	require.Equal(t, secrets.RowRewritten, outcome)

	decision, err := steps.ExecuteHTTP(ctx, s, in)
	require.NoError(t, err, "the step reads the version as the sweep rewrote it")
	assert.Equal(t, httpcall.Execution{Wait: 120 * time.Second}, decision)
}

// One kept tree serves the steps that run on its version at once: they only read it.
func TestAKeptTreeServesConcurrentSteps(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	steps, in := pendingHTTPStep(t, env, env.Cipher)
	_, err := steps.ExecuteHTTP(ctx, s, in)
	require.NoError(t, err)

	decisions := make([]httpcall.Execution, 8)
	errs := make([]error, len(decisions))
	var wg sync.WaitGroup
	for i := range decisions {
		wg.Go(func() { decisions[i], errs[i] = steps.ExecuteHTTP(ctx, s, in) })
	}
	wg.Wait()
	for i := range decisions {
		require.NoError(t, errs[i])
		assert.Equal(t, httpcall.Execution{Wait: 120 * time.Second}, decisions[i])
	}
}
