package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func pruneCaptured(t *testing.T, env *testhelper.TestEnv, retention time.Duration) {
	t.Helper()
	w := jobs.NewPeriodicWorker[jobs.PruneCapturedMessagesArgs](jobs.Deps{
		CapturedMessages: testhelper.Module[*capturedmessages.Module](env),
		Unscoped:         env.Unscoped,
		Retention:        jobs.Retention{CapturedMessages: retention},
	})
	require.NoError(t, w.Work(t.Context(), job(jobs.PruneCapturedMessagesArgs{})))
}

func capturedExists(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	return env.Unscoped.CapturedMessage.Query().Where(capturedmessage.ID(id)).ExistX(t.Context())
}

func TestPruneCapturedMessagesDeletesTheExpiredAndKeepsTheRest(t *testing.T) {
	env := testhelper.Setup(t)

	pruneCaptured(t, env, 7*24*time.Hour)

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
	env := testhelper.Setup(t)

	pruneCaptured(t, env, 2*24*time.Hour)

	newsletter := capturedExists(t, env, fixtures.CapturedMessageGlobexNewsletterID)
	assert.False(t, newsletter)
	welcome := capturedExists(t, env, fixtures.CapturedMessageGlobexWelcomeID)
	assert.True(t, welcome, "one day old")
}

func TestPruneCapturedMessagesDisabledByZeroRetention(t *testing.T) {
	env := testhelper.Setup(t)

	pruneCaptured(t, env, 0)

	expired := capturedExists(t, env, fixtures.CapturedMessageUmbrellaExpiredOneID)
	assert.True(t, expired)
}
