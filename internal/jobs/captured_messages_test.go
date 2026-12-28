package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// pruneCaptured is the env of a Test inbox that keeps messages for retention, its daily prune worked.
func pruneCaptured(t *testing.T, retention time.Duration) *testhelper.TestEnv {
	t.Helper()
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.TestInboxRetention = retention }))
	env.EnqueueJob(t, jobs.PruneCapturedMessagesArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneCapturedMessagesArgs{})
	return env
}

func capturedExists(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	return env.Unscoped.CapturedMessage.Query().Where(capturedmessage.ID(id)).ExistX(t.Context())
}

func TestPruneCapturedMessagesDeletesTheExpiredAndKeepsTheRest(t *testing.T) {
	env := pruneCaptured(t, 7*24*time.Hour)

	expiredOne := capturedExists(t, env, fixtures.CapturedMessageUmbrellaExpiredOneID)
	assert.False(t, expiredOne)
	expiredTwo := capturedExists(t, env, fixtures.CapturedMessageUmbrellaExpiredTwoID)
	assert.False(t, expiredTwo)
	newsletter := capturedExists(t, env, fixtures.CapturedMessageGlobexNewsletterID)
	assert.True(t, newsletter, "three days old, inside the window")
	archivedInbox := capturedExists(t, env, fixtures.CapturedMessageAcmeArchivedInboxID)
	assert.True(t, archivedInbox, "six days old, inside the window")
}

func TestPruneCapturedMessagesFollowsTheConfiguredWindow(t *testing.T) {
	env := pruneCaptured(t, 2*24*time.Hour)

	newsletter := capturedExists(t, env, fixtures.CapturedMessageGlobexNewsletterID)
	assert.False(t, newsletter)
	welcome := capturedExists(t, env, fixtures.CapturedMessageGlobexWelcomeID)
	assert.True(t, welcome, "one day old")
}

func TestPruneCapturedMessagesDisabledByZeroRetention(t *testing.T) {
	env := pruneCaptured(t, 0)

	expired := capturedExists(t, env, fixtures.CapturedMessageUmbrellaExpiredOneID)
	assert.True(t, expired)
}
