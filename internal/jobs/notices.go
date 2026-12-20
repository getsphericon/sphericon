package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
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
// unavailable, the events' Notices are not sent.
type NoticeEventWorker struct {
	river.WorkerDefaults[NoticeEventArgs]

	ent      *ent.Client
	notices  *noticedelivery.Module
	queueing *contactlock.Queueing
	sender   messaging.EmailSender
	registry *events.Registry
}

// NewNoticeEventWorker is the Notices' consumer's worker over Notice delivery and the System
// sender (nil on an Instance with no outbound mail).
func NewNoticeEventWorker(client *ent.Client, bus *events.Bus, notices *noticedelivery.Module, sender messaging.EmailSender) *NoticeEventWorker {
	return &NoticeEventWorker{ent: client, notices: notices, queueing: contactlock.NewQueueing(bus), sender: sender, registry: bus.Registry()}
}

func (w *NoticeEventWorker) Work(ctx context.Context, job *river.Job[NoticeEventArgs]) error {
	env := job.Args.Envelope
	if w.sender == nil {
		slog.InfoContext(ctx, "notice: no system sender, the event's notices are not sent", "event", env.Name, "event_id", env.ID)
		return nil
	}
	ev, err := w.registry.Decode(env)
	if err != nil {
		return err
	}
	notices, err := w.notices.Issue(ctx, ev)
	if err != nil {
		return err
	}
	// The Notices of one event are about one Contact or none: the queue waits for an Erasure of that
	// Contact and queues nothing once it is gone (contactlock.Queueing.WhilePresent).
	about, _ := lo.Find(notices, func(n noticedelivery.Notice) bool { return n.Delivery == noticedelivery.DeliveryAboutContact })
	err = w.queueing.WhilePresent(ctx, w.ent.Scoped(env.WorkspaceID), about.ContactID, func(_ *ent.Scoped, q events.Enqueuer) error {
		for _, n := range notices {
			if err := q.Enqueue(ctx, noticeJob(env, n), nil); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("queue the notices of %q: %w", env.Name, err)
	}
	return nil
}

// noticeJob is the send job of one Notice of the event env.
func noticeJob(env events.Envelope, n noticedelivery.Notice) river.JobArgs {
	switch n.Delivery {
	case noticedelivery.DeliveryAboutContact:
		// A Notice about a Contact holds the Contact's values: its job names the Workspace and the
		// Contact, so an Erasure finds it.
		return SendNotifyNoticeArgs{
			WorkspaceID: env.WorkspaceID, ContactID: n.ContactID, EventID: env.ID, To: n.To, Subject: n.Subject, Text: n.Text,
		}
	case noticedelivery.DeliveryPlain:
	}
	return SendNoticeArgs{EventID: env.ID, To: n.To, Subject: n.Subject, Text: n.Text, RetryUntil: n.RetryUntil(env.RecordedAt)}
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
	RetryUntil time.Time `json:"retry_until,omitzero"`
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
	now    func() time.Time
}

// NewSendNoticeWorker is the worker that sends the Notices through sender.
func NewSendNoticeWorker(sender messaging.EmailSender, now func() time.Time) *SendNoticeWorker {
	return &SendNoticeWorker{sender: sender, now: now}
}

func (w *SendNoticeWorker) Work(ctx context.Context, job *river.Job[SendNoticeArgs]) error {
	// A link is not sent once the person may ask for another, whichever attempt finds it late.
	if noticedelivery.Expired(job.Args.RetryUntil, w.now()) {
		slog.WarnContext(ctx, "verification mail not sent before the person may ask again, cancelled",
			slog.Int64("job_id", job.ID), slog.Int("attempt", job.Attempt))
		return river.JobCancel(errors.New("send notice: the person may ask for another link"))
	}
	return sendNotice(ctx, w.sender, job.JobRow, job.Args.To, job.Args.Subject, job.Args.Text, !job.Args.RetryUntil.IsZero())
}

// sendNotice sends one Notice through the System sender and judges a failure as Notice delivery
// does (noticedelivery.Judge): a temporary one is retried, one the provider refuses for good ends the
// job and is logged as an error, and a verification Notice (verification true) alerts the operator
// when the sender is misconfigured.
func sendNotice(ctx context.Context, sender messaging.EmailSender, job *rivertype.JobRow, to, subject, text string, verification bool) error {
	var err error
	if sender == nil {
		err = fmt.Errorf("send notice: no system email sender configured: %w", messaging.ErrSenderConfiguration)
	} else {
		_, err = sender.Send(ctx, messaging.EmailMessage{Unsigned: true, To: to, Subject: subject, Text: text})
	}
	if err == nil {
		return nil
	}
	failure := noticedelivery.Judge(err, verification)
	if failure.AlertOperator {
		// The operator's alert: links requested after the sender is repaired go out.
		messaging.RecordVerificationSenderConfigurationFailure(ctx)
	}
	if failure.Cancel {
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

// SendNotifyNoticeArgs is a Notify's Notice to one Member (ADR 0125), through the System sender. It
// is a job of the Workspace and names the Contact the Notice is about, whose values its text holds:
// an Erasure deletes it while it is not sent (jobkind.SendNotifyNotice). It is unique on the event
// and the address, as every Notice is.
type SendNotifyNoticeArgs struct {
	jobkind.Workspace

	ContactID int64  `json:"contact_id"`
	EventID   string `json:"event_id" river:"unique"`
	To        string `json:"to" river:"unique"`
	Subject   string `json:"subject"`
	Text      string `json:"text"`
}

func (SendNotifyNoticeArgs) Kind() string { return jobkind.SendNotifyNotice.Kind }

func (SendNotifyNoticeArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// SendNotifyNoticeWorker sends a Notify's Notice through the System sender, as SendNoticeWorker
// sends the others: a send the provider refuses for good ends the job, a temporary failure is
// retried. Nothing waits for it: a Notify's Firing or Enrollment is done when the Notice is queued.
type SendNotifyNoticeWorker struct {
	river.WorkerDefaults[SendNotifyNoticeArgs]

	sender messaging.EmailSender
}

// NewSendNotifyNoticeWorker is the worker that sends the Notify Notices through sender.
func NewSendNotifyNoticeWorker(sender messaging.EmailSender) *SendNotifyNoticeWorker {
	return &SendNotifyNoticeWorker{sender: sender}
}

func (w *SendNotifyNoticeWorker) Work(ctx context.Context, job *river.Job[SendNotifyNoticeArgs]) error {
	return sendNotice(ctx, w.sender, job.JobRow, job.Args.To, job.Args.Subject, job.Args.Text, false)
}
