package deliverabilitywarning_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/deliverabilitywarning"
)

// The traffic is the one the Needs attention tests read (fixtures/events.yml): Vandelay's mail
// domain bounced hard 10 times of 200 sent at day 79 (the limit), and the next day's send puts it
// under the share at day 78. The use case reads the clock it is built with, which a pass moves.
const (
	inWarningDay = 79
	underDay     = 78
)

// pass judges Vandelay with the clock at a day a test picks, as the job's fan-out does, and reports
// whether the pass warned the Owners.
func pass(t *testing.T, env *testhelper.TestEnv, day int, at time.Duration) bool {
	t.Helper()
	now := time.Now().Add(-time.Duration(day)*24*time.Hour + at)
	rates := reputation.New(testhelper.Module[*reputation.Module](env).ComplaintFloor(), func() time.Time { return now })
	uc := deliverabilitywarning.New(testhelper.Module[*scoped.Unscoped](env), env.Bus, rates, testhelper.Module[*workspaces.Module](env))
	due, err := uc.Due(t.Context())
	require.NoError(t, err)
	require.Contains(t, due, int64(fixtures.VandelayID))
	// test writes: Judge is the operation under test: each test asserts what it sent and left marked
	warned, err := uc.Judge(t.Context(), fixtures.VandelayID)
	require.NoError(t, err)
	return warned
}

func owners() []string {
	return []string{fixtures.VandelayOwnerArtEmail, fixtures.VandelayOwnerCosmoEmail}
}

func TestTheOwnersGetOneEmailWhenAnEpisodeStartsNoneWhileItLastsAndOneMoreForANewOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())

	starts := pass(t, env, inWarningDay, 0)
	started := env.SystemMail.Messages()
	lasts := pass(t, env, inWarningDay, time.Hour)
	whileItLasts := testhelper.MailRecipients(env.SystemMail.Messages())
	ends := pass(t, env, underDay, 0)
	afterItEnds := testhelper.MailRecipients(env.SystemMail.Messages())
	startsAgain := pass(t, env, inWarningDay, 0)
	afterTheNewOne := testhelper.MailRecipients(env.SystemMail.Messages())

	assert.True(t, starts, "the episode starts")
	assert.ElementsMatch(t, owners(), testhelper.MailRecipients(started))
	assert.Contains(t, started[0].Text, fixtures.SendingDomainVandelayDomain, "the email names the Sending domain")
	assert.False(t, lasts, "the episode lasts")
	assert.ElementsMatch(t, owners(), whileItLasts, "none while it lasts")
	assert.False(t, ends, "under the share the episode ends")
	assert.ElementsMatch(t, owners(), afterItEnds)
	assert.True(t, startsAgain, "a new episode")
	assert.ElementsMatch(t, append(owners(), owners()...), afterTheNewOne, "one more email to each owner")
}

func TestAnInstanceWithoutSystemMailSendsNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense(), testhelper.WithoutSystemSender())

	warned := pass(t, env, inWarningDay, 0)
	sent := env.SystemMail.Messages()

	assert.True(t, warned)
	assert.Empty(t, sent)
}

// A warning whose mail fails is not warned again by the next pass: the episode is marked with the
// warning, and the warning's send is retried on its own until the owners have it.
func TestAWarningWhoseMailFailedIsRetriedByItsSend(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	env.SystemMail.SetErr(assert.AnError)

	warned := pass(t, env, inWarningDay, 0)
	failed := env.SystemMail.Messages()
	env.SystemMail.SetErr(nil)
	again := pass(t, env, inWarningDay, 0)
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	retried := testhelper.MailRecipients(env.SystemMail.Messages())

	assert.True(t, warned)
	assert.Empty(t, failed, "the send failed")
	assert.False(t, again, "the episode is already warned")
	assert.ElementsMatch(t, owners(), retried)
}

func TestAWarnedWorkspaceThatIsThenSuspendedByHandEndsItsEpisode(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	warned := pass(t, env, inWarningDay, 0)
	require.True(t, warned)
	marked := env.DB.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(fixtures.VandelayID)).OnlyX(t.Context())
	require.NotNil(t, marked.AbuseWarningNotifiedAt)

	// test writes: the manual Suspend is the step under test: the next pass must end the episode it finds
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.VandelayID, suspension.SuspendInput{By: suspension.CLI, Reason: "manual"})
	require.NoError(t, err)
	now := time.Now().Add(-inWarningDay * 24 * time.Hour)
	rates := reputation.New(testhelper.Module[*reputation.Module](env).ComplaintFloor(), func() time.Time { return now })
	uc := deliverabilitywarning.New(testhelper.Module[*scoped.Unscoped](env), env.Bus, rates, testhelper.Module[*workspaces.Module](env))
	due, err := uc.Due(t.Context())
	require.NoError(t, err)
	require.Contains(t, due, int64(fixtures.VandelayID), "a marked Workspace is judged again whatever its state")
	// test writes: Judge is the operation under test: it ends the episode the assertion reads
	_, err = uc.Judge(t.Context(), fixtures.VandelayID)

	require.NoError(t, err)
	ended := env.DB.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(fixtures.VandelayID)).OnlyX(t.Context())
	assert.Nil(t, ended.AbuseWarningNotifiedAt)
}
