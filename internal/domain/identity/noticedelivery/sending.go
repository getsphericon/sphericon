package noticedelivery

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
)

// RetryUntil is when a send of n that failed for a while stops being tried: a verification Notice
// is not sent once the person may ask for another link (ADR 0229), counted from the event's
// recording. Zero for a Notice with no such end.
func (n Notice) RetryUntil(recordedAt time.Time) time.Time {
	if !n.Verification {
		return time.Time{}
	}
	return recordedAt.Add(throttle.VerificationInterval)
}

// Message is one issued Notice as it waits to be sent.
type Message struct {
	// EventID names the event the Notice answers, in the logs.
	EventID           string
	To, Subject, Text string
	// RetryUntil is Notice.RetryUntil: set for a verification Notice alone.
	RetryUntil time.Time
	// ContactID is Notice.ContactID and WorkspaceID the Contact's Workspace, both 0 for a Notice
	// about no Contact.
	WorkspaceID, ContactID int64
}

// Send sends m through the System sender: sphericon's own provider, never a Workspace's
// Integration, so the mail bypasses the Workspace's suppression and eligibility (ADR 0015).
//
// A Notice about a Contact erased since it was issued is done unsent (ADR 0021). A send the provider
// refuses for good ends the Notice: there is no Integration to hold, a retry is the same refusal,
// and the Instance's operator must look into it, so it is logged as an error. So does a send that
// may have gone out already. Any other failure is retried. A verification Notice also ends on a
// recipient refused and on a failure of the sender's configuration, which alerts the operator, and
// is not sent once the person may ask for another link (ADR 0229). An interrupted send
// (jobrun.Interrupted) ends nothing, unless it may have gone out already.
func (u *Module) Send(ctx context.Context, m Message, attempt jobrun.Attempt) jobrun.Outcome {
	verification := !m.RetryUntil.IsZero()
	// Whichever attempt finds it late.
	if verification && !u.now().Before(m.RetryUntil) {
		slog.WarnContext(ctx, "verification mail not sent before the person may ask again, cancelled",
			slog.String("event_id", m.EventID), slog.Int("attempt", attempt.Number))
		return jobrun.Outcome{Cancel: errors.New("send notice: the person may ask for another link")}
	}
	if m.ContactID != 0 {
		there, err := u.contactExists(ctx, m.WorkspaceID, m.ContactID)
		if err != nil || !there {
			return jobrun.Outcome{Err: err}
		}
	}
	err := u.deliver(ctx, m)
	if err == nil {
		return jobrun.Outcome{}
	}
	ambiguous := errors.Is(err, messaging.ErrAmbiguous)
	if interrupted, cause := jobrun.Interrupted(ctx, err); interrupted && !ambiguous {
		return jobrun.Outcome{Err: cause}
	}
	configuration := messaging.AccountRefused(err)
	if verification && configuration {
		// The operator's alert: links requested after the sender is repaired go out.
		messaging.RecordVerificationSenderConfigurationFailure(ctx)
	}
	refused := errors.Is(err, messaging.ErrRefused) || errors.Is(err, messaging.ErrMessageRefused) ||
		verification && (configuration || errors.Is(err, messaging.ErrRecipientRejected))
	if !ambiguous && !refused {
		return jobrun.Outcome{Err: err}
	}
	// The queue logs a cancel only at debug level.
	message := "notice refused by the system sender's provider, cancelled"
	if ambiguous {
		message = "system sender could not confirm notice delivery, cancelled"
	}
	slog.ErrorContext(ctx, message,
		slog.String("event_id", m.EventID), slog.Int("attempt", attempt.Number), slog.Any("error", err))
	return jobrun.Outcome{Cancel: err}
}

func (u *Module) deliver(ctx context.Context, m Message) error {
	if u.sender == nil {
		return fmt.Errorf("send notice: no system email sender configured: %w", messaging.ErrSenderConfiguration)
	}
	_, err := u.sender.Send(ctx, messaging.EmailMessage{To: m.To, Subject: m.Subject, Text: m.Text, Unsigned: true})
	return err
}

func (u *Module) contactExists(ctx context.Context, workspaceID, contactID int64) (bool, error) {
	exists, err := u.contacts.Exists(ctx, scoped.New(u.client, workspaceID), contactID)
	if err != nil {
		return false, fmt.Errorf("notice: find contact %d of workspace %d: %w", contactID, workspaceID, err)
	}
	return exists, nil
}
