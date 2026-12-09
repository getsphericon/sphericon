package site_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func recoverVerificationMail(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	var out bytes.Buffer
	recovery := testhelper.Module[*noticedelivery.VerificationRecovery](env)
	require.NoError(t, commandline.RecoverVerificationMail(t.Context(), &out, recovery))
	return recoveryOutcomes(t, &out)
}

func recoveryOutcomes(t *testing.T, out *bytes.Buffer) []string {
	t.Helper()
	var outcomes []string
	decoder := json.NewDecoder(out)
	for decoder.More() {
		var result noticedelivery.VerificationRecoveryResult
		require.NoError(t, decoder.Decode(&result))
		require.Positive(t, result.JobID)
		outcomes = append(outcomes, result.Address+" "+result.Outcome)
	}
	return outcomes
}

func tryResendVerification(t *testing.T, browser *siteapi.Client, address string) (*siteapi.SiteAuthResendVerificationAccepted, error) {
	t.Helper()
	response, err := browser.SiteAuthResendVerification(t.Context(), &siteapi.SiteResendVerificationInput{
		Email: siteapi.EmailAddress(address),
	}, siteapi.SiteAuthResendVerificationParams{})
	if err != nil {
		return nil, err
	}
	return acceptedResend(t, response), nil
}

func refusedResendHeaders(t *testing.T, env *testhelper.TestEnv, address string) http.Header {
	t.Helper()
	body := fmt.Sprintf(`{"email":%q}`, address)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/site/auth/resend-verification", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := env.Serve(req)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	return rec.Header()
}

func verificationMailTo(env *testhelper.TestEnv, address string) []messaging.EmailMessage {
	mails := env.SystemMail.To(address)
	return lo.Filter(mails, func(mail messaging.EmailMessage, _ int) bool {
		return mail.Subject == "Verify your Sphericon email"
	})
}

func originalVerificationToken(t *testing.T, env *testhelper.TestEnv, address, eventID string) string {
	t.Helper()
	rows := env.JobRowsOf(t, (jobs.SendNoticeArgs{}).Kind())
	args := lo.Map(rows, func(row *rivertype.JobRow, _ int) jobs.SendNoticeArgs {
		var notice jobs.SendNoticeArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &notice))
		return notice
	})
	original, ok := lo.Find(args, func(notice jobs.SendNoticeArgs) bool {
		return notice.To == address && notice.EventID == eventID
	})
	require.True(t, ok, "expected the original Notice for %s", address)
	return tokenFromEmail(t, original.Text)
}

func assertRecoveredVerification(t *testing.T, env *testhelper.TestEnv, address, originalToken string) {
	t.Helper()
	mails := verificationMailTo(env, address)
	assert.Equal(t, []noticeHeader{{address, "Verify your Sphericon email"}}, noticeHeaders(mails))
	credentials := lo.Map(mails, func(mail messaging.EmailMessage, _ int) string {
		return tokenFromEmail(t, mail.Text)
	})
	assert.Equal(t, []string{originalToken}, credentials)
}

func TestVerificationMailRecoverySendsLatestOriginalOnce(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))
	const email = "recover-verification@example.com"
	const secondEmail = "recover-second@example.com"
	original := env.SiteBrowser(t)
	latest := env.SiteBrowser(t)
	env.SystemMail.SetErr(messaging.ErrRefused)

	requestVerificationNotice(t, original, email)
	requestVerificationNotice(t, latest, secondEmail) // A different Sign-up browser with its own cookie.
	clock.Advance(time.Minute)
	_, err := tryResendVerification(t, original, email)
	require.NoError(t, err)
	clock.Advance(time.Minute)
	accepted, err := tryResendVerification(t, latest, email)
	require.NoError(t, err)
	// Notice delivery can issue a newer request before an earlier one. River row order
	// cannot identify which request is the latest.
	env.PerformEnqueuedJobsNewestFirst(t, jobs.NoticeEventArgs{})
	env.TryPerformEnqueuedJobs(t, jobs.SendNoticeArgs{})
	requests := env.QueuedEnvelopes(t, events.NameUserVerificationRequested)
	newest, ok := lo.Find(requests, func(request events.Envelope) bool {
		return request.RecordedAt.Equal(clock.Now())
	})
	require.True(t, ok, "the newest verification request was queued")
	originalToken := originalVerificationToken(t, env, email, newest.ID)
	env.SystemMail.SetErr(nil)
	beforeRecovery := verificationMailTo(env, email)
	assert.Empty(t, beforeRecovery)

	before := refusedResendHeaders(t, env, email)
	assert.Equal(t, accepted.VerificationNextRequestAt.Value, before.Get("Verification-Next-Request-At"))
	assert.Equal(t, "3600", before.Get("Retry-After"))

	first := recoverVerificationMail(t, env)
	assert.ElementsMatch(t, []string{
		email + " superseded", email + " superseded", email + " queued", secondEmail + " queued",
	}, first)
	repeated := recoverVerificationMail(t, env)
	assert.ElementsMatch(t, []string{
		email + " superseded", email + " superseded", email + " already_queued", secondEmail + " already_queued",
	}, repeated)

	assertRecoveredVerification(t, env, email, originalToken)
	secondMails := verificationMailTo(env, secondEmail)
	assert.Contains(t, noticeHeaders(secondMails), noticeHeader{to: secondEmail, subject: "Verify your Sphericon email"})

	after := refusedResendHeaders(t, env, email)
	assert.Equal(t, before.Get("Verification-Next-Request-At"), after.Get("Verification-Next-Request-At"))
	assert.Equal(t, before.Get("Retry-After"), after.Get("Retry-After"))

	repeated = recoverVerificationMail(t, env)
	assert.ElementsMatch(t, []string{
		email + " superseded", email + " superseded", email + " already_recovered", secondEmail + " already_recovered",
	}, repeated)
	assertRecoveredVerification(t, env, email, originalToken)
	testhelper.SiteRefusal(t, tryVerifyIn(t, original, originalToken, ""), http.StatusPreconditionRequired)
	verified := verifyIn(t, latest, originalToken, "")
	landsInFirstWorkspace(t, env, sessionOf(t, verified))
	status := loginStatus(t, env, email, formPassword)
	assert.Equal(t, http.StatusOK, status)
}

func TestVerificationMailRecoveryReportsWhyOriginalSendsAreSkipped(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	const expired = "verify-expired@example.com"
	const moved = "verify-moved@example.com"
	const movedTo = "verify-moved-new@example.com"
	const verified = "verify-already@example.com"
	const refused = "verify-refused@example.com"
	browser := env.SiteBrowser(t)

	env.SystemMail.SetErr(messaging.ErrRefused)
	requestVerificationNotice(t, browser, expired)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	clock.Advance(users.VerificationLinkTTL + time.Minute)

	env.SystemMail.SetErr(nil)
	usable := signUpIn(t, env, browser, "Grace Hopper", verified, formPassword)
	clock.Advance(time.Minute)
	env.SystemMail.SetErr(messaging.ErrRefused)
	_, err := tryResendVerification(t, browser, verified)
	require.NoError(t, err)
	requestVerificationNotice(t, env.SiteBrowser(t), moved)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	env.SystemMail.SetErr(messaging.ErrMessageRefused)
	requestVerificationNotice(t, browser, refused)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})

	env.SystemMail.SetErr(nil)
	verifyIn(t, env.SiteBrowser(t), usable, formPassword)
	u := userByEmail(t, env, moved)
	env.Feed(t, func(tx *ent.Client) error {
		return tx.User.UpdateOneID(u.ID).SetEmail(movedTo).Exec(t.Context())
	})

	got := recoverVerificationMail(t, env)
	assert.ElementsMatch(t, []string{
		expired + " expired", moved + " address_changed", verified + " already_verified", refused + " recipient_refused",
	}, got)
	for _, address := range []string{expired, moved, movedTo, refused} {
		mails := verificationMailTo(env, address)
		assert.Empty(t, mails, address)
	}

	_, err = tryResendVerification(t, browser, expired)
	require.NoError(t, err, "fresh verification request after expiry")
	mails := verificationMailTo(env, expired)
	index := slices.IndexFunc(mails, func(mail messaging.EmailMessage) bool { return mail.To == expired })
	require.NotEqual(t, -1, index)
	token := tokenFromEmail(t, mails[index].Text)
	verifyIn(t, browser, token, "")
}

func TestVerificationMailRecoveryRechecksVerificationWhenTheWorkerRuns(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	const email = "verify-before-retry@example.com"
	browser := env.SiteBrowser(t)
	original := signUpIn(t, env, browser, "Grace Hopper", email, formPassword)
	originalMails := verificationMailTo(env, email)

	clock.Advance(time.Minute)
	env.SystemMail.SetErr(messaging.ErrRefused)
	_, err := tryResendVerification(t, browser, email)
	require.NoError(t, err)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	env.SystemMail.SetErr(nil)
	queued := recoverVerificationMail(t, env)
	assert.Equal(t, []string{email + " queued"}, queued)

	verifyIn(t, browser, original, "")
	sent := verificationMailTo(env, email)
	assert.Equal(t, originalMails, sent)
	result := recoverVerificationMail(t, env)
	assert.Equal(t, []string{email + " already_verified"}, result)
}

func TestVerificationMailRecoveryDoesNotIssueAnOlderBrowserALinkForAReplacementSignUp(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	const email = "verify-replacement@example.com"
	const replacementPassword = "replacement-password-1"
	older := env.SiteBrowser(t)
	latest := env.SiteBrowser(t)
	env.SystemMail.SetErr(messaging.ErrRefused)
	requestVerificationNotice(t, older, email)
	clock.Advance(time.Minute)
	_, err := latest.SiteAuthSignUp(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: email, Password: siteapi.NewOptString(replacementPassword),
	})
	require.NoError(t, err)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	env.SystemMail.SetErr(nil)

	recovered := recoverVerificationMail(t, env)
	assert.Equal(t, []string{email + " queued"}, recovered)

	mails := verificationMailTo(env, email)
	index := slices.IndexFunc(mails, func(mail messaging.EmailMessage) bool { return mail.To == email })
	require.NotEqual(t, -1, index)
	token := tokenFromEmail(t, mails[index].Text)
	testhelper.SiteRefusal(t, tryVerifyIn(t, older, token, ""), http.StatusPreconditionRequired)
	verifyIn(t, latest, token, "")
	status := loginStatus(t, env, email, replacementPassword)
	assert.Equal(t, http.StatusOK, status)
}

func TestVerificationMailRecoveryConcurrentOperatorsClaimOneOriginal(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	const email = "verify-concurrent-recovery@example.com"
	env.SystemMail.SetErr(messaging.ErrRefused)
	requestVerificationNotice(t, env.SiteBrowser(t), email)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	row := verificationNoticeJob(t, env, email)
	var original jobs.SendNoticeArgs
	require.NoError(t, json.Unmarshal(row.EncodedArgs, &original))
	originalToken := tokenFromEmail(t, original.Text)
	env.SystemMail.SetErr(nil)

	recovery := testhelper.Module[*noticedelivery.VerificationRecovery](env)
	var runs sync.WaitGroup
	var first, second bytes.Buffer
	var firstErr, secondErr error
	runs.Go(func() { firstErr = commandline.RecoverVerificationMail(t.Context(), &first, recovery) })
	runs.Go(func() { secondErr = commandline.RecoverVerificationMail(t.Context(), &second, recovery) })
	runs.Wait()
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	outcomes := append(recoveryOutcomes(t, &first), recoveryOutcomes(t, &second)...)
	assert.ElementsMatch(t, []string{email + " queued", email + " already_queued"}, outcomes)

	assertRecoveredVerification(t, env, email, originalToken)
}

func TestVerificationMailRecoverySkipsAnOriginalWhenANewerRequestIsPending(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	const email = "verify-newer-request-pending@example.com"
	browser := env.SiteBrowser(t)
	env.SystemMail.SetErr(messaging.ErrRefused)
	requestVerificationNotice(t, browser, email)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	env.SystemMail.SetErr(nil)

	clock.Advance(time.Minute)
	_, err := tryResendVerification(t, browser, email)
	require.NoError(t, err)
	outcomes := recoverVerificationMail(t, env)
	assert.Equal(t, []string{email + " superseded"}, outcomes)
}

func TestVerificationMailRecoveryRechecksPendingRequestsAtSendTime(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	const email = "verify-newer-request-before-send@example.com"
	browser := env.SiteBrowser(t)
	env.SystemMail.SetErr(messaging.ErrRefused)
	requestVerificationNotice(t, browser, email)
	env.TryPerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNoticeArgs{})
	env.SystemMail.SetErr(nil)
	queued := recoverVerificationMail(t, env)
	assert.Equal(t, []string{email + " queued"}, queued)

	clock.Advance(time.Minute)
	_, err := tryResendVerification(t, browser, email)
	require.NoError(t, err)
	env.TryPerformEnqueuedJobs(t, jobs.SendNoticeArgs{})
	outcomes := recoverVerificationMail(t, env)
	assert.Equal(t, []string{email + " superseded"}, outcomes)
}

func TestResendVerificationWithoutTheGateKeepsSilentAddressBudget(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(cfg *config.Config) {
		cfg.RequireEmailVerification = false
	}), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 1}))
	browser := env.SiteBrowser(t)
	address := fixtures.FreshUnverifiedUserEmail

	requested, err := tryResendVerification(t, browser, address)
	require.NoError(t, err)
	assert.Equal(t, siteapi.OptString{}, requested.VerificationNextRequestAt)
	body := fmt.Sprintf(`{"email":%q}`, address)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/site/auth/resend-verification", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	refusedSilently := env.Serve(req)
	assert.Equal(t, http.StatusAccepted, refusedSilently.Code)
	nextRequestAt := refusedSilently.Header().Get("Verification-Next-Request-At")
	assert.Empty(t, nextRequestAt)
	mails := verificationMailTo(env, address)
	assert.Equal(t, []noticeHeader{{address, "Verify your Sphericon email"}}, noticeHeaders(mails))
}
