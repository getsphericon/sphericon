// Package providerlimit enforces the send limits a message spends from (no Redis): a Connection's
// Provider limit (ADR 0023, ADR 0327), a token bucket per second and a maximum per 24 hours, in one
// connection_limiters row per Connection and shared by every Integration through it; the per-second
// limit of one Integration whose Provider reports it (ADR 0403), in one integration_limiters row;
// and its Workspace's Send cap (ADR 0067), a maximum per 24 hours in one send_cap_limiters row. A
// reservation locks the rows that apply, the Workspace's, then the Connection's, then the
// Integration's, and spends from all of them or from none. A message short of a rate by a moment takes
// its slot and is told how long to wait for it (ADR 0409). A denial reports how long until capacity
// returns and which limit is short. A message that certainly did not go out is taken off the maximums
// per 24 hours again (GiveBack), and its slot under the rates is given back unless the provider was
// called.
//
// What a maximum per 24 hours lets out is the rule of dailylimit (ADR 0406), and what a rate per second
// does that of ratebucket: this package reads the row under its lock, asks the rules and writes the result. The rows store what went out and not the
// limits, which are passed in on every call, so a changed one takes effect at once.
//
// A per-second bucket stores the messages it holds (tokens), NULL when full. Its capacity is a tenth
// of a second of its ceiling, at least one message. The balance is never rescaled: the time since the
// last write refills at the ceiling in force at the call, so a debt stays the same number of
// messages. A bucket with no limit is kept full.
package providerlimit

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/ent/integrationlimiter"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/sendcaplimiter"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ratebucket"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// Limits are the ceilings a send through one Integration is held to; a nil field is not limited.
type Limits struct {
	// PerSecond and PerDay are the Connection's ceilings.
	PerSecond *int
	PerDay    *int
	// IntegrationPerSecond is the limit of the Integration alone, under its Connection's (ADR
	// 0403): the one its Provider reports for that route.
	IntegrationPerSecond *int
}

// Any reports whether at least one of the Connection's ceilings is set.
func (l Limits) Any() bool { return l.PerSecond != nil || l.PerDay != nil }

// Rate is the per-second ceiling a stream through the Integration goes at, the lower of its own and
// its Connection's; nil when neither is set.
func (l Limits) Rate() *int {
	if l.PerSecond == nil || (l.IntegrationPerSecond != nil && *l.IntegrationPerSecond < *l.PerSecond) {
		return l.IntegrationPerSecond
	}
	return l.PerSecond
}

// OwnRate reports whether a stream through the Integration is paced by the Integration's own
// per-second limit: it has one, and its Connection has none or a higher one. Such Integrations send
// each at their own rate, together within the Connection's.
func (l Limits) OwnRate() bool {
	return l.IntegrationPerSecond != nil && (l.PerSecond == nil || *l.PerSecond > *l.IntegrationPerSecond)
}

// Interval is the spacing that keeps a stream of messages within the per-second ceilings, zero when
// there is none. The maximum per 24 hours is no pace: messages go at the rate until it is spent (ADR
// 0406).
func (l Limits) Interval() time.Duration {
	rate := l.Rate()
	if rate == nil || *rate <= 0 {
		return 0
	}
	return time.Second / time.Duration(*rate)
}

// Reservation is what one message spends from: the Provider limit of its Connection, the limit of
// its Integration and the Send cap of its Workspace (the scope's).
type Reservation struct {
	// ConnectionID is the Connection's row; zero for a route with none (a Built-in provider's
	// sender, a test double), which has no Provider limit.
	ConnectionID int64
	// IntegrationID is the Integration's row, which Limits.IntegrationPerSecond is spent from.
	IntegrationID int64
	// Limits is the effective Provider limit of the Connection and of the Integration.
	Limits Limits
	// SendCap is the Workspace's Send cap in messages per rolling 24 hours; nil when none
	// applies, which costs no write.
	SendCap *int
	// Broadcast says the message is of a Broadcast, which leaves the Daily headroom of every maximum
	// per 24 hours to the other sends.
	Broadcast bool
}

// connection reports whether the Connection's limits apply.
func (r Reservation) connection() bool { return r.ConnectionID != 0 && r.Limits.Any() }

// integration reports whether the Integration has a limit of its own.
func (r Reservation) integration() bool { return r.Limits.IntegrationPerSecond != nil }

// Shortfall is a denied reservation: the wait until every short limit has room again, and
// the limit whose wait is the longest. The zero Shortfall is a granted one.
type Shortfall struct {
	Wait  time.Duration
	Cause deferralcause.Cause
}

// Spent is what one message was counted as under the maximums per 24 hours, and in which hour: what
// GiveBack takes off again. The zero Spent was counted under none.
type Spent struct {
	// sendCapHour is the hour of the Workspace's count, nil when no Send cap applied.
	sendCapHour *int64
	// connectionHour is the hour of the count of the Connection connectionID, nil when no Provider
	// limit applied.
	connectionHour *int64
	connectionID   int64
	// connectionRate and integrationRate are the ceilings of the rates a slot was taken under, nil
	// where none was, or where the slot is used up.
	connectionRate, integrationRate *int
	integrationID                   int64
}

// UnderSendCap is the part counted under the Send cap, which counts messages.
func (sp Spent) UnderSendCap() Spent { return Spent{sendCapHour: sp.sendCapHour} }

// UnderProviderLimit is the part counted under the Provider limit, which counts calls.
func (sp Spent) UnderProviderLimit() Spent {
	sp.sendCapHour = nil
	return sp
}

// Called is sp once the provider was called: its slot under the rates is used up, whatever the
// answer (ADR 0406).
func (sp Spent) Called() Spent {
	sp.connectionRate, sp.integrationRate = nil, nil
	return sp
}

// Reserved is what a reservation came to: what it spent, or the Shortfall that left it nothing.
type Reserved struct {
	Shortfall

	Spent Spent
	// Slot is how long the message waits for the slot it took under the rates, before it goes.
	Slot time.Duration
}

// Tx runs fn in one transaction over the scope s (events.Bus.WithinAuditTx), so the rows stay locked
// from their read to their write.
type Tx func(ctx context.Context, s *scoped.Scoped, fn func(ts *scoped.Scoped) error) error

// Buckets spends from the limits before a message goes out, and gives back what did not.
type Buckets struct {
	tx  Tx
	now func() time.Time
}

// NewBuckets builds the spending over tx (events.Bus.WithinAuditTx); now is the clock the messages
// are counted by.
func NewBuckets(tx Tx, now func() time.Time) *Buckets { return &Buckets{tx: tx, now: now} }

// Reserve spends one message from every limit of r at the clock, or from none. It returns what was
// spent, the wait for its slot and the zero Shortfall, or how long until every limit has room for one
// again (nothing is spent then). A reservation with no limit and no Send cap does nothing.
func (b *Buckets) Reserve(ctx context.Context, s *scoped.Scoped, r Reservation) (Reserved, error) {
	var reserved Reserved
	err := b.locked(ctx, s, r, func(ts *scoped.Scoped, held limiters, now time.Time) error {
		if reserved.Shortfall, reserved.Slot = held.shortfall(r, now); reserved.Wait > 0 {
			return nil
		}
		var err error
		reserved.Spent, err = held.spend(ctx, ts, r, now)
		return err
	})
	if err != nil {
		return Reserved{}, err
	}
	return reserved, nil
}

// Spend spends one message from every limit of r at the clock without waiting and whether or not
// there is room, so the per-second bucket may go negative and a count pass its maximum
// (Transactional, ADR 0023 and ADR 0067: never delayed, yet it makes later marketing sends wait
// longer). A reservation with no limit and no Send cap does nothing.
func (b *Buckets) Spend(ctx context.Context, s *scoped.Scoped, r Reservation) (Spent, error) {
	var spent Spent
	err := b.locked(ctx, s, r, func(ts *scoped.Scoped, held limiters, now time.Time) error {
		var err error
		spent, err = held.spend(ctx, ts, r, now)
		return err
	})
	if err != nil {
		return Spent{}, err
	}
	return spent, nil
}

// GiveBack takes messages that did not go out off the maximums per 24 hours they were counted under,
// each off its own hour (ADR 0406), and gives back the slot each took under a rate per second and did
// not use (ADR 0409). The rows are locked in the order Reserve locks them, in one transaction; one that
// is gone counts nothing and is left alone.
func (b *Buckets) GiveBack(ctx context.Context, s *scoped.Scoped, spent ...Spent) error {
	capped := lo.FilterMap(spent, func(sp Spent, _ int) (int64, bool) { return lo.FromPtr(sp.sendCapHour), sp.sendCapHour != nil })
	connected := lo.GroupBy(
		lo.Filter(spent, func(sp Spent, _ int) bool { return sp.connectionHour != nil }),
		func(sp Spent) int64 { return sp.connectionID },
	)
	integrated := lo.GroupBy(
		lo.Filter(spent, func(sp Spent, _ int) bool { return sp.integrationRate != nil }),
		func(sp Spent) int64 { return sp.integrationID },
	)
	if len(capped) == 0 && len(connected) == 0 && len(integrated) == 0 {
		return nil
	}
	return b.within(ctx, s, func(ts *scoped.Scoped) error {
		if len(capped) > 0 {
			if err := giveBackToWorkspace(ctx, ts, capped); err != nil {
				return err
			}
		}
		for _, id := range slices.Sorted(maps.Keys(connected)) {
			if err := b.giveBackToConnection(ctx, ts, id, connected[id]); err != nil {
				return err
			}
		}
		for _, id := range slices.Sorted(maps.Keys(integrated)) {
			if err := b.giveBackToIntegration(ctx, ts, id, integrated[id]); err != nil {
				return err
			}
		}
		return nil
	})
}

// giveBackToWorkspace takes one message off each of hours in the Workspace's count.
func giveBackToWorkspace(ctx context.Context, s *scoped.Scoped, hours []int64) error {
	row, err := s.SendCapLimiter().Query().ForUpdate().Only(ctx)
	if err != nil {
		return ent.MaskNotFound(err)
	}
	return s.SendCapLimiter().Update().Where(sendcaplimiter.ID(row.ID)).SetSentByHour(takenBack(row.SentByHour, hours)).Exec(ctx)
}

// giveBackToConnection is giveBackToWorkspace for the count of a Connection, and its bucket.
func (b *Buckets) giveBackToConnection(ctx context.Context, s *scoped.Scoped, connectionID int64, spent []Spent) error {
	row, err := s.ConnectionLimiter().Query().Where(connectionlimiter.ConnectionID(connectionID)).ForUpdate().Only(ctx)
	if err != nil {
		return ent.MaskNotFound(err)
	}
	hours := lo.Map(spent, func(sp Spent, _ int) int64 { return *sp.connectionHour })
	update := s.ConnectionLimiter().Update().Where(connectionlimiter.ID(row.ID)).SetSentByHour(takenBack(row.SentByHour, hours))
	now := b.now()
	tokens, returned := givenBack(secondBucket(0, row), lo.Map(spent, func(sp Spent, _ int) *int { return sp.connectionRate }), now)
	if returned {
		update.SetSecondTokens(tokens).SetRefilledAt(lo.Latest(row.RefilledAt, now))
	}
	return update.Exec(ctx)
}

// giveBackToIntegration gives the bucket of an Integration's own limit its slots back.
func (b *Buckets) giveBackToIntegration(ctx context.Context, s *scoped.Scoped, integrationID int64, spent []Spent) error {
	row, err := s.IntegrationLimiter().Query().Where(integrationlimiter.IntegrationID(integrationID)).ForUpdate().Only(ctx)
	if err != nil {
		return ent.MaskNotFound(err)
	}
	now := b.now()
	tokens, _ := givenBack(integrationBucket(0, row), lo.Map(spent, func(sp Spent, _ int) *int { return sp.integrationRate }), now)
	return s.IntegrationLimiter().Update().Where(integrationlimiter.ID(row.ID)).
		SetSecondTokens(tokens).SetRefilledAt(lo.Latest(row.RefilledAt, now)).Exec(ctx)
}

// givenBack is what bucket holds at now with one token back for each of rates that names one, the
// ceiling its slot was taken under; false when none does.
func givenBack(bucket ratebucket.Bucket, rates []*int, now time.Time) (tokens float64, returned bool) {
	for _, rate := range rates {
		if rate == nil {
			continue
		}
		bucket.PerSecond = *rate
		tokens, returned = bucket.GivenBack(now), true
		bucket.Tokens, bucket.WrittenAt = &tokens, lo.Latest(bucket.WrittenAt, now)
	}
	return tokens, returned
}

// takenBack is sent with one message fewer in each of hours, which names an hour once per message.
func takenBack(sent dailylimit.Sent, hours []int64) dailylimit.Sent {
	return lo.Reduce(hours, func(sent dailylimit.Sent, hour int64, _ int) dailylimit.Sent { return sent.TakeBack(1, hour) }, sent)
}

// limiters are the rows a reservation spends from, nil where a limit does not apply.
type limiters struct {
	workspace   *ent.SendCapLimiter
	connection  *ent.ConnectionLimiter
	integration *ent.IntegrationLimiter
}

// locked runs fn over the rows of r, locked in a fixed order to avoid deadlocks, in the transaction of
// s or in one of its own. The time is read once they are: a message that waited for a lock is counted
// when it goes, not when it came.
func (b *Buckets) locked(ctx context.Context, s *scoped.Scoped, r Reservation, fn func(ts *scoped.Scoped, held limiters, now time.Time) error) error {
	if r.SendCap == nil && !r.connection() && !r.integration() {
		return nil
	}
	return b.within(ctx, s, func(ts *scoped.Scoped) error {
		var held limiters
		var err error
		if r.SendCap != nil {
			if held.workspace, err = lockWorkspace(ctx, ts); err != nil {
				return err
			}
		}
		if r.connection() {
			if held.connection, err = lockConnection(ctx, ts, r.ConnectionID, b.now()); err != nil {
				return err
			}
		}
		if r.integration() {
			if held.integration, err = lockIntegration(ctx, ts, r.IntegrationID, b.now()); err != nil {
				return err
			}
		}
		return fn(ts, held, b.now())
	})
}

// within runs fn in the transaction of s, or in one of its own.
func (b *Buckets) within(ctx context.Context, s *scoped.Scoped, fn func(ts *scoped.Scoped) error) error {
	if _, inTx := s.Underlying(); inTx {
		return fn(s)
	}
	return b.tx(ctx, s, fn)
}

// lockConnection locks the Connection's row, made with nothing spent when there is none.
func lockConnection(ctx context.Context, s *scoped.Scoped, connectionID int64, now time.Time) (*ent.ConnectionLimiter, error) {
	lock := func() (*ent.ConnectionLimiter, error) {
		return s.ConnectionLimiter().Query().Where(connectionlimiter.ConnectionID(connectionID)).ForUpdate().Only(ctx)
	}
	return lockOrCreate(lock, func() error {
		return s.ConnectionLimiter().Create().SetConnectionID(connectionID).SetRefilledAt(now).
			OnConflictColumns(connectionlimiter.FieldConnectionID).DoNothing().Exec(ctx)
	})
}

// lockIntegration is lockConnection for the row of an Integration's own limit.
func lockIntegration(ctx context.Context, s *scoped.Scoped, integrationID int64, now time.Time) (*ent.IntegrationLimiter, error) {
	lock := func() (*ent.IntegrationLimiter, error) {
		return s.IntegrationLimiter().Query().Where(integrationlimiter.IntegrationID(integrationID)).ForUpdate().Only(ctx)
	}
	return lockOrCreate(lock, func() error {
		return s.IntegrationLimiter().Create().SetIntegrationID(integrationID).SetRefilledAt(now).
			OnConflictColumns(integrationlimiter.FieldIntegrationID).DoNothing().Exec(ctx)
	})
}

// lockWorkspace is lockConnection for the Workspace's row.
func lockWorkspace(ctx context.Context, s *scoped.Scoped) (*ent.SendCapLimiter, error) {
	lock := func() (*ent.SendCapLimiter, error) { return s.SendCapLimiter().Query().ForUpdate().Only(ctx) }
	return lockOrCreate(lock, func() error {
		return s.SendCapLimiter().Create().
			OnConflictColumns(sendcaplimiter.FieldWorkspaceID).DoNothing().Exec(ctx)
	})
}

// lockOrCreate locks the row, creating it first when there is none; another worker may create it
// between the two.
func lockOrCreate[Row any](lock func() (*Row, error), create func() error) (*Row, error) {
	row, err := lock()
	if !ent.IsNotFound(err) {
		return row, err
	}
	if _, err := db.Inserted(create()); err != nil {
		return nil, err
	}
	return lock()
}

// The unique constraints of the limiters (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("connection_limiters_connection_id_key", "a limiter is written with ON CONFLICT DO NOTHING, then taken from"),
	db.Fault("integration_limiters_integration_id_key", "a limiter is written with ON CONFLICT DO NOTHING, then taken from"),
	db.Fault("sendcaplimiter_workspace_id", "a limiter is written with ON CONFLICT DO NOTHING, then taken from"),
)

// daily are the maximums per 24 hours of r with what the rows count under them, the Send cap first.
func (l limiters) daily(r Reservation) []dailylimit.Ceiling {
	var ceilings []dailylimit.Ceiling
	if r.SendCap != nil {
		ceilings = append(ceilings, dailylimit.Ceiling{
			PerDay: *r.SendCap, Sent: lo.FromPtr(l.workspace).SentByHour, Cause: deferralcause.SendCap,
		})
	}
	if r.connection() && r.Limits.PerDay != nil {
		ceilings = append(ceilings, dailylimit.Ceiling{
			PerDay: *r.Limits.PerDay, Sent: lo.FromPtr(l.connection).SentByHour, Cause: deferralcause.ProviderLimit,
		})
	}
	return ceilings
}

// shortfall is how long until every limit of r has room for one more message, and the one that takes
// the longest, the Send cap of two alike; or, with none short, how long to wait for its slot under the
// rates (ratebucket.Slot).
func (l limiters) shortfall(r Reservation, now time.Time) (Shortfall, time.Duration) {
	opens, cause := dailylimit.OpensUnder(l.daily(r), r.Broadcast, now)
	short := Shortfall{Wait: opens.Sub(now), Cause: cause}
	slot, ok := ratebucket.Slot(now, l.rates(r)...)
	if !ok && slot > short.Wait {
		short = Shortfall{Wait: slot, Cause: deferralcause.ProviderLimit}
	}
	if short.Wait > 0 {
		return short, 0
	}
	return short, slot
}

// rates are the per-second buckets of r as the rows hold them.
func (l limiters) rates(r Reservation) []ratebucket.Bucket {
	var buckets []ratebucket.Bucket
	if l.connection != nil && r.Limits.PerSecond != nil {
		buckets = append(buckets, secondBucket(*r.Limits.PerSecond, l.connection))
	}
	if l.integration != nil {
		buckets = append(buckets, integrationBucket(*r.Limits.IntegrationPerSecond, l.integration))
	}
	return buckets
}

// spend writes one more message to every row and says in which hours the maximums count it.
func (l limiters) spend(ctx context.Context, s *scoped.Scoped, r Reservation, now time.Time) (Spent, error) {
	var spent Spent
	if row := l.workspace; row != nil {
		sent := dailylimit.Sent(row.SentByHour)
		if err := s.SendCapLimiter().Update().Where(sendcaplimiter.ID(row.ID)).
			SetSentByHour(sent.Add(1, now)).
			Exec(ctx); err != nil {
			return Spent{}, err
		}
		spent.sendCapHour = new(sent.HourAt(now))
	}
	if row := l.integration; row != nil {
		if err := s.IntegrationLimiter().Update().Where(integrationlimiter.ID(row.ID)).
			SetSecondTokens(integrationBucket(*r.Limits.IntegrationPerSecond, row).At(now) - 1).
			SetRefilledAt(lo.Latest(row.RefilledAt, now)).
			Exec(ctx); err != nil {
			return Spent{}, err
		}
		spent.integrationRate, spent.integrationID = r.Limits.IntegrationPerSecond, r.IntegrationID
	}
	if row := l.connection; row != nil {
		// Counted also with a rate per second alone, so that a maximum set later knows them.
		sent := dailylimit.Sent(row.SentByHour)
		update := s.ConnectionLimiter().Update().Where(connectionlimiter.ID(row.ID)).
			SetSentByHour(sent.Add(1, now)).
			SetRefilledAt(lo.Latest(row.RefilledAt, now))
		if r.Limits.PerSecond == nil {
			// A bucket with no limit is kept full for when one appears.
			update.ClearSecondTokens()
		} else {
			update.SetSecondTokens(secondBucket(*r.Limits.PerSecond, row).At(now) - 1)
		}
		if err := update.Exec(ctx); err != nil {
			return Spent{}, err
		}
		spent.connectionHour, spent.connectionID = new(sent.HourAt(now)), r.ConnectionID
		spent.connectionRate = r.Limits.PerSecond
	}
	return spent, nil
}

// secondBucket is the bucket of the rate perSecond as the row holds it.
func secondBucket(perSecond int, row *ent.ConnectionLimiter) ratebucket.Bucket {
	return ratebucket.Bucket{PerSecond: perSecond, Tokens: row.SecondTokens, WrittenAt: row.RefilledAt}
}

// integrationBucket is secondBucket for the row of an Integration's own limit.
func integrationBucket(perSecond int, row *ent.IntegrationLimiter) ratebucket.Bucket {
	return ratebucket.Bucket{PerSecond: perSecond, Tokens: row.SecondTokens, WrittenAt: row.RefilledAt}
}

// Elsewhere is the messages other accounts of a Workspace still have to send that draw from a maximum
// per 24 hours of the reservation: all of them from its Send cap, those through the same Connection
// from the Connection's.
type Elsewhere struct {
	SendCap, Connection []dailylimit.Batch
}

// Queue is what the Broadcasts that spend r go out under now: the per-second ceiling and every maximum
// per 24 hours with what counts against it.
func (m *Module) Queue(ctx context.Context, s *scoped.Scoped, r Reservation, elsewhere Elsewhere) (dailylimit.Queue, error) {
	var held limiters
	var err error
	if r.SendCap != nil {
		if held.workspace, err = s.SendCapLimiter().Query().Only(ctx); err != nil && !ent.IsNotFound(err) {
			return dailylimit.Queue{}, err
		}
	}
	if r.connection() {
		held.connection, err = s.ConnectionLimiter().Query().Where(connectionlimiter.ConnectionID(r.ConnectionID)).Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return dailylimit.Queue{}, err
		}
	}
	q := dailylimit.Queue{PerSecond: r.Limits.Rate(), Ceilings: held.daily(r)}
	for i := range q.Ceilings {
		if q.Ceilings[i].Cause == deferralcause.SendCap {
			q.Ceilings[i].Elsewhere = elsewhere.SendCap
		}
		if q.Ceilings[i].Cause == deferralcause.ProviderLimit {
			q.Ceilings[i].Elsewhere = elsewhere.Connection
		}
	}
	return q, nil
}
