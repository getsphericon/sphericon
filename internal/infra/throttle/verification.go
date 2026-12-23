package throttle

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/authattempt"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
)

// VerificationInterval is the wait before an address may ask for another verification email.
const VerificationInterval = time.Minute

// VerificationSchedule describes when the address can ask for another verification email.
type VerificationSchedule struct {
	NextRequestAt time.Time
}

// TakeVerification grants a Sign-up or resend request and returns when the address can request
// verification mail again (ADR 0223). A zero configured budget disables the hour wait only.
func (a *Attempts) TakeVerification(ctx context.Context, address string) (VerificationSchedule, error) {
	rule := a.rules[KindSignUp]
	now := a.now().UTC().Truncate(time.Microsecond)
	key, ok := addressKey(address)
	if !ok {
		// No mail goes to it and nothing is counted, but the answer keeps the shape of any other.
		return VerificationSchedule{NextRequestAt: now.Add(VerificationInterval)}, nil
	}
	expired := now.Add(-rule.Window)
	row := sql.Table(authattempt.Table)
	last := row.C(authattempt.FieldLastAttemptAt)
	count := row.C(authattempt.FieldFailures)
	// Ent qualifies a single conflict predicate with the target table. It leaves the
	// children of a compound predicate to qualify their own columns.
	minuteAgo := now.Add(-VerificationInterval)
	available := sql.LTE(authattempt.FieldLastAttemptAt, minuteAgo)
	if rule.Threshold > 0 {
		available = sql.And(sql.LTE(last, minuteAgo), sql.Or(sql.LTE(last, expired), sql.LT(count, rule.Threshold)))
	}

	tx, err := a.ent.Tx(ctx)
	if err != nil {
		return VerificationSchedule{}, err
	}
	defer func() { _ = tx.Rollback() }()

	// Postgres locks the conflicting row even if the predicate refuses the update. Read the
	// counter under that lock so both answers describe this request's decision.
	counted, err := countAttempt(ctx, tx.AuthAttempt, attempt{
		kind: KindSignUp, key: key, now: now,
		condition: available, stale: sql.OpLTE, cutoff: expired,
	})
	if err != nil {
		return VerificationSchedule{}, err
	}
	current, err := tx.AuthAttempt.Query().
		Where(authattempt.Email(key), authattempt.KindEQ(KindSignUp)).
		Only(ctx)
	if err != nil {
		return VerificationSchedule{}, err
	}
	if err := tx.Commit(); err != nil {
		return VerificationSchedule{}, err
	}

	wait, limit := VerificationInterval, 1
	exhausted := rule.Threshold > 0 && current.Failures >= rule.Threshold
	if exhausted {
		wait, limit = rule.Window, rule.Threshold
	}
	next := current.LastAttemptAt.UTC().Add(wait)
	if !counted {
		return VerificationSchedule{}, &ratelimit.WaitError{
			Policy: ratelimit.PolicyVerificationAddress, At: now,
			Wait: next.Sub(now), Limit: limit,
		}
	}
	return VerificationSchedule{NextRequestAt: next}, nil
}
