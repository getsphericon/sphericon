package noticedelivery

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/noticequeue"
)

// VerificationRecovery selects and requeues original Sign-up verification mail after the
// operator repairs the System sender (ADR 0223).
type VerificationRecovery struct {
	queue *noticequeue.Queue
	links *users.Links
}

func NewVerificationRecovery(queue *noticequeue.Queue, links *users.Links) *VerificationRecovery {
	return &VerificationRecovery{queue: queue, links: links}
}

// VerificationRecoveryResult describes one affected original send without its credential or body.
type VerificationRecoveryResult struct {
	JobID   int64  `json:"job_id"`
	Address string `json:"address"`
	Outcome string `json:"outcome"`
}

// Recover retries only the latest applicable original verification mail per affected address.
// Each result is reported as it is decided, including when a later item fails.
func (r *VerificationRecovery) Recover(ctx context.Context, report func(VerificationRecoveryResult) error) error {
	sends, err := r.queue.VerificationSends(ctx, "")
	if err != nil {
		return err
	}
	byAddress := make(map[string][]noticequeue.VerificationSend)
	for _, send := range sends {
		byAddress[send.To] = append(byAddress[send.To], send)
	}
	for _, send := range sends {
		if send.Failure == "" {
			continue
		}
		outcome := recordedOutcome(send.State, send.Failure)
		if outcome == "" {
			outcome, err = r.unsuitable(ctx, send, byAddress[send.To])
			if err == nil && outcome == "" {
				outcome, err = r.requeue(ctx, send.ID)
			}
			if err != nil {
				return fmt.Errorf("recover verification mail job %d: %w", send.ID, err)
			}
		}
		if err := report(VerificationRecoveryResult{JobID: send.ID, Address: send.To, Outcome: outcome}); err != nil {
			return err
		}
	}
	return nil
}

// CheckBeforeRetry checks again at the send boundary. A new request, address change or
// verification could land between the operator's action and the worker starting.
func (r *VerificationRecovery) CheckBeforeRetry(ctx context.Context, send noticequeue.VerificationSend) (string, error) {
	others, err := r.queue.VerificationSends(ctx, send.To)
	if err != nil {
		return "", err
	}
	return r.unsuitable(ctx, send, others)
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

func compareRequests(a, b noticequeue.VerificationSend) int {
	if n := a.Verification.RequestedAt.Compare(b.Verification.RequestedAt); n != 0 {
		return n
	}
	return cmp.Compare(a.EventID, b.EventID)
}

func (r *VerificationRecovery) unsuitable(ctx context.Context, send noticequeue.VerificationSend, others []noticequeue.VerificationSend) (string, error) {
	reason, err := r.checkLink(ctx, send)
	if reason != "" || err != nil {
		return reason, err
	}
	for _, newer := range others {
		if compareRequests(newer, send) <= 0 {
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

func (r *VerificationRecovery) checkLink(ctx context.Context, send noticequeue.VerificationSend) (string, error) {
	v := send.Verification
	err := r.links.CheckVerificationNotice(ctx, v.Token, v.UserID, send.To)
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
