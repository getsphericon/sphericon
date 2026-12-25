package broadcasts

// The backlog of a Broadcast is its recipient rows, and the queue holds jobs for a few of them at a
// time (ADR 0397). A recipient whose queue_at is set waits in the backlog for a job; filling an
// account's places takes the ones due, marks them queued and inserts their jobs in one transaction,
// under a lock of the account.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

const (
	// placesPerAccount is how many recipient jobs of one sending account stand in the queue at once:
	// twice the calls a replica makes at once to an account, so that a place is never idle while the
	// next job is queued (ADR 0397).
	placesPerAccount = 4
	// TopUpInterval is how often the places of every account are filled, whatever became of the jobs
	// that fill them as they end.
	TopUpInterval = 10 * time.Second
	// paceHorizon is how far ahead a send through a route with a Provider limit is queued at its
	// pace: twice how often river makes a scheduled job available.
	paceHorizon = 10 * time.Second
	// maxPaced is the most jobs an account holds for a later moment, beside its places, so that a
	// high Provider limit does not queue a backlog of its own.
	maxPaced = 100
	// shortSleep is the longest a job sleeps and keeps its place when no limit of its account is
	// what it waits for: a Hold puts it to sleep for longer (sendpolicy.HoldBackoff).
	shortSleep = time.Minute
	// accountMetadata names, on a recipient job, the sending account whose place it takes.
	accountMetadata = "sending_account"
	// maxListed bounds the read of an account's jobs, which its places keep far below it.
	maxListed = 10_000
)

// SendRecipientArgs is one per-recipient send. BroadcastID names the recipient's Broadcast in the
// job's args; the delivery reads the Broadcast off the recipient row.
type SendRecipientArgs struct {
	jobkind.Workspace

	RecipientID int64 `json:"recipient_id"`
	BroadcastID int64 `json:"broadcast_id"`
	// Calls is how many calls to the provider the send makes, which the pace of the next one reads;
	// set when the route has a Provider limit.
	Calls int `json:"calls,omitempty"`
}

func (SendRecipientArgs) Kind() string { return "send_broadcast_recipient" }

// InsertOpts puts a recipient's send in the broadcasts queue with RecipientAttempts. One job per
// recipient is kept by the recipient's row, which is marked queued in the transaction that inserts
// the job.
func (SendRecipientArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: Queue, MaxAttempts: RecipientAttempts}
}

// sendingAccount is what a Broadcast's sends go through, as the places are counted: the Connection,
// which owns the account and its Provider limit (ADR 0327), else the Integration.
type sendingAccount struct {
	key         string
	integration *ent.Integration
	// interval is the step between two sends at the Provider limit, zero when nothing limits them.
	interval time.Duration
}

// accountOf is the sending account of the Integration integrationID names on ch, else of ch's
// default. A route with none has a key of its own: its sends are held.
func accountOf(ctx context.Context, s *ent.Scoped, ch channels.Channel, integrationID *int64) (sendingAccount, error) {
	integ, err := integrations.NewRoutes().ForSend(ctx, s, ch, integrationID)
	if errors.Is(err, messaging.ErrNoProvider) {
		return sendingAccount{key: fmt.Sprintf("%d/%s", s.WorkspaceID(), ch)}, nil
	}
	if err != nil {
		return sendingAccount{}, fmt.Errorf("broadcasts: sending account: %w", err)
	}
	key := fmt.Sprintf("%d/integration/%d", s.WorkspaceID(), integ.ID)
	if integ.ConnectionID != nil {
		key = fmt.Sprintf("%d/connection/%d", s.WorkspaceID(), *integ.ConnectionID)
	}
	return sendingAccount{key: key, integration: integ, interval: providerlimit.EffectiveOf(integ).Limits().Interval()}, nil
}

// TopUp fills the places of every account a sending Broadcast goes through, in every Workspace: what
// a lost job left empty, and what became due with no job ending, a Local-time or a deferred
// recipient.
func (d *Delivery) TopUp(ctx context.Context, unscoped *ent.Unscoped) error {
	sending, err := unscoped.Broadcast.Query().
		Where(broadcast.SendStateEQ(sendstate.Sending)).
		Select(broadcast.FieldID, broadcast.FieldWorkspaceID, broadcast.FieldChannel, broadcast.FieldIntegrationID).
		All(ctx)
	if err != nil {
		return fmt.Errorf("broadcasts: sending broadcasts: %w", err)
	}
	filled := map[string]bool{}
	var failed []error
	for _, b := range sending {
		s := unscoped.Scoped(b.WorkspaceID)
		account, err := accountOf(ctx, s, b.Channel, b.IntegrationID)
		if err == nil && !filled[account.key] {
			filled[account.key] = true
			err = d.fillAccount(ctx, s, account)
		}
		if err != nil {
			failed = append(failed, fmt.Errorf("broadcast %d: %w", b.ID, err))
		}
	}
	return errors.Join(failed...)
}

// fill fills the places of the sending account of Broadcast id, whose own recipients and those of the
// other Broadcasts of the account take turns at them.
func (d *Delivery) fill(ctx context.Context, s *ent.Scoped, id int64) error {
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

func (d *Delivery) fillAccount(ctx context.Context, s *ent.Scoped, account sendingAccount) error {
	return d.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		// Two jobs that end at once count the places one after the other.
		if err := d.bus.LockIn(ctx, ts, postgres.WorkspaceKey("broadcast-places "+account.key, ts.WorkspaceID())); err != nil {
			return err
		}
		sending, err := sendingThrough(ctx, ts, account)
		if err != nil || len(sending) == 0 {
			return err
		}
		places, err := d.placesOf(ctx, ts, account, sending)
		if err != nil {
			return err
		}
		now := d.now()
		taken, err := d.take(ctx, ts, account, sending, places, now)
		if err != nil || len(taken) == 0 {
			return err
		}
		return d.enqueue(ctx, ts, account, taken, now)
	})
}

// sendingThrough is the sending Broadcasts that go through the account, by id.
func sendingThrough(ctx context.Context, s *ent.Scoped, account sendingAccount) ([]*ent.Broadcast, error) {
	sending, err := s.Broadcast().Query().
		Where(broadcast.SendStateEQ(sendstate.Sending)).
		Order(ent.Asc(broadcast.FieldID)).
		Select(broadcast.FieldID, broadcast.FieldChannel, broadcast.FieldIntegrationID, broadcast.FieldHoldReason).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("broadcasts: sending broadcasts: %w", err)
	}
	type route struct {
		channel     channels.Channel
		integration int64
	}
	keys := map[route]string{}
	through := sending[:0]
	for _, b := range sending {
		r := route{channel: b.Channel, integration: lo.FromPtr(b.IntegrationID)}
		key, seen := keys[r]
		if !seen {
			of, err := accountOf(ctx, s, b.Channel, b.IntegrationID)
			if err != nil {
				return nil, err
			}
			key, keys[r] = of.key, of.key
		}
		if key == account.key {
			through = append(through, b)
		}
	}
	return through, nil
}

// places is what an account's queued jobs hold.
type places struct {
	// taken counts the jobs that hold a place, ready those of them that are due.
	taken, ready int
	// paced is the moment the next send may go at the Provider limit, after the last one queued.
	paced time.Time
	// last is the Broadcast of the job queued last, after which the turns go on.
	last int64
	// queued names the Broadcasts that have a job, whether it holds a place or not.
	queued map[int64]bool
}

// placesOf reads the places the account's jobs hold. A job holds one while its recipient is still to
// be sent to and it runs or will run soon. A job holds none once its recipient is decided or given
// back to the backlog, while its Broadcast is held, while it sleeps long for no limit of the account
// (a wait of the recipient's own, a Hold), and once it has run for longer than a job may, which only
// the job of a process that died does.
func (d *Delivery) placesOf(ctx context.Context, s *ent.Scoped, account sendingAccount, sending []*ent.Broadcast) (places, error) {
	filter, err := json.Marshal(map[string]string{accountMetadata: account.key})
	if err != nil {
		return places{}, err
	}
	rows, err := d.bus.JobsIn(ctx, s, river.NewJobListParams().
		Kinds(SendRecipientArgs{}.Kind()).
		States(rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable,
			rivertype.JobStateRunning, rivertype.JobStateScheduled).
		Metadata(string(filter)).
		OrderBy(river.JobListOrderByID, river.SortOrderAsc).
		First(maxListed))
	if err != nil {
		return places{}, fmt.Errorf("broadcasts: the jobs of the account: %w", err)
	}
	found := places{queued: map[int64]bool{}}
	args := make([]SendRecipientArgs, len(rows))
	for i, row := range rows {
		if err := json.Unmarshal(row.EncodedArgs, &args[i]); err != nil {
			return places{}, fmt.Errorf("broadcasts: job %d: %w", row.ID, err)
		}
		found.queued[args[i].BroadcastID] = true
		found.last = args[i].BroadcastID
	}
	waiting, err := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.IDIn(lo.Map(args, func(a SendRecipientArgs, _ int) int64 { return a.RecipientID })...),
			broadcastrecipient.QueueAtIsNil(), Pending()).
		Select(broadcastrecipient.FieldDeferralCause).
		All(ctx)
	if err != nil {
		return places{}, fmt.Errorf("broadcasts: the recipients of the account's jobs: %w", err)
	}
	causes := make(map[int64]*deferralcause.Cause, len(waiting))
	for _, r := range waiting {
		causes[r.ID] = r.DeferralCause
	}
	open := lo.SliceToMap(sending, func(b *ent.Broadcast) (int64, bool) { return b.ID, b.HoldReason == nil })
	now := d.now()
	counted := map[int64]bool{}
	for i, row := range rows {
		id := args[i].RecipientID
		cause, pending := causes[id]
		if !pending || counted[id] || !open[args[i].BroadcastID] || !holdsPlace(row, cause, now) {
			continue
		}
		counted[id] = true
		found.taken++
		if !row.ScheduledAt.After(now) {
			found.ready++
		}
		if next := row.ScheduledAt.Add(time.Duration(args[i].Calls) * account.interval); next.After(found.paced) {
			found.paced = next
		}
	}
	return found, nil
}

// holdsPlace says whether the job row, whose recipient was last put off for cause, holds a place at
// now. A job that runs soon does, whatever an earlier wait was for.
func holdsPlace(row *rivertype.JobRow, cause *deferralcause.Cause, now time.Time) bool {
	if row.State == rivertype.JobStateRunning {
		return row.AttemptedAt == nil || now.Sub(*row.AttemptedAt) < river.JobTimeoutDefault
	}
	return row.ScheduledAt.Sub(now) <= shortSleep || cause != nil && ofTheAccount(*cause)
}

// ofTheAccount says whether a Deferral of the cause waits for a limit every send of the account
// meets, and not for one of the recipient's own.
func ofTheAccount(cause deferralcause.Cause) bool {
	switch cause {
	case deferralcause.ProviderLimit, deferralcause.SendCap, deferralcause.SlowDown:
		return true
	case deferralcause.SendingWindow, deferralcause.FrequencyCap:
	}
	return false
}

// queuedSend is a recipient taken out of the backlog, and the moment its job is to run at.
type queuedSend struct {
	recipient *ent.BroadcastRecipient
	at        time.Time
	calls     int
}

// backlog is the recipients of one Broadcast due for a job, the ones waiting longest first.
type backlog struct {
	due   []*ent.BroadcastRecipient
	calls []int
}

// take picks the recipients the account has places for, one Broadcast after another, starting after
// the one whose job was queued last. A held Broadcast takes no place: one held for a reason that lifts
// by itself keeps one job, which asks again, and one that waits for a person keeps none.
func (d *Delivery) take(ctx context.Context, s *ent.Scoped, account sendingAccount, sending []*ent.Broadcast, held places, now time.Time) ([]queuedSend, error) {
	ahead := 0
	if account.interval > 0 {
		ahead = int(min((paceHorizon+account.interval-1)/account.interval, maxPaced))
	}
	var taken []queuedSend
	var backlogs []*backlog
	turn := slices.IndexFunc(sending, func(b *ent.Broadcast) bool { return b.ID > held.last })
	turn = max(turn, 0)
	for _, b := range append(slices.Clone(sending[turn:]), sending[:turn]...) {
		limit := placesPerAccount + ahead
		if b.HoldReason != nil {
			if holdreason.IsReview(*b.HoldReason) || held.queued[b.ID] {
				continue
			}
			limit = 1
		}
		due, err := s.BroadcastRecipient().Query().
			Where(broadcastrecipient.BroadcastID(b.ID), broadcastrecipient.QueueAtLTE(now.Add(paceHorizon))).
			Order(ent.Asc(broadcastrecipient.FieldQueueAt), ent.Asc(broadcastrecipient.FieldID)).
			Limit(limit).
			ForUpdate(sql.WithLockAction(sql.SkipLocked)).
			All(ctx)
		if err != nil {
			return nil, fmt.Errorf("broadcasts: backlog of broadcast %d: %w", b.ID, err)
		}
		if len(due) == 0 {
			continue
		}
		calls, err := d.callsOf(ctx, s, account, b.Channel, due)
		if err != nil {
			return nil, err
		}
		if b.HoldReason != nil {
			taken = append(taken, queuedSend{recipient: due[0], at: now, calls: calls[0]})
			continue
		}
		backlogs = append(backlogs, &backlog{due: due, calls: calls})
	}
	next := held.paced
	for more := true; more; {
		more = false
		for _, q := range backlogs {
			if len(q.due) == 0 {
				continue
			}
			at := lo.Latest(now, lo.FromPtr(q.due[0].QueueAt))
			if account.interval > 0 {
				at = lo.Latest(at, next)
			}
			later := at.After(now)
			free := held.taken < placesPerAccount ||
				later && held.ready < placesPerAccount && held.taken < placesPerAccount+ahead
			if !free || at.Sub(now) > paceHorizon {
				continue
			}
			send := queuedSend{recipient: q.due[0], at: at, calls: q.calls[0]}
			taken = append(taken, send)
			held.taken++
			if !later {
				held.ready++
			}
			next = at.Add(time.Duration(send.calls) * account.interval)
			q.due, q.calls, more = q.due[1:], q.calls[1:], true
		}
	}
	return taken, nil
}

// callsOf is the calls each of the recipients makes, read only where the pace needs them.
func (d *Delivery) callsOf(ctx context.Context, s *ent.Scoped, account sendingAccount, ch channels.Channel, recipients []*ent.BroadcastRecipient) ([]int, error) {
	if account.interval <= 0 {
		return make([]int, len(recipients)), nil
	}
	return d.out.CallsPerContact(ctx, s, outboundmessages.CallsPerContactInput{
		Channel:    ch,
		Route:      outboundmessages.Route{Integration: account.integration},
		ContactIDs: lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }),
	})
}

// enqueue marks the recipients queued and inserts their jobs, in the transaction of s.
func (d *Delivery) enqueue(ctx context.Context, s *ent.Scoped, account sendingAccount, taken []queuedSend, now time.Time) error {
	metadata, err := json.Marshal(map[string]string{accountMetadata: account.key})
	if err != nil {
		return err
	}
	ids := lo.Map(taken, func(q queuedSend, _ int) int64 { return q.recipient.ID })
	if err := s.BroadcastRecipient().Update().Where(broadcastrecipient.IDIn(ids...)).
		ClearQueueAt().
		Exec(ctx); err != nil {
		return fmt.Errorf("broadcasts: mark the recipients queued: %w", err)
	}
	for _, q := range taken {
		args := SendRecipientArgs{
			WorkspaceID: s.WorkspaceID(), RecipientID: q.recipient.ID, BroadcastID: q.recipient.BroadcastID, Calls: q.calls,
		}
		opts := args.InsertOpts()
		// A job due now is given no time, and river stamps it with the database's: a time of this
		// process's clock, even a moment past the start of the transaction, would make it a
		// scheduled job, which waits for river's next pass of them.
		opts.Metadata = metadata
		if q.at.After(now) {
			opts.ScheduledAt = q.at
		}
		if err := d.bus.EnqueueIn(ctx, s, args, &opts); err != nil {
			return fmt.Errorf("broadcasts: queue recipient %d: %w", q.recipient.ID, err)
		}
	}
	return nil
}
