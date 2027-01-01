package sendingplaces

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/places"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

const (
	// placesMetadata names, on a job, the places it takes: its account's in its queue (Queue.key).
	placesMetadata = "sending_places"
	// maxListed bounds the read of an account's jobs, which its places keep far below it.
	maxListed = 10_000
)

// Queue is a river queue of sends whose accounts have places in it.
type Queue struct {
	// Name is the river queue and Kind the kind of its jobs.
	Name string
	Kind string
	// Places sets the places of its accounts apart from those of the other queues. It is part of the key
	// on the jobs that stand in the queue, so it does not change.
	Places string
}

// ConnectionKey is the advisory lock under which the places of the Connection's account are filled.
func (q Queue) ConnectionKey(workspaceID, connectionID int64) int64 {
	return q.key(workspaceID, connectionName(connectionID))
}

func (q Queue) key(workspaceID int64, account string) int64 {
	return postgres.WorkspaceKey(q.Places+" "+account, workspaceID)
}

// Places counts the places of the sending accounts in one queue.
type Places struct {
	bus     *events.Bus
	queue   Queue
	now     func() time.Time
	carried carried
}

// New builds the places of the queue.
func New(bus *events.Bus, queue Queue, now func() time.Time) *Places {
	return &Places{bus: bus, queue: queue, now: now}
}

// LockIn makes the transaction s is bound to the one that counts and fills the account's places, until
// it ends: two jobs that end at once count them one after the other.
func (p *Places) LockIn(ctx context.Context, s *scoped.Scoped, account Account) error {
	return p.bus.LockIn(ctx, s, p.queue.key(s.WorkspaceID(), account.Name))
}

// JobsIn is the jobs that name the account's places and have not ended, in the order they were
// queued.
func (p *Places) JobsIn(ctx context.Context, s *scoped.Scoped, account Account) ([]*rivertype.JobRow, error) {
	filter, err := p.Metadata(s, account)
	if err != nil {
		return nil, err
	}
	// The queue narrows the read to its own jobs: without it the whole of river_job may be walked.
	rows, err := p.bus.JobsIn(ctx, s, river.NewJobListParams().
		Queues(p.queue.Name).
		Kinds(p.queue.Kind).
		States(rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable,
			rivertype.JobStateRunning, rivertype.JobStateScheduled).
		Metadata(string(filter)).
		OrderBy(river.JobListOrderByID, river.SortOrderAsc).
		First(maxListed))
	if err != nil {
		return nil, fmt.Errorf("sendingplaces: the jobs of the account: %w", err)
	}
	return rows, nil
}

// Metadata is what a job carries to take one of the account's places.
func (p *Places) Metadata(s *scoped.Scoped, account Account) (json.RawMessage, error) {
	return json.Marshal(map[string]int64{placesMetadata: p.queue.key(s.WorkspaceID(), account.Name)})
}

// Window is how many jobs the account queues now: its limit's window, or what its calls were seen to
// carry where that is less.
func (p *Places) Window(s *scoped.Scoped, account Account) int {
	return p.carried.window(p.queue.key(s.WorkspaceID(), account.Name), account.Window)
}

// Observe learns from what a send through route came to how much the account carries. The account is
// read only where it changes something: for a refusal, and for a send while some account is bounded. A
// failed read loses the observation and nothing else.
func (p *Places) Observe(ctx context.Context, s *scoped.Scoped, route Route, res outboundmessages.Result) {
	answered := res.Outcome == outboundmessages.Sent
	if !res.NoPlace && (!answered || !p.carried.bounded()) {
		return
	}
	account, err := accountOf(ctx, s, route)
	if err != nil {
		slog.WarnContext(ctx, "sending account not read", "error", err, "queue", p.queue.Name)
		return
	}
	p.carried.change(p.queue.key(s.WorkspaceID(), account.Name), func(c places.Carried) places.Carried {
		if res.NoPlace {
			return c.Refused(account.Window, p.now())
		}
		return c.Answered()
	})
}
