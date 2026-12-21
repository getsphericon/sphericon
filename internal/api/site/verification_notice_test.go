package site_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

func requestVerificationNotice(t *testing.T, browser *siteapi.Client, address string) {
	t.Helper()
	// test writes: the sign-up that queues the verification notice is the operation under test: every caller asserts the notice it queues or the alert
	_, err := browser.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: siteapi.EmailAddress(address), Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
}

func verificationNoticeJob(t *testing.T, env *testhelper.TestEnv, address string) *rivertype.JobRow {
	t.Helper()
	kind := jobs.SendNoticeArgs{}.Kind()
	rows := env.JobRowsOf(t, kind)
	index := slices.IndexFunc(rows, func(row *rivertype.JobRow) bool {
		var args jobs.SendNoticeArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		return args.To == address && args.Subject == "Verify your Sphericon email"
	})
	require.NotEqual(t, -1, index, "verification Notice for %s", address)
	return rows[index]
}

func TestVerificationNoticeAlertsOperatorWhenSenderConfigurationBlocksDelivery(t *testing.T) {
	logs := testhelper.CaptureLogs(t)
	metricstest.StartMetrics(t)
	env := testhelper.Setup(t)
	address := "verification-sender-failure@example.com"
	env.SystemMail.SetErr(fmt.Errorf("%w: the relay rejected its credentials", messaging.ErrRefused))

	requestVerificationNotice(t, env.SiteBrowser(t), address)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	// The send ends: nothing keeps it for an operator to requeue.
	job := verificationNoticeJob(t, env, address)
	assert.Equal(t, rivertype.JobStateCancelled, job.State)
	var metadata map[string]any
	require.NoError(t, json.Unmarshal(job.Metadata, &metadata))
	assert.NotContains(t, metadata, "verification_notice_failure")
	output := logs.String()
	assert.Contains(t, output, "level=ERROR msg=\"notice refused by the system sender's provider, cancelled\"")
	assert.Contains(t, output, fmt.Sprintf("job_id=%d", job.ID))
	assert.Contains(t, output, "the relay rejected its credentials")
	scrape := metricstest.ScrapeMetrics(t)
	failures := scrape.Value(t, "verification_notice_sender_configuration_failures_total", nil)
	assert.InDelta(t, 1, failures, 0)
}

func TestVerificationNoticeIsNotQueuedWithoutASystemSenderButAlertsTheOperator(t *testing.T) {
	metricstest.StartMetrics(t)
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.SystemEmailProvider, cfg.SystemEmailCredentials = "", ""
	}))

	requestVerificationNotice(t, env.SiteBrowser(t), "verification-no-sender@example.com")
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	sends := env.JobRowsOf(t, jobs.SendNoticeArgs{}.Kind())
	assert.Empty(t, sends)
	scrape := metricstest.ScrapeMetrics(t)
	failures := scrape.Value(t, "verification_notice_sender_configuration_failures_total", nil)
	assert.InDelta(t, 1, failures, 0)
}

func TestVerificationNoticeStopsForPermanentRecipientRefusal(t *testing.T) {
	logs := testhelper.CaptureLogs(t)
	env := testhelper.Setup(t)
	address := "verification-recipient-refused@example.com"
	env.SystemMail.SetErr(fmt.Errorf("%w: mailbox unavailable", messaging.ErrMessageRefused))

	requestVerificationNotice(t, env.SiteBrowser(t), address)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	job := verificationNoticeJob(t, env, address)
	assert.Equal(t, rivertype.JobStateCancelled, job.State)
	output := logs.String()
	assert.Contains(t, output, fmt.Sprintf("job_id=%d", job.ID))
	assert.Contains(t, output, "mailbox unavailable")
}

func TestVerificationNoticeIsNotRetriedOnceThePersonMayAskAgain(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	address := "verification-late@example.com"
	env.SystemMail.SetErr(messaging.ErrBusy)
	requestVerificationNotice(t, env.SiteBrowser(t), address)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	queued := verificationNoticeJob(t, env, address)
	require.Equal(t, rivertype.JobStateRetryable, queued.State)

	clock.Advance(throttle.VerificationInterval)
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.SendNoticeArgs{})
	ended := verificationNoticeJob(t, env, address)
	assert.Equal(t, rivertype.JobStateCancelled, ended.State)

	// The provider recovers, and nothing sends the Notice later.
	env.SystemMail.SetErr(nil)
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.SendNoticeArgs{})
	assert.Empty(t, env.SystemMail.To(address))
}

// A link whose request the person may repeat by now is not sent, even when the provider recovers
// before the attempt that finds it late.
func TestVerificationNoticeIsNotSentOnceThePersonMayAskAgain(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	address := "verification-expired@example.com"
	env.SystemMail.SetErr(messaging.ErrBusy)
	requestVerificationNotice(t, env.SiteBrowser(t), address)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	queued := verificationNoticeJob(t, env, address)
	require.Equal(t, rivertype.JobStateRetryable, queued.State)

	clock.Advance(throttle.VerificationInterval)
	env.SystemMail.SetErr(nil)
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.SendNoticeArgs{})

	assert.Empty(t, env.SystemMail.To(address))
	ended := verificationNoticeJob(t, env, address)
	assert.Equal(t, rivertype.JobStateCancelled, ended.State)
}

func TestVerificationNoticeRetriesTheOriginalLinkWithoutSpendingARequest(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))
	address := "verification-retry@example.com"
	browser := env.SiteBrowser(t)
	env.SystemMail.SetErr(messaging.ErrBusy)
	requestVerificationNotice(t, browser, address)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	job := verificationNoticeJob(t, env, address)
	require.Equal(t, rivertype.JobStateRetryable, job.State)
	var queued jobs.SendNoticeArgs
	require.NoError(t, json.Unmarshal(job.EncodedArgs, &queued))
	env.SystemMail.SetErr(nil)
	// Make River's scheduled attempt due now so the test does not depend on wall-clock backoff.
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	env.PerformEnqueuedJobs(t, jobs.SendNoticeArgs{})

	messages := env.SystemMail.To(address)
	require.Equal(t, []noticeHeader{{address, "Verify your Sphericon email"}}, noticeHeaders(messages))
	assert.Equal(t, queued.Text, messages[0].Text)
	verifyIn(t, browser, tokenFromEmail(t, messages[0].Text), "")

	// The original request spent the first slot. There are still two slots at the
	// default limit of three. Verified addresses use the same slots for their Notices.
	for range 2 {
		clock.Advance(time.Minute)
		requestVerificationNotice(t, browser, address)
	}
	messages = env.SystemMail.To(address)
	require.Equal(t, []noticeHeader{
		{address, "Verify your Sphericon email"},
		{address, "Welcome to Sphericon"},
		{address, "Someone tried to use your email on Sphericon"},
		{address, "Someone tried to use your email on Sphericon"},
	}, noticeHeaders(messages))
}

func tryResendVerification(t *testing.T, browser *siteapi.Client, address string) (*siteapi.SiteVerificationRequestAccepted, error) {
	t.Helper()
	// test writes: the resend of the verification mail is the operation under test: every caller asserts the budget and schedule of its answers
	return browser.SiteAuthVerificationEmailsCreate(t.Context(), &siteapi.SiteResendVerificationInput{
		Email: siteapi.EmailAddress(address),
	}, siteapi.SiteAuthVerificationEmailsCreateParams{})
}
