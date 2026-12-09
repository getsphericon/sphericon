package noticedelivery

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"iter"
	"time"

	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/noticequeue"
)

// VerificationRecovery selects and requeues original Sign-up verification mail after the
// operator repairs the System sender (ADR 0223).
type VerificationRecovery struct {
	queue   *noticequeue.Queue
	notices *Module
}

func NewVerificationRecovery(queue *noticequeue.Queue, notices *Module) *VerificationRecovery {
	return &VerificationRecovery{queue: queue, notices: notices}
}

// VerificationRecoveryResult describes one affected original send without its credential or body.
type VerificationRecoveryResult struct {
	JobID   int64  `json:"job_id"`
	Address string `json:"address"`
	Outcome string `json:"outcome"`
}

// Recover retries only the latest applicable original verification mail per affected address.
// Each result is reported as it is decided, including when a later item fails.
func (r *VerificationRecovery) Recover(ctx context.Context) iter.Seq2[VerificationRecoveryResult, error] {
	return func(yield func(VerificationRecoveryResult, error) bool) {
		sends, err := r.queue.VerificationSends(ctx, "")
		if err != nil {
			yield(VerificationRecoveryResult{}, err)
			return
		}
		for _, send := range sends {
			if send.Failure == "" {
				continue
			}
			outcome := recordedOutcome(send.State, send.Failure)
			if outcome == "" {
				outcome, err = r.unsuitable(ctx, send)
				if err == nil && outcome == "" {
					outcome, err = r.requeue(ctx, send.ID)
				}
				if err != nil {
					yield(VerificationRecoveryResult{}, fmt.Errorf("recover verification mail job %d: %w", send.ID, err))
					return
				}
			}
			if !yield(VerificationRecoveryResult{JobID: send.ID, Address: send.To, Outcome: outcome}, nil) {
				return
			}
		}
	}
}

// VerificationDeliveryFailure distinguishes a recovery stop from a transient send error.
func VerificationDeliveryFailure(err error) string {
	switch {
	case errors.Is(err, messaging.ErrRefused), errors.Is(err, messaging.ErrSenderConfiguration):
		return noticequeue.SenderConfiguration
	case errors.Is(err, messaging.ErrMessageRefused), errors.Is(err, messaging.ErrRecipientRejected):
		return noticequeue.RecipientRefused
	default:
		return ""
	}
}

// CheckBeforeDelivery checks an original verification send that previously stopped. A request,
// address change or verification may have landed since the operator queued it again.
func (r *VerificationRecovery) CheckBeforeDelivery(ctx context.Context, send noticequeue.VerificationSend) (string, error) {
	switch send.Failure {
	case "":
		return "", nil
	case noticequeue.SenderConfiguration:
		return r.unsuitable(ctx, send)
	default:
		return send.Failure, nil
	}
}

func (r *VerificationRecovery) requeue(ctx context.Context, id int64) (string, error) {
	queued, state, failure, err := r.queue.RetryBlocked(ctx, id)
	if err != nil {
		return "", err
	}
	if queued {
		return "queued", nil
	}
	if state == "" {
		return "job_no_longer_retained", nil
	}
	return recordedOutcome(state, failure), nil
}

func recordedOutcome(state rivertype.JobState, failure string) string {
	if failure != noticequeue.SenderConfiguration {
		return failure
	}
	switch state {
	case rivertype.JobStateScheduled:
		return ""
	case rivertype.JobStateCancelled:
		return "cancelled"
	case rivertype.JobStateCompleted:
		return "already_recovered"
	case rivertype.JobStateDiscarded:
		return "attempts_exhausted"
	default:
		return "already_queued"
	}
}

func newerRequest(at time.Time, eventID string, send noticequeue.VerificationSend) bool {
	if n := at.Compare(send.Verification.RequestedAt); n != 0 {
		return n > 0
	}
	return cmp.Compare(eventID, send.EventID) > 0
}

func (r *VerificationRecovery) unsuitable(ctx context.Context, send noticequeue.VerificationSend) (string, error) {
	reason, err := r.checkLink(ctx, send)
	if reason != "" || err != nil {
		return reason, err
	}
	// Check the pending requests first. If one finishes issuing while recovery reads the
	// queue, its new Send Notice is already visible to the next read.
	pending, err := r.hasNewerRequest(ctx, send)
	if err != nil {
		return "", err
	}
	if pending {
		return "superseded", nil
	}
	others, err := r.queue.VerificationSends(ctx, send.To)
	if err != nil {
		return "", err
	}
	for _, newer := range others {
		if !newerRequest(newer.Verification.RequestedAt, newer.EventID, send) {
			continue
		}
		if newer.Failure == noticequeue.RecipientRefused {
			return "superseded", nil
		}
		reason, err := r.checkLink(ctx, newer)
		if err != nil {
			return "", err
		}
		if reason == "" {
			return "superseded", nil
		}
	}
	return "", nil
}

func (r *VerificationRecovery) hasNewerRequest(ctx context.Context, send noticequeue.VerificationSend) (bool, error) {
	for envelope, err := range r.queue.PendingVerificationRequests(ctx, send.To) {
		if err != nil {
			return false, err
		}
		if !newerRequest(envelope.RecordedAt, envelope.ID, send) {
			continue
		}
		event, err := events.Decode(envelope)
		if err != nil {
			return false, err
		}
		request, ok := event.(*events.LinkRequested)
		if !ok || request.UserID != send.Verification.UserID {
			continue
		}
		u, found, err := r.notices.user(ctx, request.UserID)
		if err != nil {
			return false, err
		}
		if found && !linkCopies[events.NameUserVerificationRequested].stale(u, request) {
			return true, nil
		}
	}
	return false, nil
}

func (r *VerificationRecovery) checkLink(ctx context.Context, send noticequeue.VerificationSend) (string, error) {
	v := send.Verification
	err := r.notices.links.CheckVerificationNotice(ctx, users.VerificationNoticeInput{Token: v.Token, UserID: v.UserID, Address: send.To})
	switch {
	case err == nil:
		return "", nil
	case errors.Is(err, users.ErrVerifyLinkUsed):
		return "already_verified", nil
	case errors.Is(err, users.ErrVerifyLinkStale):
		return "address_changed", nil
	case errors.Is(err, users.ErrVerifyLinkExpired):
		return "expired", nil
	case errors.Is(err, users.ErrVerifyLinkInvalid):
		return "superseded", nil
	default:
		return "", err
	}
}
