package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// The Notices (ADR 0105): every mail sphericon sends on its own behalf, through the System sender,
// reacts to a domain event. The Notices' consumer wants the events Notice delivery covers; its job
// asks Notice delivery for the Notices of the event and queues one send job per Notice, which calls
// Notice delivery to send it. A failed send is retried on its own, and a Notice queued again by a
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

// NoticeEventWorker turns an event into its Notices' send jobs.
type NoticeEventWorker struct {
	river.WorkerDefaults[NoticeEventArgs]

	notices  *noticedelivery.Module
	bus      *events.Bus
	registry *events.Registry
}

// NewNoticeEventWorker is the Notices' consumer's worker over Notice delivery.
func NewNoticeEventWorker(notices *noticedelivery.Module, bus *events.Bus) *NoticeEventWorker {
	return &NoticeEventWorker{notices: notices, bus: bus, registry: bus.Registry()}
}

func (w *NoticeEventWorker) Work(ctx context.Context, job *river.Job[NoticeEventArgs]) error {
	env := job.Args.Envelope
	ev, err := w.registry.Decode(env)
	if err != nil {
		return err
	}
	notices, err := w.notices.Issue(ctx, ev)
	if err != nil {
		return err
	}
	if len(notices) == 0 {
		return nil
	}
	send := func(n noticedelivery.Notice) river.JobArgs {
		if n.ContactID != 0 {
			// A Notice about a Contact holds the Contact's values: its job names the Workspace and the
			// Contact, which Notice delivery checks before it sends.
			return SendNotifyNoticeArgs{
				WorkspaceID: env.WorkspaceID, ContactID: n.ContactID, EventID: env.ID, To: n.To, Subject: n.Subject, Text: n.Text,
			}
		}
		return SendNoticeArgs{EventID: env.ID, To: n.To, Subject: n.Subject, Text: n.Text, RetryUntil: n.RetryUntil(env.RecordedAt)}
	}
	err = w.notices.QueueTold(ctx, ev, func(ctx context.Context, in events.InTx) error {
		if in == nil {
			return jobextension.QueueEach(ctx, notices, send)
		}
		for _, n := range notices {
			if err := w.bus.EnqueueIn(ctx, in, send(n), nil); err != nil {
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

// SendNoticeWorker sends a Notice through Notice delivery.
type SendNoticeWorker struct {
	river.WorkerDefaults[SendNoticeArgs]

	notices *noticedelivery.Module
}

// NewSendNoticeWorker is the worker that sends the Notices.
func NewSendNoticeWorker(notices *noticedelivery.Module) *SendNoticeWorker {
	return &SendNoticeWorker{notices: notices}
}

func (w *SendNoticeWorker) Work(ctx context.Context, job *river.Job[SendNoticeArgs]) error {
	return riverResult(w.notices.Send(ctx, noticedelivery.Message{
		EventID: job.Args.EventID, To: job.Args.To, Subject: job.Args.Subject, Text: job.Args.Text, RetryUntil: job.Args.RetryUntil,
	}, attemptOf(job.JobRow)))
}

// SendNotifyNoticeArgs is a Notify's Notice to one Member (ADR 0125), through the System sender. It
// is a job of the Workspace and names the Contact the Notice is about, whose values its text holds:
// Notice delivery sends nothing once it is erased (ADR 0021). It is unique on the event and the
// address, as every Notice is.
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

// SendNotifyNoticeWorker sends a Notify's Notice through Notice delivery. Nothing waits for it: a
// Notify's Firing or Enrollment is done when the Notice is queued.
type SendNotifyNoticeWorker struct {
	river.WorkerDefaults[SendNotifyNoticeArgs]

	notices *noticedelivery.Module
}

// NewSendNotifyNoticeWorker is the worker that sends the Notify Notices.
func NewSendNotifyNoticeWorker(notices *noticedelivery.Module) *SendNotifyNoticeWorker {
	return &SendNotifyNoticeWorker{notices: notices}
}

func (w *SendNotifyNoticeWorker) Work(ctx context.Context, job *river.Job[SendNotifyNoticeArgs]) error {
	return riverResult(w.notices.Send(ctx, noticedelivery.Message{
		EventID: job.Args.EventID, To: job.Args.To, Subject: job.Args.Subject, Text: job.Args.Text,
		WorkspaceID: job.Args.WorkspaceID, ContactID: job.Args.ContactID,
	}, attemptOf(job.JobRow)))
}
