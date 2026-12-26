// Package providerlimit enforces the send limits a message spends from (no Redis): a Connection's
// Provider limit (ADR 0023, ADR 0327), two token buckets, per-second and rolling 24 hours, in one
// connection_limiters row per Connection and shared by every Integration through it; the per-second
// limit of one Integration whose Provider reports it (ADR 0403), in one integration_limiters row;
// and its Workspace's Send cap (ADR 0067), one rolling 24-hour bucket. A reservation takes one token from
// every applicable bucket, in Workspace, then Connection, then Integration order. The scoped
// updates share a transaction whenever multiple limits apply. A denial reports how long until
// capacity returns and which limit is short.
//
// A bucket stores the messages it holds (tokens), NULL when full. Its capacity is its ceiling and
// it refills at ceiling/period tokens per second, both from the limits passed in on every call, so
// a changed limit or Send cap takes effect at once. The balance is never rescaled: the time since
// the last write refills at the ceiling in force at the call, capped at it, so a debt stays the
// same number of messages. A bucket with no limit is kept full.
package providerlimit

import (
	"context"
	"errors"
	"math"
	"time"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/ent/integrationlimiter"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/sendcaplimiter"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// daySeconds is the length of the rolling window in seconds.
const daySeconds = 86400.0

// epsilon absorbs floating point drift in the "enough for one token" comparison.
const epsilon = 1e-9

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

// Interval is the spacing that keeps a stream of messages within the limits: one over
// the effective rate, which is the slower of the per-second ceiling and the 24-hour
// ceiling spread evenly over the day. It is zero when no ceiling is set.
func (l Limits) Interval() time.Duration {
	var step time.Duration
	for _, perSecond := range []*int{l.PerSecond, l.IntegrationPerSecond} {
		if perSecond != nil && *perSecond > 0 {
			step = max(step, time.Second/time.Duration(*perSecond))
		}
	}
	if l.PerDay != nil && *l.PerDay > 0 {
		step = max(step, time.Duration(daySeconds)*time.Second/time.Duration(*l.PerDay))
	}
	return step
}

// Reservation is what one message spends from: the Provider limit of its Connection, the limit of
// its Integration and the Send cap of its Workspace (the scope's).
type Reservation struct {
	// ConnectionID is the Connection's row; zero for a route with none (a Built-in provider's
	// sender, a test double), which has no Provider limit.
	ConnectionID int64
	// IntegrationID is the Integration's row, which holds the bucket of its own limit.
	IntegrationID int64
	// Limits are the effective ceilings of the Connection and the Integration.
	Limits Limits
	// SendCap is the Workspace's Send cap in messages per rolling 24 hours; nil when none
	// applies, which costs no write.
	SendCap *int
}

// connection reports whether the Connection's buckets apply.
func (r Reservation) connection() bool { return r.ConnectionID != 0 && r.Limits.Any() }

// integration reports whether the Integration has a bucket of its own.
func (r Reservation) integration() bool {
	return r.IntegrationID != 0 && r.Limits.IntegrationPerSecond != nil
}

// Shortfall is a denied reservation: the wait until every short bucket holds a token again, and
// the limit whose wait is the longest. The zero Shortfall is a granted one.
type Shortfall struct {
	Wait  time.Duration
	Cause deferralcause.Cause
}

// Tx runs fn in one transaction over the scope s (events.Bus.WithinAuditTx), so all applicable
// buckets are spent together.
type Tx func(ctx context.Context, s *ent.Scoped, fn func(ts *ent.Scoped) error) error

// errShort rolls back a reservation that found a bucket short.
var errShort = errors.New("providerlimit: a bucket is short")

// Buckets spends from the token buckets before a message goes out. It uses a transaction
// whenever more than one set of buckets applies.
type Buckets struct {
	tx  Tx
	now func() time.Time
}

// NewBuckets builds the spending over tx (events.Bus.WithinAuditTx); now is the clock the
// buckets refill by.
func NewBuckets(tx Tx, now func() time.Time) *Buckets { return &Buckets{tx: tx, now: now} }

// Reserve takes one token from every bucket of r at the clock, or none. It returns the zero
// Shortfall when the tokens were taken; otherwise how long until every bucket holds one again
// (nothing is taken then). A reservation with no limit and no Send cap does nothing.
func (b *Buckets) Reserve(ctx context.Context, s *ent.Scoped, r Reservation) (Shortfall, error) {
	return spend(ctx, s, b.tx, r, b.now(), true)
}

// Spend takes one token from every bucket of r at the clock without waiting and without the
// capacity check, so a bucket may go negative (Transactional, ADR 0023 and ADR 0067: never
// delayed, yet it makes later marketing sends wait longer). A reservation with no limit and no
// Send cap does nothing.
func (b *Buckets) Spend(ctx context.Context, s *ent.Scoped, r Reservation) error {
	_, err := spend(ctx, s, b.tx, r, b.now(), false)
	return err
}

// spend takes from applicable buckets in a fixed order to avoid deadlocks. A guarded take that
// finds a bucket short rolls back any earlier spends and reads the shortfall after the rollback.
func spend(ctx context.Context, s *ent.Scoped, tx Tx, r Reservation, now time.Time, guarded bool) (Shortfall, error) {
	steps := make([]func(*ent.Scoped) (bool, error), 0, 3)
	if r.SendCap != nil {
		steps = append(steps, func(ts *ent.Scoped) (bool, error) { return takeWorkspace(ctx, ts, *r.SendCap, now, guarded) })
	}
	if r.connection() {
		steps = append(steps, func(ts *ent.Scoped) (bool, error) {
			return takeConnection(ctx, ts, r.ConnectionID, r.Limits, now, guarded)
		})
	}
	if r.integration() {
		steps = append(steps, func(ts *ent.Scoped) (bool, error) {
			return takeIntegration(ctx, ts, r.IntegrationID, *r.Limits.IntegrationPerSecond, now, guarded)
		})
	}
	run := func(ts *ent.Scoped) error {
		for _, step := range steps {
			ok, err := step(ts)
			if err != nil {
				return err
			}
			if !ok {
				return errShort
			}
		}
		return nil
	}
	var err error
	switch len(steps) {
	case 0:
		return Shortfall{}, nil
	case 1:
		err = run(s)
	default:
		if _, inTx := s.Underlying(); inTx {
			err = s.Savepoint(ctx, func() error { return run(s) })
		} else {
			err = tx(ctx, s, run)
		}
	}
	if errors.Is(err, errShort) {
		return shortfall(ctx, s, r, now)
	}
	return Shortfall{}, err
}

// bucket is one token bucket: its token and refill-time columns, its capacity in tokens (nil when
// not limited) and the seconds it takes to refill that capacity.
type bucket struct {
	column        string
	refilledAt    string
	capacity      *int
	periodSeconds float64
}

func connectionBuckets(l Limits) []bucket {
	return []bucket{
		// Capacity is one second's worth of messages, refilled over one second.
		{column: connectionlimiter.FieldSecondTokens, refilledAt: connectionlimiter.FieldRefilledAt, capacity: l.PerSecond, periodSeconds: 1},
		// Capacity is a day's worth of messages, refilled evenly over 24 hours.
		{column: connectionlimiter.FieldDayTokens, refilledAt: connectionlimiter.FieldRefilledAt, capacity: l.PerDay, periodSeconds: daySeconds},
	}
}

// integrationBucket is the bucket of an Integration's own limit: one second's worth of messages.
func integrationBucket(perSecond int) bucket {
	return bucket{column: integrationlimiter.FieldSecondTokens, refilledAt: integrationlimiter.FieldRefilledAt, capacity: &perSecond, periodSeconds: 1}
}

// workspaceBucket is the Send cap's: a day's worth of messages, refilled evenly over 24 hours.
func workspaceBucket(sendCap int) bucket {
	return bucket{column: sendcaplimiter.FieldDayTokens, refilledAt: sendcaplimiter.FieldRefilledAt, capacity: &sendCap, periodSeconds: daySeconds}
}

// ceiling is the bucket's capacity in tokens.
func (b bucket) ceiling() float64 { return float64(*b.capacity) }

// perSecond is the tokens the bucket regains per second.
func (b bucket) perSecond() float64 { return b.ceiling() / b.periodSeconds }

// writeRefilled writes the SQL for the tokens a bucket holds as of now, capped at its capacity; a
// NULL column is a full bucket.
func (b bucket) writeRefilled(bld *entsql.Builder, now time.Time) {
	bld.WriteString("LEAST(")
	bld.Arg(b.ceiling())
	bld.WriteString("::float8, COALESCE(" + b.column + ", ")
	bld.Arg(b.ceiling())
	bld.WriteString("::float8) + GREATEST(0, EXTRACT(EPOCH FROM (")
	bld.Arg(now)
	bld.WriteString("::timestamptz - " + b.refilledAt + "))) * ")
	bld.Arg(b.perSecond())
	bld.WriteString("::float8)")
}

// enough narrows an UPDATE to a row whose limited buckets each hold a token as of now.
func enough(sel *entsql.Selector, bs []bucket, now time.Time) {
	for _, b := range bs {
		if b.capacity == nil {
			continue
		}
		// raw sql: compares a refilled value computed from the stored tokens and elapsed time; ent
		// predicates compare columns only.
		sel.Where(entsql.P(func(bld *entsql.Builder) {
			b.writeRefilled(bld, now)
			bld.WriteString(" >= ")
			bld.Arg(1 - epsilon)
			bld.WriteString("::float8")
		}))
	}
}

// assignSpent sets every bucket to its refilled tokens less one, and the refill time to now.
func assignSpent(u *ent.ScopedAssign, bs []bucket, refilledAt string, now time.Time) {
	for _, b := range bs {
		if b.capacity == nil {
			u.Set(b.column, nil) // not limited: keep it full for when a limit appears
			continue
		}
		// raw sql: refill and spend one token in the same UPDATE, computed from the stored row;
		// ent's setters take a value, not an expression over columns.
		u.Set(b.column, entsql.ExprFunc(func(bld *entsql.Builder) {
			bld.WriteString("(")
			b.writeRefilled(bld, now)
			bld.WriteString(") - 1")
		}))
	}
	// raw sql: GREATEST(refilled_at, now) so the clock never moves back; ent has no GREATEST.
	u.Set(refilledAt, entsql.ExprFunc(func(bld *entsql.Builder) {
		bld.WriteString("GREATEST(" + refilledAt + ", ")
		bld.Arg(now)
		bld.WriteString("::timestamptz)")
	}))
}

// takeConnection is the Connection's one atomic statement: refill both buckets, (when guarded)
// check each holds a token, and spend one, all in a single UPDATE, creating the row full first
// when there is none. It reports whether the token was taken.
func takeConnection(ctx context.Context, s *ent.Scoped, connectionID int64, l Limits, now time.Time, guarded bool) (bool, error) {
	bs := connectionBuckets(l)
	update := func() (int, error) {
		return s.ConnectionLimiter().Update().
			Where(connectionlimiter.ConnectionID(connectionID), predicate.ConnectionLimiter(func(sel *entsql.Selector) {
				if guarded {
					enough(sel, bs, now)
				}
			})).
			Modify(func(u *ent.ScopedAssign) { assignSpent(u, bs, connectionlimiter.FieldRefilledAt, now) }).
			Save(ctx)
	}
	ensure := func() (bool, error) {
		return db.Inserted(s.ConnectionLimiter().Create().
			SetConnectionID(connectionID).
			SetRefilledAt(now).
			OnConflictColumns(connectionlimiter.FieldConnectionID).
			DoNothing().
			Exec(ctx))
	}
	return takeOrCreate(update, ensure, guarded)
}

// takeIntegration is takeConnection for the bucket of an Integration's own limit.
func takeIntegration(ctx context.Context, s *ent.Scoped, integrationID int64, perSecond int, now time.Time, guarded bool) (bool, error) {
	bs := []bucket{integrationBucket(perSecond)}
	update := func() (int, error) {
		return s.IntegrationLimiter().Update().
			Where(integrationlimiter.IntegrationID(integrationID), predicate.IntegrationLimiter(func(sel *entsql.Selector) {
				if guarded {
					enough(sel, bs, now)
				}
			})).
			Modify(func(u *ent.ScopedAssign) { assignSpent(u, bs, integrationlimiter.FieldRefilledAt, now) }).
			Save(ctx)
	}
	ensure := func() (bool, error) {
		return db.Inserted(s.IntegrationLimiter().Create().
			SetIntegrationID(integrationID).
			SetRefilledAt(now).
			OnConflictColumns(integrationlimiter.FieldIntegrationID).
			DoNothing().
			Exec(ctx))
	}
	return takeOrCreate(update, ensure, guarded)
}

// takeWorkspace is takeConnection for the Workspace's Send cap bucket.
func takeWorkspace(ctx context.Context, s *ent.Scoped, sendCap int, now time.Time, guarded bool) (bool, error) {
	bs := []bucket{workspaceBucket(sendCap)}
	update := func() (int, error) {
		return s.SendCapLimiter().Update().
			Where(predicate.SendCapLimiter(func(sel *entsql.Selector) {
				if guarded {
					enough(sel, bs, now)
				}
			})).
			Modify(func(u *ent.ScopedAssign) { assignSpent(u, bs, sendcaplimiter.FieldRefilledAt, now) }).
			Save(ctx)
	}
	ensure := func() (bool, error) {
		return db.Inserted(s.SendCapLimiter().Create().
			SetRefilledAt(now).
			OnConflictColumns(sendcaplimiter.FieldWorkspaceID).
			DoNothing().
			Exec(ctx))
	}
	return takeOrCreate(update, ensure, guarded)
}

// takeOrCreate runs update; when it touched no row, either there is none yet or (guarded) a
// bucket is short. ensure creates the row with full (NULL) buckets when there is none, and update runs
// once more. A guarded take whose row was already there was short, the common way here, so its
// denial costs no second UPDATE; a row another worker created between the two then reads as short
// once, and the reservation is retried after the Shortfall's wait. An unguarded take always runs
// it, so a spend is never lost.
func takeOrCreate(update func() (int, error), ensure func() (bool, error), guarded bool) (bool, error) {
	n, err := update()
	if err != nil || n > 0 {
		return n > 0, err
	}
	created, err := ensure()
	if err != nil || (guarded && !created) {
		return false, err
	}
	n, err = update()
	return n > 0, err
}

// The unique constraints of the limiters (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("connection_limiters_connection_id_key", "a limiter is written with ON CONFLICT DO NOTHING, then taken from"),
	db.Fault("integration_limiters_integration_id_key", "a limiter is written with ON CONFLICT DO NOTHING, then taken from"),
	db.Fault("sendcaplimiter_workspace_id", "a limiter is written with ON CONFLICT DO NOTHING, then taken from"),
)

// shortfall reads the buckets of r and computes how long until each holds one token, reporting
// the longest wait and its limit. It is informational (the reservation itself
// already failed atomically and was rolled back), so a concurrent reservation between the two can
// only make the answer slightly stale; a row that does not exist (it was created in the rolled
// back transaction) is a full bucket.
func shortfall(ctx context.Context, s *ent.Scoped, r Reservation, now time.Time) (Shortfall, error) {
	var workspaceWait, connectionWait float64
	if r.SendCap != nil {
		row, err := s.SendCapLimiter().Query().Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return Shortfall{}, err
		}
		if row != nil {
			workspaceWait = workspaceBucket(*r.SendCap).secondsUntil(1, row.DayTokens, row.RefilledAt, now)
		}
	}
	if r.connection() {
		row, err := s.ConnectionLimiter().Query().Where(connectionlimiter.ConnectionID(r.ConnectionID)).Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return Shortfall{}, err
		}
		if row != nil {
			connectionWait = bucketWait(connectionBuckets(r.Limits), row.SecondTokens, row.DayTokens, row.RefilledAt, now)
		}
	}
	if r.integration() {
		row, err := s.IntegrationLimiter().Query().Where(integrationlimiter.IntegrationID(r.IntegrationID)).Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return Shortfall{}, err
		}
		if row != nil {
			// The Provider limit too: the longer of the two waits is the one that counts.
			connectionWait = max(connectionWait, integrationBucket(*r.Limits.IntegrationPerSecond).secondsUntil(1, row.SecondTokens, row.RefilledAt, now))
		}
	}
	cause := deferralcause.ProviderLimit
	if workspaceWait > 0 && workspaceWait >= connectionWait {
		cause = deferralcause.SendCap
	}
	wait := math.Max(workspaceWait, connectionWait)
	// Round up to a millisecond so a retry at exactly the reported wait succeeds.
	return Shortfall{
		Wait:  max(time.Millisecond, time.Duration(math.Ceil(wait*1000))*time.Millisecond),
		Cause: cause,
	}, nil
}

// tokensAt is the tokens the bucket holds at now, from tokens as of refilledAt (nil when full):
// refilled for the time since, capped at its capacity (the Go side of writeRefilled).
func (b bucket) tokensAt(tokens *float64, refilledAt, now time.Time) float64 {
	if tokens == nil {
		return b.ceiling()
	}
	elapsed := math.Max(0, now.Sub(refilledAt).Seconds())
	return math.Min(b.ceiling(), *tokens+elapsed*b.perSecond())
}

// secondsUntil is the seconds from now until the bucket, at tokens as of refilledAt, has held n
// tokens: zero for a bucket with no limit or one that holds them already. Past the bucket's
// capacity the tokens beyond it come at the refill rate.
func (b bucket) secondsUntil(n int, tokens *float64, refilledAt, now time.Time) float64 {
	if b.capacity == nil {
		return 0
	}
	return math.Max(0, (float64(n)-epsilon-b.tokensAt(tokens, refilledAt, now))/b.perSecond())
}

func bucketWait(buckets []bucket, second, day *float64, refilledAt, now time.Time) float64 {
	return max(buckets[0].secondsUntil(1, second, refilledAt, now), buckets[1].secondsUntil(1, day, refilledAt, now))
}
