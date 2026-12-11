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
	"github.com/getsphericon/sphericon/internal/infra/throttle"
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

// NoticeEventWorker turns an event into its Notices' send jobs. When the System sender is
// unavailable, already-issued Staff invitations still get a send job so an operator can see and
// retry the failure after restoring the sender.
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
	if w.sender == nil && env.Name != events.NameStaffInvitationIssued {
		if env.Name == events.NameUserVerificationRequested {
			// The operator's alert: links requested after a sender is configured go out.
			recordVerificationSenderConfigurationFailure(ctx)
		}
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
		if n.Verification {
			// The person asks for another link after the wait (ADR 0229), so the send is not
			// retried past it.
			args.RetryUntil = env.RecordedAt.Add(throttle.VerificationInterval)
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
	EventID string `json:"event_id" river:"unique"`
	To      string `json:"to" river:"unique"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	// RetryUntil ends the retries of a temporary failure: a verification Notice is not sent once
	// the person may ask for another link (ADR 0229). Zero for a Notice with no such end.
	RetryUntil      time.Time                     `json:"retry_until,omitzero"`
	StaffInvitation *events.StaffInvitationIssued `json:"staff_invitation,omitempty"`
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

	sender           messaging.EmailSender
	staffInvitations *noticedelivery.StaffInvitationDelivery
	now              func() time.Time
}

// NewSendNoticeWorker is the worker that sends the Notices through sender.
func NewSendNoticeWorker(sender messaging.EmailSender, staffInvitations *noticedelivery.StaffInvitationDelivery, now func() time.Time) *SendNoticeWorker {
	return &SendNoticeWorker{sender: sender, staffInvitations: staffInvitations, now: now}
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
	var err error
	if w.sender == nil {
		err = fmt.Errorf("send notice: no system email sender configured: %w", messaging.ErrSenderConfiguration)
	} else {
		_, err = w.sender.Send(ctx, messaging.EmailMessage{Unsigned: true, To: job.Args.To, Subject: job.Args.Subject, Text: job.Args.Text})
	}
	if err == nil {
		return nil
	}
	verification := !job.Args.RetryUntil.IsZero()
	configuration := errors.Is(err, messaging.ErrRefused) || errors.Is(err, messaging.ErrSenderConfiguration)
	if verification && configuration {
		// The operator's alert: links requested after the sender is repaired go out.
		recordVerificationSenderConfigurationFailure(ctx)
	}
	if errors.Is(err, messaging.ErrRefused) || errors.Is(err, messaging.ErrMessageRefused) ||
		verification && (configuration || errors.Is(err, messaging.ErrRecipientRejected)) {
		// River logs a cancel only at debug level.
		slog.ErrorContext(ctx, "notice refused by the system sender's provider, cancelled",
			slog.Int64("job_id", job.ID),
			slog.Int("attempt", job.Attempt),
			slog.Any("error", err),
		)
		return river.JobCancel(err)
	}
	if !job.Args.RetryUntil.IsZero() && !w.now().Before(job.Args.RetryUntil) {
		slog.WarnContext(ctx, "verification mail not sent before the person may ask again, cancelled",
			slog.Int64("job_id", job.ID), slog.Int("attempt", job.Attempt), slog.Any("error", err))
		return river.JobCancel(err)
	}
	return err
}
