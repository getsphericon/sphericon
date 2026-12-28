package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func prunePasskeyChallenges(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.EnqueueJob(t, jobs.PrunePasskeyChallengesArgs{})
	env.PerformEnqueuedJobs(t, jobs.PrunePasskeyChallengesArgs{})
}

func challengeKept(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	_, err := env.DB.PasskeyChallenge.Get(t.Context(), id)
	require.True(t, err == nil || ent.IsNotFound(err), "reading the challenge: %v", err)
	return err == nil
}

func TestPruneDeletesSpentPasskeyChallengesOlderThanTheRetention(t *testing.T) {
	env := testhelper.Setup(t)

	prunePasskeyChallenges(t, env)

	kept := challengeKept(t, env, fixtures.SpentPasskeyChallengeOldID)
	assert.False(t, kept)
}

func TestPruneKeepsSpentPasskeyChallengesInsideTheRetention(t *testing.T) {
	env := testhelper.Setup(t)

	prunePasskeyChallenges(t, env)

	kept := challengeKept(t, env, fixtures.SpentPasskeyChallengeYoungID)
	assert.True(t, kept, "a challenge a cookie could still carry is kept")
}
