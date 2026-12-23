package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func prunePasskeyChallenges(t *testing.T, env *testhelper.TestEnv, now time.Time) {
	t.Helper()
	keys := passkeys.New(env.DB, env.Bus, testhelper.Module[*users.Module](env), testhelper.Module[*users.Profile](env), passkeys.RelyingParty{}, func() time.Time { return now })
	w := jobs.NewPeriodicWorker[jobs.PrunePasskeyChallengesArgs](jobs.Deps{Passkeys: keys})
	require.NoError(t, w.Work(t.Context(), job(jobs.PrunePasskeyChallengesArgs{})))
}

func challengeKept(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	_, err := env.DB.PasskeyChallenge.Get(t.Context(), id)
	require.True(t, err == nil || ent.IsNotFound(err), "reading the challenge: %v", err)
	return err == nil
}

func TestPruneDeletesSpentPasskeyChallengesOlderThanTheRetention(t *testing.T) {
	env := testhelper.Setup(t)

	prunePasskeyChallenges(t, env, time.Now())

	kept := challengeKept(t, env, fixtures.SpentPasskeyChallengeOldID)
	assert.False(t, kept)
}

func TestPruneKeepsSpentPasskeyChallengesInsideTheRetention(t *testing.T) {
	env := testhelper.Setup(t)

	prunePasskeyChallenges(t, env, time.Now())

	kept := challengeKept(t, env, fixtures.SpentPasskeyChallengeYoungID)
	assert.True(t, kept, "a challenge a cookie could still carry is kept")
}
