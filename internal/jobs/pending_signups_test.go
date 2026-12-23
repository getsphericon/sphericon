package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func prunePendingSignups(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	w := jobs.NewPeriodicWorker[jobs.PrunePendingSignupsArgs](jobs.Deps{Users: testhelper.Module[*users.Module](env)})
	require.NoError(t, w.Work(t.Context(), job(jobs.PrunePendingSignupsArgs{})))
}

func pendingSignupKept(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	_, err := env.DB.PendingSignup.Get(t.Context(), id)
	require.True(t, err == nil || ent.IsNotFound(err), "reading the pending sign-up: %v", err)
	return err == nil
}

// ADR 0062: what an abandoned provider sign-up proved is not kept.
func TestPruneDeletesExpiredPendingSignups(t *testing.T) {
	env := testhelper.Setup(t)

	prunePendingSignups(t, env)

	kept := pendingSignupKept(t, env, fixtures.PendingSignupExpiredID)
	assert.False(t, kept)
}

func TestPruneKeepsPendingSignupsStillOpen(t *testing.T) {
	env := testhelper.Setup(t)

	prunePendingSignups(t, env)

	kept := pendingSignupKept(t, env, fixtures.PendingSignupOpenID)
	assert.True(t, kept, "a person may still answer it")
}
