package site_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/authattempt"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/attemptkind"
)

// The verification Notice is the mail a Sign-up asks for. Its delivery is a job's, so each test sends one Sign-up and
// works its jobs while the operator's sender answers as the test says.

// verificationDelivery is the first attempt to deliver the Notice of a Sign-up of address, with the sender answering
// with the error.
func verificationDelivery(t *testing.T, env *testhelper.TestEnv, address string, answer error) {
	t.Helper()
	env.SystemMail.SetErr(answer)
	form := fakePeopleSignUpForm(gofakeit.New(1))
	form.Email = siteapi.EmailAddress(address)
	// test writes: the Sign-up that queues the Notice is the operation under test: every caller asserts what becomes of the Notice
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)
	require.NoError(t, err)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
}

// retryVerificationDelivery makes River's scheduled attempt due now, so a test does not depend on its wall-clock
// backoff, and works it with the sender answering with the error.
func retryVerificationDelivery(t *testing.T, env *testhelper.TestEnv, answer error) {
	t.Helper()
	env.SystemMail.SetErr(answer)
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.SendNoticeArgs{})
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

// The send ends, and nothing keeps it for an operator to requeue: the metric is what alerts them.
func TestVerificationNoticeAlertsOperatorWhenSenderConfigurationBlocksDelivery(t *testing.T) {
	metricstest.StartMetrics(t)
	env := testhelper.Setup(t)

	verificationDelivery(t, env, "verification-sender-failure@example.com", fmt.Errorf("%w: the relay rejected its credentials", messaging.ErrRefused))

	job := verificationNoticeJob(t, env, "verification-sender-failure@example.com")
	assert.Equal(t, rivertype.JobStateCancelled, job.State)
	var metadata map[string]any
	err := json.Unmarshal(job.Metadata, &metadata)
	require.NoError(t, err)
	assert.NotContains(t, metadata, "verification_notice_failure")
	scrape := metricstest.ScrapeMetrics(t)
	failures := scrape.Value(t, "verification_notice_sender_configuration_failures_total", nil)
	assert.InDelta(t, 1, failures, 0)
}

func TestVerificationNoticeIsNotQueuedWithoutASystemSenderButAlertsTheOperator(t *testing.T) {
	metricstest.StartMetrics(t)
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.SystemEmailProvider, cfg.SystemEmailCredentials = "", ""
	}))

	verificationDelivery(t, env, "verification-no-sender@example.com", nil)

	sends := env.JobRowsOf(t, jobs.SendNoticeArgs{}.Kind())
	assert.Empty(t, sends)
	scrape := metricstest.ScrapeMetrics(t)
	failures := scrape.Value(t, "verification_notice_sender_configuration_failures_total", nil)
	assert.InDelta(t, 1, failures, 0)
}

func TestVerificationNoticeStopsForPermanentRecipientRefusal(t *testing.T) {
	env := testhelper.Setup(t)

	verificationDelivery(t, env, "verification-recipient-refused@example.com", fmt.Errorf("%w: mailbox unavailable", messaging.ErrMessageRefused))

	job := verificationNoticeJob(t, env, "verification-recipient-refused@example.com")
	assert.Equal(t, rivertype.JobStateCancelled, job.State)
}

func TestVerificationNoticeWaitsForARetryWhileTheSenderIsBusy(t *testing.T) {
	env := testhelper.Setup(t)

	verificationDelivery(t, env, "verification-busy@example.com", messaging.ErrBusy)

	job := verificationNoticeJob(t, env, "verification-busy@example.com")
	assert.Equal(t, rivertype.JobStateRetryable, job.State)
	mail := env.SystemMail.To("verification-busy@example.com")
	assert.Empty(t, mail)
}

// A link whose request the person may repeat by now is not sent: the attempt that finds it late ends it, whether the
// sender is still busy or has recovered.
func TestVerificationNoticeIsNotSentOnceThePersonMayAskAgain(t *testing.T) {
	for name, answer := range map[string]error{
		"with the sender still busy": messaging.ErrBusy,
		"with the sender recovered":  nil,
	} {
		t.Run(name, func(t *testing.T) {
			clock := testhelper.NewClock(time.Now())
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			verificationDelivery(t, env, "verification-late@example.com", messaging.ErrBusy)
			clock.Advance(throttle.VerificationInterval)

			retryVerificationDelivery(t, env, answer)

			ended := verificationNoticeJob(t, env, "verification-late@example.com")
			assert.Equal(t, rivertype.JobStateCancelled, ended.State)
			mail := env.SystemMail.To("verification-late@example.com")
			assert.Empty(t, mail)
		})
	}
}

// The retry delivers the link of the first attempt, and spends none of the address's requests: the Sign-up counted one.
func TestVerificationNoticeRetriesTheOriginalLinkWithoutSpendingARequest(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))
	verificationDelivery(t, env, "verification-retry@example.com", messaging.ErrBusy)
	job := verificationNoticeJob(t, env, "verification-retry@example.com")
	var queued jobs.SendNoticeArgs
	err := json.Unmarshal(job.EncodedArgs, &queued)
	require.NoError(t, err)

	retryVerificationDelivery(t, env, nil)

	mail := env.SystemMail.To("verification-retry@example.com")
	headers := noticeHeaders(mail)
	require.Equal(t, []noticeHeader{{"verification-retry@example.com", "Verify your Sphericon email"}}, headers)
	assert.Equal(t, queued.Text, mail[0].Text)
	counted, err := env.DB.AuthAttempt.Query().Where(authattempt.Email("verification-retry@example.com"), authattempt.KindEQ(attemptkind.SignUp)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, counted.Failures)
}

func tryResendVerification(t *testing.T, browser *siteapi.Client, address string) (*siteapi.SiteVerificationRequestAccepted, error) {
	t.Helper()
	// test writes: the resend of the verification mail is the operation under test: every caller asserts the budget and schedule of its answers
	return browser.SiteAuthVerificationEmailsCreate(t.Context(), &siteapi.SiteResendVerificationInput{
		Email: siteapi.EmailAddress(address),
	})
}
