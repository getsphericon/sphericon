package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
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

	ent      *ent.Unscoped
	notices  *noticedelivery.Module
	sender   messaging.EmailSender
	registry *events.Registry
}

// NewNoticeEventWorker is the Notices' consumer's worker over Notice delivery and the System
// sender (nil on an Instance with no outbound mail), finding the Contact a Notice is about through
// unscoped.
func NewNoticeEventWorker(unscoped *ent.Unscoped, notices *noticedelivery.Module, sender messaging.EmailSender, registry *events.Registry) *NoticeEventWorker {
	return &NoticeEventWorker{ent: unscoped, notices: notices, sender: sender, registry: registry}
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
	if notices, err = w.aboutLiveContacts(ctx, env.WorkspaceID, notices); err != nil {
		return err
	}
	err = jobextension.QueueEach(ctx, notices, func(n noticedelivery.Notice) river.JobArgs {
		switch n.Delivery {
		case noticedelivery.DeliveryAboutContact:
			// A Notice about a Contact holds the Contact's values: its job names the Workspace and the
			// Contact, whose erasure it checks for before it sends.
			return SendNotifyNoticeArgs{
				WorkspaceID: env.WorkspaceID, ContactID: n.ContactID, EventID: env.ID, To: n.To, Subject: n.Subject, Text: n.Text,
			}
		case noticedelivery.DeliveryPlain:
		}
		return SendNoticeArgs{EventID: env.ID, To: n.To, Subject: n.Subject, Text: n.Text, RetryUntil: n.RetryUntil(env.RecordedAt)}
	})
	if err != nil {
		return fmt.Errorf("queue the notices of %q: %w", env.Name, err)
	}
	return nil
}

// aboutLiveContacts drops the Notices about a Contact that is gone, erased since the event was
// published: nothing about an erased Contact is queued (ADR 0021). A Notice about no Contact stays.
func (w *NoticeEventWorker) aboutLiveContacts(ctx context.Context, workspaceID int64, notices []noticedelivery.Notice) ([]noticedelivery.Notice, error) {
	live := make(map[int64]bool)
	kept := notices[:0]
	for _, n := range notices {
		if n.Delivery == noticedelivery.DeliveryAboutContact {
			exists, seen := live[n.ContactID]
			if !seen {
				s, err := contactScope(ctx, w.ent, n.ContactID, workspaceID)
				if err != nil {
					return nil, err
				}
				exists = s != nil
				live[n.ContactID] = exists
			}
			if !exists {
				continue
			}
		}
		kept = append(kept, n)
	}
	return kept, nil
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
	message := messaging.EmailMessage{To: job.Args.To, Subject: job.Args.Subject, Text: job.Args.Text}
	return sendNotice(ctx, w.sender, job.JobRow, message, !job.Args.RetryUntil.IsZero())
}

// sendNotice retries temporary failures. A permanent refusal or an unconfirmed
// send ends the job. If the sender is misconfigured, a verification Notice
// alerts the operator.
func sendNotice(ctx context.Context, sender messaging.EmailSender, job *rivertype.JobRow, email messaging.EmailMessage, verification bool) error {
	var err error
	if sender == nil {
		err = fmt.Errorf("send notice: no system email sender configured: %w", messaging.ErrSenderConfiguration)
	} else {
		email.Unsigned = true
		_, err = sender.Send(ctx, email)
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
		message := "notice refused by the system sender's provider, cancelled"
		if errors.Is(err, messaging.ErrAmbiguous) {
			message = "system sender could not confirm notice delivery, cancelled"
		}
		slog.ErrorContext(ctx, message,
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
// its worker loads the Contact first and sends nothing once it is erased (ADR 0021). It is unique on
// the event and the address, as every Notice is.
type SendNotifyNoticeArgs struct {
	jobkind.Workspace

	ContactID int64  `json:"contact_id"`
	EventID   string `json:"event_id" river:"unique"`
	To        string `json:"to" river:"unique"`
	Subject   string `json:"subject"`
	Text      string `json:"text"`
}

func (SendNotifyNoticeArgs) Kind() string { return "send_notify_notice" }

func (SendNotifyNoticeArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// SendNotifyNoticeWorker sends a Notify's Notice through the System sender, as SendNoticeWorker
// sends the others: a send the provider refuses for good ends the job, a temporary failure is
// retried. Nothing waits for it: a Notify's Firing or Enrollment is done when the Notice is queued.
// A Notice whose Contact is gone, erased since the Notice was queued, ends unsent.
type SendNotifyNoticeWorker struct {
	river.WorkerDefaults[SendNotifyNoticeArgs]

	ent    *ent.Unscoped
	sender messaging.EmailSender
}

// NewSendNotifyNoticeWorker is the worker that sends the Notify Notices through sender, after it
// finds their Contact through unscoped.
func NewSendNotifyNoticeWorker(unscoped *ent.Unscoped, sender messaging.EmailSender) *SendNotifyNoticeWorker {
	return &SendNotifyNoticeWorker{ent: unscoped, sender: sender}
}

func (w *SendNotifyNoticeWorker) Work(ctx context.Context, job *river.Job[SendNotifyNoticeArgs]) error {
	s, err := contactScope(ctx, w.ent, job.Args.ContactID, job.Args.WorkspaceID)
	if err != nil || s == nil {
		return err // the Contact was erased after the Notice was queued: nothing about it is sent
	}
	message := messaging.EmailMessage{To: job.Args.To, Subject: job.Args.Subject, Text: job.Args.Text}
	return sendNotice(ctx, w.sender, job.JobRow, message, false)
}
