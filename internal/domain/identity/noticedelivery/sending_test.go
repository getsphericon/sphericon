package noticedelivery_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

const senderConfigurationFailures = "verification_notice_sender_configuration_failures_total"

var firstAttempt = jobrun.Attempt{Number: 1, Limit: 3}

func welcomeMessage() noticedelivery.Message {
	return noticedelivery.Message{EventID: "01NOTICE", To: "w@example.com", Subject: "Welcome", Text: "Hello Wendy"}
}

// verificationMessage is a verification Notice still within its time.
func verificationMessage() noticedelivery.Message {
	m := welcomeMessage()
	m.RetryUntil = time.Now().Add(throttle.VerificationInterval)
	return m
}

func send(t *testing.T, env *testhelper.TestEnv, m noticedelivery.Message) jobrun.Outcome {
	t.Helper()
	return testhelper.Module[*noticedelivery.Module](env).Send(t.Context(), m, firstAttempt)
}

func TestANoticeIsSentUnsignedThroughTheSystemSender(t *testing.T) {
	env := testhelper.Setup(t)

	out := send(t, env, welcomeMessage())

	require.Equal(t, jobrun.Outcome{}, out)
	msgs := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{"w@example.com"}, recipients)
	assert.True(t, msgs[0].Unsigned)
	assert.Equal(t, "Welcome", msgs[0].Subject)
	assert.Equal(t, "Hello Wendy", msgs[0].Text)
}

// A refusal no retry changes, and a send that may have gone out, end the job.
func TestAPermanentRefusalOrAnUnconfirmedSendEndsTheNotice(t *testing.T) {
	for name, failure := range map[string]error{
		"the sender is refused":      messaging.ErrRefused,
		"the message is refused":     messaging.ErrMessageRefused,
		"the send is not confirmed":  messaging.ErrAmbiguous,
		"wrapped by what reports it": fmt.Errorf("provider: %w", messaging.ErrRefused),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			env.SystemMail.SetErr(failure)

			out := send(t, env, welcomeMessage())

			assert.ErrorIs(t, out.Cancel, failure)
		})
	}
}

// What a retry may cure is retried: the outcome is the send's error. A recipient refused is such a
// failure of a Notice that is no verification link.
func TestATemporaryFailureOfANoticeIsRetried(t *testing.T) {
	for name, failure := range map[string]error{
		"the provider is busy":   messaging.ErrBusy,
		"the recipient rejected": messaging.ErrRecipientRejected,
		"an unknown failure":     errors.New("connection reset"),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			env.SystemMail.SetErr(failure)

			out := send(t, env, welcomeMessage())

			require.ErrorIs(t, out.Err, failure)
			assert.NoError(t, out.Cancel)
		})
	}
}

// A verification Notice ends on a recipient refused and on a failure of the sender's configuration,
// which alerts the operator; neither ends or alerts for another Notice.
func TestAFailureOfAVerificationNotice(t *testing.T) {
	cases := map[string]struct {
		message noticedelivery.Message
		failure error
		want    jobrun.Outcome
		alerted bool
	}{
		"its sender's configuration": {
			verificationMessage(), messaging.ErrSenderConfiguration, jobrun.Outcome{Cancel: messaging.ErrSenderConfiguration}, true,
		},
		"its recipient rejected": {
			verificationMessage(), messaging.ErrRecipientRejected, jobrun.Outcome{Cancel: messaging.ErrRecipientRejected}, false,
		},
		"busy": {verificationMessage(), messaging.ErrBusy, jobrun.Outcome{Err: messaging.ErrBusy}, false},
		"another Notice's configuration": {
			welcomeMessage(), messaging.ErrSenderConfiguration, jobrun.Outcome{Err: messaging.ErrSenderConfiguration}, false,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			metricstest.StartMetrics(t)
			env := testhelper.Setup(t)
			env.SystemMail.SetErr(c.failure)

			out := send(t, env, c.message)

			assert.Equal(t, c.want, out)
			scrape := metricstest.ScrapeMetrics(t)
			alerted := strings.Contains(string(scrape), senderConfigurationFailures)
			assert.Equal(t, c.alerted, alerted)
		})
	}
}

// A send a shutdown interrupts is no failure, on the last attempt of a verification Notice too: the
// Notice is not cancelled and its error is the cancellation.
func TestAnInterruptedSendDoesNotEndTheNotice(t *testing.T) {
	env := testhelper.Setup(t)
	env.SystemMail.SetErr(messaging.ErrRecipientRejected)
	ctx, shutDown := context.WithCancel(t.Context())
	shutDown()

	// test writes: the interrupted send is the operation under test
	out := testhelper.Module[*noticedelivery.Module](env).Send(ctx, verificationMessage(), jobrun.Attempt{Number: 3, Limit: 3})

	require.ErrorIs(t, out.Err, context.Canceled)
	assert.NoError(t, out.Cancel)
}

// A verification Notice is not sent once the person may ask for another link (ADR 0229).
func TestAVerificationNoticeIsNotSentOnceThePersonMayAskAgain(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	m := welcomeMessage()
	m.RetryUntil = clock.Now().Add(throttle.VerificationInterval)
	clock.Advance(throttle.VerificationInterval)

	out := send(t, env, m)

	require.ErrorContains(t, out.Cancel, "the person may ask for another link")
	sent := env.SystemMail.Messages()
	assert.Empty(t, sent)
}

func TestANoticeWithoutASystemSender(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutSystemSender())

	retried := send(t, env, welcomeMessage())
	require.ErrorIs(t, retried.Err, messaging.ErrSenderConfiguration)
	require.NoError(t, retried.Cancel)

	ended := send(t, env, verificationMessage())
	assert.ErrorIs(t, ended.Cancel, messaging.ErrSenderConfiguration)
}

// Nothing about an erased Contact is sent (ADR 0021): the Notice about one is sent only while its
// Contact is in the Workspace of the Notice.
func TestANoticeAboutAContactIsSentOnlyWhileTheContactIsThere(t *testing.T) {
	cases := map[string]struct {
		workspaceID, contactID int64
		sent                   []string
	}{
		"there":                {fixtures.InitechID, fixtures.ContactErasableID, []string{"w@example.com"}},
		"gone":                 {fixtures.InitechID, 999999, []string{}},
		"of another Workspace": {fixtures.AcmeID, fixtures.ContactErasableID, []string{}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			m := welcomeMessage()
			m.WorkspaceID, m.ContactID = c.workspaceID, c.contactID

			out := send(t, env, m)

			require.Equal(t, jobrun.Outcome{}, out)
			recipients := testhelper.MailRecipients(env.SystemMail.Messages())
			assert.ElementsMatch(t, c.sent, recipients)
		})
	}
}

func TestNoNoticeIsIssuedAboutAContactThatIsGone(t *testing.T) {
	env := testhelper.Setup(t)

	var issued []noticedelivery.Notice
	err := testhelper.Module[*noticedelivery.Module](env).Issue(t.Context(), &orchestrationevents.NotifyQueued{
		WorkspaceID: fixtures.InitechID, ContactID: 999999,
		Source: orchestrationevents.NotifySourceRule, SourceName: "A Rule", ContactLabel: "A Contact",
		MembershipIDs: []int64{fixtures.InitechOwnerMembershipID},
	}, func(_ context.Context, _ events.InTx, notices []noticedelivery.Notice) error {
		issued = notices
		return nil
	})

	require.NoError(t, err)
	assert.Empty(t, issued)
}
