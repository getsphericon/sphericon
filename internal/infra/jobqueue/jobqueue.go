// Package jobqueue exposes the Instance's River queue to the Staff console.
package jobqueue

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var errJobNotFound = validation.NotFound("job: not found", i18n.ErrorsJobNotFound)
var errJobRunning = validation.Conflict("job: running jobs cannot be deleted", i18n.ErrorsJobRunning)
var errQueueNotFound = validation.NotFound("queue: not found", i18n.ErrorsJobQueueNotFound)

// Queue owns the reads and manual actions over the Instance job queue.
type Queue struct {
	client *river.Client[*sql.Tx]
}

func New(client *river.Client[*sql.Tx]) *Queue { return &Queue{client: client} }

type ListInput struct {
	Cursor string
	State  string
	Limit  int // Validated and defaulted by the Staff API.
}

// List returns jobs ordered by descending ID.
func (q *Queue) List(ctx context.Context, in ListInput) (pagination.CursorPage[*rivertype.JobRow], error) {
	cursor, ok := pagination.ParseIDCursor(in.Cursor)
	if !ok {
		return pagination.CursorPage[*rivertype.JobRow]{}, validation.InvalidReference("job: invalid cursor", i18n.ErrorsJobCursorInvalid).On(fieldname.Cursor)
	}

	params := river.NewJobListParams().OrderBy(river.JobListOrderByID, river.SortOrderDesc).First(in.Limit + 1)
	if cursor > 0 {
		params = params.After(river.JobListCursorFromJob(&rivertype.JobRow{ID: cursor}))
	}

	if in.State != "" {
		state := rivertype.JobState(in.State)
		if !slices.Contains(rivertype.JobStates(), state) {
			return pagination.CursorPage[*rivertype.JobRow]{}, validation.RefuseField(fieldname.State, "job: invalid state", i18n.ErrorsJobStateInvalid)
		}
		params = params.States(state)
	}

	result, err := q.client.JobList(ctx, params)
	if err != nil {
		return pagination.CursorPage[*rivertype.JobRow]{}, err
	}
	return pagination.Cursor(result.Jobs, in.Limit, in.Cursor, func(job *rivertype.JobRow) string {
		return pagination.IDCursor(job.ID)
	}), nil
}

func (q *Queue) Get(ctx context.Context, id int64) (*rivertype.JobRow, error) {
	row, err := q.client.JobGet(ctx, id)
	return row, jobError(err)
}

func (q *Queue) Retry(ctx context.Context, id int64) error {
	_, err := q.client.JobRetry(ctx, id)
	return jobError(err)
}

func (q *Queue) Cancel(ctx context.Context, id int64) error {
	_, err := q.client.JobCancel(ctx, id)
	return jobError(err)
}

func (q *Queue) Delete(ctx context.Context, id int64) error {
	_, err := q.client.JobDelete(ctx, id)
	if errors.Is(err, rivertype.ErrJobRunning) {
		return errJobRunning
	}
	return jobError(err)
}

func jobError(err error) error {
	if errors.Is(err, river.ErrNotFound) {
		return errJobNotFound
	}
	return err
}

func (q *Queue) Queues(ctx context.Context) ([]*rivertype.Queue, error) {
	result, err := q.client.QueueList(ctx, nil)
	if err != nil {
		return nil, err
	}
	return result.Queues, nil
}

func (q *Queue) Pause(ctx context.Context, name string) error {
	return queueError(q.client.QueuePause(ctx, name, nil))
}

func (q *Queue) Resume(ctx context.Context, name string) error {
	return queueError(q.client.QueueResume(ctx, name, nil))
}

func queueError(err error) error {
	if errors.Is(err, river.ErrNotFound) {
		return errQueueNotFound
	}
	return err
}
