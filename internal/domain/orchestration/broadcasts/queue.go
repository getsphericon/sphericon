package broadcasts

// The backlog of a Broadcast is its recipient rows, and the queue holds jobs for a few of them at a
// time (ADR 0398). A recipient whose queue_at is set waits in the backlog for a job; filling an
// account's places takes the ones due, marks them queued and inserts their jobs in one transaction,
// under a lock of the account.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/samber/lo/mutable"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/places"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

const (
	// TopUpInterval is how often the places of every account are filled, whatever became of the jobs
	// that fill them as they end.
	TopUpInterval = 10 * time.Second
	// placesMetadata names, on a recipient job, the places it takes: its account's (placesKey).
	placesMetadata = "sending_places"
	// maxListed bounds the read of an account's jobs, which its places keep far below it.
	maxListed = 10_000
)

// SendRecipientArgs is one per-recipient send. BroadcastID names the recipient's Broadcast in the
// job's args; the delivery reads the Broadcast off the recipient row.
type SendRecipientArgs struct {
	jobkind.Workspace

	RecipientID int64 `json:"recipient_id"`
	BroadcastID int64 `json:"broadcast_id"`
}

func (SendRecipientArgs) Kind() string { return "send_broadcast_recipient" }

// InsertOpts puts a recipient's send in the broadcasts queue with RecipientAttempts. One job that
// will send is kept for a recipient by its row, which is marked queued in the transaction that
// inserts the job.
func (SendRecipientArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: Queue, MaxAttempts: RecipientAttempts}
}

// sendingAccount is what a Broadcast's sends go through, as the places are counted: the Connection,
// which owns the account and its Provider limit (ADR 0327), else the Integration. An Integration
// paced by its own per-second limit is an account of its own (ADR 0403).
type sendingAccount struct {
	name        string
	integration *ent.Integration
	// connection is the Integration's Connection, whose maximum per 24 hours its accounts share; zero
	// with none.
	connection int64
	// perDay is the Connection's maximum per 24 hours, nil with none.
	perDay *int
	// window is how many jobs the account queues (places.Window).
	window int
}

// ConnectionPlacesKey is the advisory lock under which the places of the Connection's account are
// filled.
func ConnectionPlacesKey(workspaceID, connectionID int64) int64 {
	return placesKey(workspaceID, fmt.Sprintf("connection/%d", connectionID))
}

func placesKey(workspaceID int64, account string) int64 {
	return postgres.WorkspaceKey("broadcast-places "+account, workspaceID)
}

// accountOf is the sending account of the Integration integrationID names on ch, else of ch's
// default. A route with none has a name of its own: its sends are held.
func accountOf(ctx context.Context, s *ent.Scoped, ch channels.Channel, integrationID *int64) (sendingAccount, error) {
	integ, err := integrations.NewRoutes().ForSend(ctx, s, ch, integrationID)
	if errors.Is(err, messaging.ErrNoProvider) {
		return sendingAccount{name: fmt.Sprintf("channel/%s", ch), window: places.PerAccount}, nil
	}
	if err != nil {
		return sendingAccount{}, fmt.Errorf("broadcasts: sending account: %w", err)
	}
	limits := providerlimit.EffectiveOf(integ).Limits()
	account := sendingAccount{name: fmt.Sprintf("integration/%d", integ.ID), integration: integ, connection: lo.FromPtr(integ.ConnectionID), perDay: limits.PerDay, window: places.Window(lo.FromPtr(limits.Rate()))}
	if account.connection != 0 && !limits.OwnRate() {
		account.name = fmt.Sprintf("connection/%d", account.connection)
	}
	return account, nil
}

// accounts reads the sending account of each route once.
type accounts map[accountRoute]sendingAccount

type accountRoute struct {
	channel     channels.Channel
	integration int64
}

func (a accounts) of(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (sendingAccount, error) {
	r := accountRoute{channel: b.Channel, integration: lo.FromPtr(b.IntegrationID)}
	found, ok := a[r]
	if ok {
		return found, nil
	}
	found, err := accountOf(ctx, s, b.Channel, b.IntegrationID)
	if err != nil {
		return sendingAccount{}, err
	}
	a[r] = found
	return found, nil
}

// TopUp fills the places of every account that has a recipient due in its backlog, in every
// Workspace: what a lost job left empty, and what became due with no job ending, a Local-time or a
// deferred recipient. The accounts are taken in a random order, so that where one run does not
// reach them all, none is always the one left out.
func (d *Delivery) TopUp(ctx context.Context, unscoped *ent.Unscoped) error {
	waiting, err := unscoped.Broadcast.Query().
		Where(broadcast.SendStateEQ(sendstate.Sending),
			broadcast.HasRecipientsWith(broadcastrecipient.QueueAtLTE(d.now().Add(places.Horizon)))).
		Select(broadcast.FieldID, broadcast.FieldWorkspaceID, broadcast.FieldChannel, broadcast.FieldIntegrationID).
		All(ctx)
	if err != nil {
		return fmt.Errorf("broadcasts: sending broadcasts: %w", err)
	}
	workspaces := map[int64]accounts{}
	filled := map[string]bool{}
	var failed []error
	mutable.Shuffle(waiting)
	for _, b := range waiting {
		if err := ctx.Err(); err != nil {
			return errors.Join(append(failed, err)...)
		}
		s := unscoped.Scoped(b.WorkspaceID)
		if workspaces[b.WorkspaceID] == nil {
			workspaces[b.WorkspaceID] = accounts{}
		}
		account, err := workspaces[b.WorkspaceID].of(ctx, s, b)
		key := fmt.Sprintf("%d/%s", b.WorkspaceID, account.name)
		if err == nil && !filled[key] {
			filled[key] = true
			err = d.fillAccount(ctx, s, account)
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("broadcast %d: %w", b.ID, err))
		}
	}
	return errors.Join(failed...)
}

// Fill fills the places of the sending account of Broadcast id, whose own recipients and those of the
// other Broadcasts of the account take turns at them.
func (d *Delivery) Fill(ctx context.Context, s *ent.Scoped, id int64) error {
	b, err := s.Broadcast().Query().Where(broadcast.ID(id)).
		Select(broadcast.FieldChannel, broadcast.FieldIntegrationID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load broadcast %d: %w", id, err)
	}
	account, err := accountOf(ctx, s, b.Channel, b.IntegrationID)
	if err != nil {
		return err
	}
	return d.fillAccount(ctx, s, account)
}

// fillAccount gathers what the places rule decides from (ADR 0398) and queues what it picks, in one
// transaction under the account's lock.
func (d *Delivery) fillAccount(ctx context.Context, s *ent.Scoped, account sendingAccount) error {
	return d.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		key := placesKey(ts.WorkspaceID(), account.name)
		// Two jobs that end at once count the places one after the other.
		if err := d.bus.LockIn(ctx, ts, key); err != nil {
			return err
		}
		routes := accounts{}
		sending, err := sendingThrough(ctx, ts, account, routes)
		if err != nil || len(sending) == 0 {
			return err
		}
		now := d.now()
		tally, err := d.tallyOf(ctx, ts, key, sending, now)
		if err != nil {
			return err
		}
		backlogs, rows, err := d.backlogsOf(ctx, ts, account, sending, tally, now)
		if err != nil || len(backlogs) == 0 {
			return err
		}
		picks := places.Take(backlogs, tally.Last, tally, d.carried.window(key, account.window), now)
		if len(picks) == 0 {
			return nil
		}
		return d.enqueue(ctx, ts, account, rows, picks, now)
	})
}

// sendingThrough is the sending Broadcasts that go through the account, by id.
func sendingThrough(ctx context.Context, s *ent.Scoped, account sendingAccount, routes accounts) ([]*ent.Broadcast, error) {
	sending, err := s.Broadcast().Query().
		Where(broadcast.SendStateEQ(sendstate.Sending)).
		Order(ent.Asc(broadcast.FieldID)).
		Select(broadcast.FieldID, broadcast.FieldChannel, broadcast.FieldIntegrationID, broadcast.FieldHoldReason).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("broadcasts: sending broadcasts: %w", err)
	}
	through := sending[:0]
	for _, b := range sending {
		of, err := routes.of(ctx, s, b)
		if err != nil {
			return nil, err
		}
		if of.name == account.name {
			through = append(through, b)
		}
	}
	return through, nil
}

// tallyOf counts the places the account's jobs hold.
func (d *Delivery) tallyOf(ctx context.Context, s *ent.Scoped, key int64, sending []*ent.Broadcast, now time.Time) (places.Tally, error) {
	filter, err := json.Marshal(map[string]int64{placesMetadata: key})
	if err != nil {
		return places.Tally{}, err
	}
	// The queue narrows the read to its own jobs: without it the whole of river_job may be walked.
	rows, err := d.bus.JobsIn(ctx, s, river.NewJobListParams().
		Queues(Queue).
		Kinds(SendRecipientArgs{}.Kind()).
		States(rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable,
			rivertype.JobStateRunning, rivertype.JobStateScheduled).
		Metadata(string(filter)).
		OrderBy(river.JobListOrderByID, river.SortOrderAsc).
		First(maxListed))
	if err != nil {
		return places.Tally{}, fmt.Errorf("broadcasts: the jobs of the account: %w", err)
	}
	args := make([]SendRecipientArgs, len(rows))
	for i, row := range rows {
		if err := json.Unmarshal(row.EncodedArgs, &args[i]); err != nil {
			return places.Tally{}, fmt.Errorf("broadcasts: job %d: %w", row.ID, err)
		}
	}
	undecided, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.IDIn(lo.Map(args, func(a SendRecipientArgs, _ int) int64 { return a.RecipientID })...),
			broadcastrecipient.QueueAtIsNil(), Pending()).
		Select(broadcastrecipient.FieldDeferralCause).
		All(ctx)
	if err != nil {
		return places.Tally{}, fmt.Errorf("broadcasts: the recipients of the account's jobs: %w", err)
	}
	recipients := lo.KeyBy(undecided, func(r *ent.BroadcastRecipient) int64 { return r.ID })
	jobs := make([]places.Job, len(rows))
	for i, row := range rows {
		recipient := recipients[args[i].RecipientID]
		jobs[i] = places.Job{
			Broadcast: args[i].BroadcastID, Recipient: args[i].RecipientID, Undecided: recipient != nil,
			Running: row.State == rivertype.JobStateRunning, AttemptedAt: lo.FromPtr(row.AttemptedAt), ScheduledAt: row.ScheduledAt,
		}
		if recipient != nil {
			jobs[i].Cause = lo.FromPtr(recipient.DeferralCause)
		}
	}
	open := lo.SliceToMap(sending, func(b *ent.Broadcast) (int64, bool) { return b.ID, b.HoldReason == nil })
	return places.Count(jobs, func(id int64) bool { return open[id] }, river.JobTimeoutDefault, now), nil
}

// backlogsOf reads the recipients that may be queued now, and their rows. A held Broadcast is read
// only for its probe: one held for a reason that lifts by itself and has no job. Nothing is read
// where the account has no room.
func (d *Delivery) backlogsOf(ctx context.Context, s *ent.Scoped, account sendingAccount, sending []*ent.Broadcast, tally places.Tally, now time.Time) ([]places.Backlog, map[int64]*ent.BroadcastRecipient, error) {
	var backlogs []places.Backlog
	rows := map[int64]*ent.BroadcastRecipient{}
	room := places.Room(tally, account.window)
	for _, b := range sending {
		backlog := places.Backlog{Broadcast: b.ID}
		limit := room
		if b.HoldReason != nil {
			if holdreason.IsReview(*b.HoldReason) || tally.Live[b.ID] {
				continue
			}
			backlog.Probe, limit = true, 1
		}
		if limit == 0 {
			continue
		}
		due, err := s.BroadcastRecipient().Query().
			Where(broadcastrecipient.BroadcastID(b.ID), broadcastrecipient.QueueAtLTE(now.Add(places.Horizon))).
			Order(ent.Asc(broadcastrecipient.FieldQueueAt), ent.Asc(broadcastrecipient.FieldID)).
			Limit(limit).
			ForUpdate(sql.WithLockAction(sql.SkipLocked)).
			All(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("broadcasts: backlog of broadcast %d: %w", b.ID, err)
		}
		if len(due) == 0 {
			continue
		}
		for _, r := range due {
			rows[r.ID] = r
			backlog.Candidates = append(backlog.Candidates, places.Candidate{Recipient: r.ID, From: lo.FromPtr(r.QueueAt)})
		}
		backlogs = append(backlogs, backlog)
	}
	return backlogs, rows, nil
}

// enqueue marks the picked recipients queued and inserts their jobs, in the transaction of s.
func (d *Delivery) enqueue(ctx context.Context, s *ent.Scoped, account sendingAccount, rows map[int64]*ent.BroadcastRecipient, picks []places.Pick, now time.Time) error {
	metadata, err := json.Marshal(map[string]int64{placesMetadata: placesKey(s.WorkspaceID(), account.name)})
	if err != nil {
		return err
	}
	ids := lo.Map(picks, func(p places.Pick, _ int) int64 { return p.Recipient })
	if err := s.BroadcastRecipient().Update().Where(broadcastrecipient.IDIn(ids...)).
		ClearQueueAt().
		Exec(ctx); err != nil {
		return fmt.Errorf("broadcasts: mark the recipients queued: %w", err)
	}
	for _, p := range picks {
		args := SendRecipientArgs{
			WorkspaceID: s.WorkspaceID(), RecipientID: p.Recipient, BroadcastID: rows[p.Recipient].BroadcastID,
		}
		opts := args.InsertOpts()
		// A job due now is given no time, and river stamps it with the database's: a time of this
		// process's clock, even a moment past the start of the transaction, would make it a
		// scheduled job, which waits for river's next pass of them.
		opts.Metadata = metadata
		if p.At.After(now) {
			opts.ScheduledAt = p.At
		}
		if err := d.bus.EnqueueIn(ctx, s, args, &opts); err != nil {
			return fmt.Errorf("broadcasts: queue recipient %d: %w", p.Recipient, err)
		}
	}
	return nil
}
