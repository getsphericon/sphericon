package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/noticequeue"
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

func (NoticeEventArgs) Kind() string { return noticequeue.EventKind }

// callsForNotices wants an event that calls for Notices, as Notice delivery decides it
// (noticedelivery.CallsForNotices), reading the event alone, as a consumer's filter must.
func callsForNotices(p events.Published) bool {
	return noticedelivery.CallsForNotices(p.Event)
}

// NoticeEventWorker turns an event into its Notices' send jobs. When the System sender is
// unavailable, Sign-up verification and already-issued Staff invitations still get a send job
// so an operator can see and retry the failure after restoring the sender.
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
	if w.sender == nil && env.Name != events.NameUserVerificationRequested && env.Name != events.NameStaffInvitationIssued {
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
		args := SendNoticeArgs{EventID: env.ID, To: n.To, Subject: n.Subject, Text: n.Text, StaffInvitation: n.StaffInvitation}
		if n.Verification != nil {
			args.Verification = &noticequeue.Verification{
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
	EventID         string                        `json:"event_id" river:"unique"`
	To              string                        `json:"to" river:"unique"`
	Subject         string                        `json:"subject"`
	Text            string                        `json:"text"`
	Verification    *noticequeue.Verification     `json:"verification,omitempty"`
	StaffInvitation *events.StaffInvitationIssued `json:"staff_invitation,omitempty"`
}

func (SendNoticeArgs) Kind() string { return noticequeue.SendKind }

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

	sender           messaging.EmailSender
	recovery         *noticedelivery.VerificationRecovery
	staffInvitations *noticedelivery.StaffInvitationDelivery
}

// NewSendNoticeWorker is the worker that sends the Notices through sender.
func NewSendNoticeWorker(sender messaging.EmailSender, recovery *noticedelivery.VerificationRecovery, staffInvitations *noticedelivery.StaffInvitationDelivery) *SendNoticeWorker {
	return &SendNoticeWorker{sender: sender, recovery: recovery, staffInvitations: staffInvitations}
}

func (w *SendNoticeWorker) Work(ctx context.Context, job *river.Job[SendNoticeArgs]) error {
	if invitation := job.Args.StaffInvitation; invitation != nil {
		err := w.staffInvitations.Send(ctx, invitation)
		if errors.Is(err, messaging.ErrMessageRefused) || errors.Is(err, messaging.ErrSenderConfiguration) {
			slog.ErrorContext(ctx, "Staff invitation email could not be delivered",
				slog.Int64("job_id", job.ID), slog.Int64("invitation_id", invitation.InvitationID), slog.Any("error", err))
			return river.JobCancel(err)
		}
		return err
	}
	if job.Args.Verification != nil {
		if err := w.checkVerificationRecovery(ctx, job); err != nil {
			return err
		}
	}
	var err error
	if w.sender == nil {
		err = fmt.Errorf("send notice: no system email sender configured: %w", messaging.ErrSenderConfiguration)
	} else {
		_, err = w.sender.Send(ctx, messaging.EmailMessage{Unsigned: true, To: job.Args.To, Subject: job.Args.Subject, Text: job.Args.Text})
	}
	if job.Args.Verification != nil {
		switch noticedelivery.VerificationDeliveryFailure(err) {
		case noticequeue.SenderConfiguration:
			return stopVerificationNotice(ctx, job, err, noticequeue.SenderConfiguration, slog.LevelError,
				"verification mail blocked by System sender configuration")
		case noticequeue.RecipientRefused:
			return stopVerificationNotice(ctx, job, err, noticequeue.RecipientRefused, slog.LevelWarn,
				"verification mail permanently refused for recipient")
		}
	}
	if errors.Is(err, messaging.ErrRefused) || errors.Is(err, messaging.ErrMessageRefused) {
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

// checkVerificationRecovery also applies the original Notice's stop reason if an operator
// manually retries the job through the generic queue interface.
func (w *SendNoticeWorker) checkVerificationRecovery(ctx context.Context, job *river.Job[SendNoticeArgs]) error {
	failure, err := noticequeue.Outcome(job.Metadata)
	if err != nil {
		return err
	}
	reason, err := w.recovery.CheckBeforeDelivery(ctx, noticequeue.VerificationSend{
		Failure: failure, EventID: job.Args.EventID, To: job.Args.To, Verification: job.Args.Verification,
	})
	if err != nil || reason == "" {
		return err
	}
	if reason == failure {
		return river.JobCancel(errors.New(reason))
	}
	return stopVerificationNotice(ctx, job, errors.New(reason), reason, slog.LevelInfo, "verification mail recovery skipped")
}

func stopVerificationNotice(ctx context.Context, job *river.Job[SendNoticeArgs], sendErr error, reason string, level slog.Level, summary string) error {
	if err := river.MetadataSet(ctx, noticequeue.FailureMetadata, reason); err != nil {
		return fmt.Errorf("record verification Notice failure: %w", errors.Join(err, sendErr))
	}
	// The job and event IDs identify the original send without logging its credential.
	slog.LogAttrs(ctx, level, summary,
		slog.Int64("job_id", job.ID),
		slog.String("event_id", job.Args.EventID),
		slog.String("reason", reason),
		slog.Any("error", sendErr),
	)
	if reason == noticequeue.SenderConfiguration {
		recordVerificationSenderConfigurationFailure(ctx)
		// Keep the original available to the operator through the failed-job retention
		// window. If no one recovers it, the deferred run checks the signed expiry.
		return river.JobSnooze(discardedJobRetention)
	}
	return river.JobCancel(sendErr)
}
