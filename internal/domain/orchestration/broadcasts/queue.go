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
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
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
	// paceLookback is how long ago the last queued send of an account may have gone and still set the
	// moment of the next: longer than the longest step, a second for a limit of one a second, times
	// the calls one send makes.
	paceLookback = time.Hour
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
	// step is between two calls at the Provider limit, zero when nothing limits them.
	step time.Duration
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
		return sendingAccount{name: fmt.Sprintf("channel/%s", ch)}, nil
	}
	if err != nil {
		return sendingAccount{}, fmt.Errorf("broadcasts: sending account: %w", err)
	}
	limits := providerlimit.EffectiveOf(integ).Limits()
	account := sendingAccount{name: fmt.Sprintf("integration/%d", integ.ID), integration: integ, connection: lo.FromPtr(integ.ConnectionID), perDay: limits.PerDay, step: limits.Interval()}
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
		last, next := tally.Last, time.Time{}
		if account.step > 0 {
			if last, next, err = lastPaced(ctx, ts, account, routes, now); err != nil {
				return err
			}
		}
		picks := places.Take(backlogs, last, tally, account.step, next, now)
		if len(picks) == 0 {
			return nil
		}
		queuedLast, err := d.enqueue(ctx, ts, account, rows, picks, now)
		if err != nil || account.step <= 0 {
			return err
		}
		return recordPace(ctx, ts, sending, queuedLast)
	})
}

// sendingThrough is the sending Broadcasts that go through the account, by id.
func sendingThrough(ctx context.Context, s *ent.Scoped, account sendingAccount, routes accounts) ([]*ent.Broadcast, error) {
	sending, err := s.Broadcast().Query().
		Where(broadcast.SendStateEQ(sendstate.Sending)).
		Order(ent.Asc(broadcast.FieldID)).
		Select(broadcast.FieldID, broadcast.FieldChannel, broadcast.FieldIntegrationID, broadcast.FieldHoldReason, broadcast.FieldUpdatedAt).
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
	room := places.Room(tally, account.step)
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
		calls, err := d.callsOf(ctx, s, account, b.Channel, due)
		if err != nil {
			return nil, nil, err
		}
		for i, r := range due {
			rows[r.ID] = r
			backlog.Candidates = append(backlog.Candidates, places.Candidate{Recipient: r.ID, From: lo.FromPtr(r.QueueAt), Calls: calls[i]})
		}
		backlogs = append(backlogs, backlog)
	}
	return backlogs, rows, nil
}

// lastPaced is the Broadcast whose send was queued last on the account's timeline and the moment the
// next send may go at the Provider limit. It is read from the Broadcasts, finished ones too, so the
// pace outlives the job that was queued last, and a restart.
func lastPaced(ctx context.Context, s *ent.Scoped, account sendingAccount, routes accounts, now time.Time) (int64, time.Time, error) {
	paced, err := s.Broadcast().Query().
		Where(broadcast.PacedAtGT(now.Add(-paceLookback))).
		Order(ent.Desc(broadcast.FieldPacedAt)).
		Select(broadcast.FieldID, broadcast.FieldChannel, broadcast.FieldIntegrationID, broadcast.FieldPacedAt, broadcast.FieldPacedCalls).
		All(ctx)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("broadcasts: the pace of the account: %w", err)
	}
	for _, b := range paced {
		of, err := routes.of(ctx, s, b)
		if err != nil {
			return 0, time.Time{}, err
		}
		if of.name == account.name {
			return b.ID, b.PacedAt.Add(time.Duration(lo.FromPtr(b.PacedCalls)) * account.step), nil
		}
	}
	return 0, time.Time{}, nil
}

// callsOf is the calls each of the recipients makes, read only where the pace needs them.
func (d *Delivery) callsOf(ctx context.Context, s *ent.Scoped, account sendingAccount, ch channels.Channel, recipients []*ent.BroadcastRecipient) ([]int, error) {
	if account.step <= 0 {
		return make([]int, len(recipients)), nil
	}
	return d.out.CallsPerContact(ctx, s, outboundmessages.CallsPerContactInput{
		Channel:    ch,
		Route:      outboundmessages.Route{Integration: account.integration},
		ContactIDs: lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }),
	})
}

// enqueue marks the picked recipients queued and inserts their jobs, in the transaction of s. It
// returns the last send queued of each Broadcast.
func (d *Delivery) enqueue(ctx context.Context, s *ent.Scoped, account sendingAccount, rows map[int64]*ent.BroadcastRecipient, picks []places.Pick, now time.Time) (map[int64]places.Pick, error) {
	metadata, err := json.Marshal(map[string]int64{placesMetadata: placesKey(s.WorkspaceID(), account.name)})
	if err != nil {
		return nil, err
	}
	ids := lo.Map(picks, func(p places.Pick, _ int) int64 { return p.Recipient })
	if err := s.BroadcastRecipient().Update().Where(broadcastrecipient.IDIn(ids...)).
		ClearQueueAt().
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("broadcasts: mark the recipients queued: %w", err)
	}
	last := map[int64]places.Pick{}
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
			return nil, fmt.Errorf("broadcasts: queue recipient %d: %w", p.Recipient, err)
		}
		if !p.At.Before(last[p.Broadcast].At) {
			last[p.Broadcast] = p
		}
	}
	return last, nil
}

// recordPace records on each Broadcast the last of its sends queued, from which the next one of the
// account is timed.
func recordPace(ctx context.Context, s *ent.Scoped, sending []*ent.Broadcast, last map[int64]places.Pick) error {
	for _, b := range sending {
		p, ok := last[b.ID]
		if !ok {
			continue
		}
		// The pace is no edit of the Broadcast, so its updated_at stays.
		if err := s.Broadcast().Update().Where(broadcast.ID(b.ID)).
			SetPacedAt(p.At).SetPacedCalls(p.Calls).SetUpdatedAt(b.UpdatedAt).
			Exec(ctx); err != nil {
			return fmt.Errorf("broadcasts: record the pace of broadcast %d: %w", b.ID, err)
		}
	}
	return nil
}
