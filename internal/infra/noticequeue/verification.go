// Package noticequeue locates and requeues original verification emails in River.
package noticequeue

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

const (
	// EventKind identifies jobs that turn requests into Notices.
	EventKind = "event_notice"
	// SendKind identifies jobs that deliver an original Notice through the System sender.
	SendKind = "send_notice"
)

// Verification identifies the User, the credential in the original mail and when its request
// was recorded, independently of when a worker issued the Notice.
type Verification struct {
	Token       string    `json:"token"`
	UserID      int64     `json:"user_id"`
	RequestedAt time.Time `json:"requested_at"`
}

// FailureMetadata records why the send stopped, without storing provider wording or credentials.
const FailureMetadata = "verification_notice_failure"

const (
	SenderConfiguration = "sender_configuration"
	RecipientRefused    = "recipient_refused"
)

// Outcome is a send's last recorded verification-specific stop.
func Outcome(metadata []byte) (string, error) {
	if len(metadata) == 0 {
		return "", nil
	}
	var stored struct {
		Failure string `json:"verification_notice_failure"`
	}
	if err := json.Unmarshal(metadata, &stored); err != nil {
		return "", fmt.Errorf("read verification mail outcome: %w", err)
	}
	return stored.Failure, nil
}

// VerificationSend is the selection data for one original mail. The queue keeps its body.
type VerificationSend struct {
	ID           int64              `json:"-"`
	State        rivertype.JobState `json:"-"`
	Failure      string             `json:"-"`
	EventID      string             `json:"event_id"`
	To           string             `json:"to"`
	Verification *Verification      `json:"verification"`
}

// Queue finds and reactivates original verification Notice jobs.
type Queue struct {
	db   *sql.DB
	jobs *river.Client[*sql.Tx]
}

func New(db *sql.DB, jobs *river.Client[*sql.Tx]) *Queue {
	return &Queue{db: db, jobs: jobs}
}

// VerificationSends reads the retained verification Notices, for one address or for the Instance.
func (q *Queue) VerificationSends(ctx context.Context, address string) ([]VerificationSend, error) {
	// raw sql: River's list has no built-in filters for fields in job args.
	params := river.NewJobListParams().Kinds(SendKind).Where("args -> 'verification' IS NOT NULL")
	if address != "" {
		// raw sql: River's list has no built-in filter for the Notice's recipient.
		params = params.Where("args ->> 'to' = @address", river.NamedArgs{"address": address})
	}
	var sends []VerificationSend
	for row, err := range q.list(ctx, params) {
		if err != nil {
			return nil, err
		}
		send := VerificationSend{ID: row.ID, State: row.State}
		if err := json.Unmarshal(row.EncodedArgs, &send); err != nil {
			return nil, fmt.Errorf("read verification mail job %d: %w", row.ID, err)
		}
		send.Failure, err = Outcome(row.Metadata)
		if err != nil {
			return nil, fmt.Errorf("verification mail job %d: %w", row.ID, err)
		}
		if send.Verification != nil {
			sends = append(sends, send)
		}
	}
	return sends, nil
}

// PendingVerificationRequests reads the address's deliverable verification requests whose
// consumer jobs may still issue a Notice.
func (q *Queue) PendingVerificationRequests(ctx context.Context, address string) iter.Seq2[events.Envelope, error] {
	// raw sql: River's list has no built-in filters for fields in an event's envelope.
	params := river.NewJobListParams().Kinds(EventKind).States(
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable,
		rivertype.JobStateRunning, rivertype.JobStateScheduled,
	).Where("args ->> 'name' = @name AND args -> 'data' ->> 'email' = @address AND args -> 'data' -> 'deliver' = 'true'::jsonb",
		river.NamedArgs{"name": events.NameUserVerificationRequested, "address": address})
	return func(yield func(events.Envelope, error) bool) {
		for row, err := range q.list(ctx, params) {
			if err != nil {
				yield(events.Envelope{}, err)
				return
			}
			var envelope events.Envelope
			if err := json.Unmarshal(row.EncodedArgs, &envelope); err != nil {
				yield(events.Envelope{}, fmt.Errorf("read verification request job %d: %w", row.ID, err))
				return
			}
			if !yield(envelope, nil) {
				return
			}
		}
	}
}

func (q *Queue) list(ctx context.Context, params *river.JobListParams) iter.Seq2[*rivertype.JobRow, error] {
	return func(yield func(*rivertype.JobRow, error) bool) {
		const pageSize = 100
		params := params.OrderBy(river.JobListOrderByID, river.SortOrderAsc).First(pageSize)
		for {
			page, err := q.jobs.JobList(ctx, params)
			if err != nil {
				yield(nil, err)
				return
			}
			for _, row := range page.Jobs {
				if !yield(row, nil) {
					return
				}
			}
			if len(page.Jobs) < pageSize {
				return
			}
			params = params.After(page.LastCursor)
		}
	}
}

// RetryBlocked locks the original job and rechecks the stop before reactivating it. River's
// unguarded retry also reopens completed jobs, which would allow concurrent recoveries to resend.
func (q *Queue) RetryBlocked(ctx context.Context, id int64) (queued bool, state rivertype.JobState, failure string, err error) {
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return false, "", "", err
	}
	defer func() { _ = tx.Rollback() }()

	// raw sql: River's JobGetTx cannot lock the job before its unconditional JobRetryTx.
	err = tx.QueryRowContext(ctx, `SELECT state, COALESCE(metadata ->> $2::text, '') FROM river_job WHERE id = $1 FOR UPDATE`,
		id, FailureMetadata).Scan(&state, &failure)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "", "", nil
	}
	if err != nil {
		return false, "", "", err
	}
	if state != rivertype.JobStateScheduled || failure != SenderConfiguration {
		return false, state, failure, nil
	}
	if _, err := q.jobs.JobRetryTx(ctx, tx, id); err != nil {
		return false, state, failure, err
	}
	return true, state, failure, tx.Commit()
}
