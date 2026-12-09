package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
)

// The Notices (ADR 0105): every mail sphericon sends on its own behalf, through the System sender,
// reacts to a domain event. The Notices' consumer wants the events Notice delivery covers; its job
// asks Notice delivery for the Notices of the event and queues one send job per Notice, which the
// System sender delivers. A failed send is retried on its own, and a Notice queued again by a
// retried event job is the same send job (unique on the event and the address), so nobody is mailed
// twice for one event.

// NoticeEventArgs is the Notices' consumer's job: an event that calls for Notices.
type NoticeEventArgs struct {
	events.EventJob
}

func (NoticeEventArgs) Kind() string { return "event_notice" }

// callsForNotices wants an event that calls for Notices, as Notice delivery decides it
// (noticedelivery.CallsForNotices), reading the event alone, as a consumer's filter must.
func callsForNotices(p events.Published) bool {
	return noticedelivery.CallsForNotices(p.Event)
}

// NoticeEventWorker turns an event into its Notices' send jobs. With no System sender, only
// Sign-up verification is queued so the operator can recover it after configuring the sender.
type NoticeEventWorker struct {
	river.WorkerDefaults[NoticeEventArgs]

	notices *noticedelivery.Module
	sender  messaging.EmailSender
}

// NewNoticeEventWorker is the Notices' consumer's worker over Notice delivery and the System
// sender (nil on an Instance with no outbound mail).
func NewNoticeEventWorker(notices *noticedelivery.Module, sender messaging.EmailSender) *NoticeEventWorker {
	return &NoticeEventWorker{notices: notices, sender: sender}
}

func (w *NoticeEventWorker) Work(ctx context.Context, job *river.Job[NoticeEventArgs]) error {
	env := job.Args.Envelope
	if w.sender == nil && env.Name != events.NameUserVerificationRequested {
		slog.InfoContext(ctx, "notice: no system sender, the event's notices are not sent", "event", env.Name, "event_id", env.ID)
		return nil
	}
	ev, err := events.Decode(env)
	if err != nil {
		return err
	}
	notices, err := w.notices.Issue(ctx, ev)
	if err != nil {
		return err
	}
	err = jobextension.QueueEach(ctx, notices, func(n noticedelivery.Notice) river.JobArgs {
		args := SendNoticeArgs{EventID: env.ID, To: n.To, Subject: n.Subject, Text: n.Text}
		if n.Verification != nil {
			args.Verification = &VerificationNotice{
				Token: n.Verification.Token, UserID: n.Verification.UserID, RequestedAt: env.RecordedAt,
			}
		}
		return args
	})
	if err != nil {
		return fmt.Errorf("queue the notices of %q: %w", env.Name, err)
	}
	return nil
}

// SendNoticeArgs is one Notice to send through the System sender. It is unique on the event and
// the address, so the Notices a retried event job queues again are the ones already queued.
type SendNoticeArgs struct {
	EventID      string              `json:"event_id" river:"unique"`
	To           string              `json:"to" river:"unique"`
	Subject      string              `json:"subject"`
	Text         string              `json:"text"`
	Verification *VerificationNotice `json:"verification,omitempty"`
}

// VerificationNotice identifies the User, the original credential in Text and when the request
// was recorded, independently of when a worker issued the Notice.
type VerificationNotice struct {
	Token       string    `json:"token"`
	UserID      int64     `json:"user_id"`
	RequestedAt time.Time `json:"requested_at"`
}

func (SendNoticeArgs) Kind() string { return "send_notice" }

func (SendNoticeArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// SendNoticeWorker sends a Notice through the System sender: sphericon's own provider, never a
// Workspace's Integration, so the mail bypasses the Workspace's suppression and eligibility
// (ADR 0015). A send the provider refuses for good (messaging.ErrRefused or ErrMessageRefused) ends
// the job: there is no Integration to hold, a retry is the same refusal, and the Instance's operator
// must look into it, so it is logged as an error.
type SendNoticeWorker struct {
	river.WorkerDefaults[SendNoticeArgs]

	sender messaging.EmailSender
}

// NewSendNoticeWorker is the worker that sends the Notices through sender.
func NewSendNoticeWorker(sender messaging.EmailSender) *SendNoticeWorker {
	return &SendNoticeWorker{sender: sender}
}

// VerificationNoticeFailureMetadata is the River job metadata key for verification Notices that
// stopped before delivery. Recovery selects these cancelled jobs without matching provider wording.
const VerificationNoticeFailureMetadata = "verification_notice_failure"

const (
	VerificationNoticeSenderConfiguration = "sender_configuration"
	VerificationNoticeRecipientRefused    = "recipient_refused"
)

func (w *SendNoticeWorker) Work(ctx context.Context, job *river.Job[SendNoticeArgs]) error {
	var err error
	if w.sender == nil {
		err = errors.New("send notice: no system email sender configured")
	} else {
		_, err = w.sender.Send(ctx, messaging.EmailMessage{Unsigned: true, To: job.Args.To, Subject: job.Args.Subject, Text: job.Args.Text})
	}
	senderRefused := errors.Is(err, messaging.ErrRefused)
	messageRefused := errors.Is(err, messaging.ErrMessageRefused)
	if job.Args.Verification != nil {
		switch {
		case w.sender == nil || senderRefused:
			return stopVerificationNotice(ctx, job, err, VerificationNoticeSenderConfiguration, slog.LevelError,
				"verification mail blocked by System sender configuration")
		case messageRefused:
			return stopVerificationNotice(ctx, job, err, VerificationNoticeRecipientRefused, slog.LevelWarn,
				"verification mail permanently refused for recipient")
		}
	}
	if senderRefused || messageRefused {
		// River logs a cancel only at debug level.
		slog.ErrorContext(ctx, "notice refused by the system sender's provider, cancelled",
			slog.Int64("job_id", job.ID),
			slog.Int("attempt", job.Attempt),
			slog.Any("error", err),
		)
		return river.JobCancel(err)
	}
	return err
}

func stopVerificationNotice(ctx context.Context, job *river.Job[SendNoticeArgs], sendErr error, reason string, level slog.Level, summary string) error {
	if err := river.MetadataSet(ctx, VerificationNoticeFailureMetadata, reason); err != nil {
		return fmt.Errorf("record verification Notice failure: %w", errors.Join(err, sendErr))
	}
	if reason == VerificationNoticeSenderConfiguration {
		recordVerificationSenderConfigurationFailure(ctx)
	}
	// The job and event IDs identify the original send without logging its credential.
	slog.LogAttrs(ctx, level, summary,
		slog.Int64("job_id", job.ID),
		slog.String("event_id", job.Args.EventID),
		slog.String("reason", reason),
		slog.Any("error", sendErr),
	)
	return river.JobCancel(sendErr)
}
