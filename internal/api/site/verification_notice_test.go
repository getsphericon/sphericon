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
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

func requestVerificationNotice(t *testing.T, browser *siteapi.Client, address string) {
	t.Helper()
	_, err := browser.SiteAuthSignUp(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: siteapi.EmailAddress(address), Password: siteapi.NewOptString(formPassword),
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

	job := verificationNoticeJob(t, env, address)
	assert.Equal(t, rivertype.JobStateCancelled, job.State)
	var metadata map[string]any
	require.NoError(t, json.Unmarshal(job.Metadata, &metadata))
	assert.Equal(t, "sender_configuration", metadata["verification_notice_failure"])
	output := logs.String()
	assert.Contains(t, output, "level=ERROR msg=\"verification mail blocked by System sender configuration\"")
	assert.Contains(t, output, fmt.Sprintf("job_id=%d", job.ID))
	assert.Contains(t, output, "the relay rejected its credentials")
	scrape := metricstest.ScrapeMetrics(t)
	failures := scrape.Value(t, "verification_notice_sender_configuration_failures_total", nil)
	assert.Equal(t, float64(1), failures)
}

func TestVerificationNoticeAlertsOperatorWhenSystemSenderIsMissing(t *testing.T) {
	logs := testhelper.CaptureLogs(t)
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.SystemEmailProvider = ""
		cfg.SMTPHost = ""
	}))
	address := "verification-no-sender@example.com"

	requestVerificationNotice(t, env.SiteBrowser(t), address)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	job := verificationNoticeJob(t, env, address)
	assert.Equal(t, rivertype.JobStateCancelled, job.State)
	assert.Contains(t, logs.String(), "no system email sender configured")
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
	var metadata map[string]any
	require.NoError(t, json.Unmarshal(job.Metadata, &metadata))
	assert.Equal(t, "recipient_refused", metadata["verification_notice_failure"])
	output := logs.String()
	assert.Contains(t, output, "level=WARN msg=\"verification mail permanently refused for recipient\"")
	assert.Contains(t, output, fmt.Sprintf("job_id=%d", job.ID))
	assert.Contains(t, output, "mailbox unavailable")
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
