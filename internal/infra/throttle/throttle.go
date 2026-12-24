// Package throttle is the Login throttle and the mail budgets of an address (ADR 0025): the
// growing delay after repeated failed logins of an address (a User's or a Staff member's), the
// budget of mails a stranger can make us send to an address (password reset, the notice of a
// Taken address, an email change), the fixed caps on a Test send from the System sender (ADR
// 0041) and on the confirmation emails of a Destination (ADR 0013). It counts in Postgres, so the count follows the address and is exact across replicas.
//
// It takes the raw client: an AuthAttempt belongs to no Workspace, and the addresses it counts
// may belong to nobody.
package throttle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"slices"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/jpillora/backoff"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/authattempt"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/vocabulary/attemptkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Kind is the action an attempt counter belongs to. Each kind has its own counter
// per address and its own Rule.
type Kind = attemptkind.Kind

const (
	KindLogin         = attemptkind.Login
	KindStaffLogin    = attemptkind.StaffLogin
	KindPasswordReset = attemptkind.PasswordReset
	KindSignUp        = attemptkind.SignUp
	KindEmailChange   = attemptkind.EmailChange
	// KindTestSendUser caps a Test send from the System sender (ADR 0041), keyed by a User or Workspace
	// id rather than an address (see counterKey).
	KindTestSendUser      = attemptkind.TestSendUser
	KindTestSendWorkspace = attemptkind.TestSendWorkspace
	// KindConfirmation counts confirmation emails and fresh Preference page links (ADRs 0013 and
	// 0121), keyed by the Workspace and a hash of the Destination.
	KindConfirmation = attemptkind.Confirmation
	// KindConfirmationInstance counts, of the same messages, those no signed link asked for, from
	// every Workspace of the Instance together (ADR 0315), keyed by a hash of the Destination alone.
	KindConfirmationInstance = attemptkind.ConfirmationInstance
)

// ConfirmationsPerDestinationDay limits confirmation emails and fresh Preference page links to
// this many messages per Destination from one Workspace in 24 hours.
const ConfirmationsPerDestinationDay = 3

// ConfirmationsPerDestinationInstanceDay limits confirmation emails per Destination that a
// Workspace or a Form submit asks for, from every Workspace of the Instance together in 24 hours
// (ADR 0315), so many Workspaces cannot be used to bomb one person.
const ConfirmationsPerDestinationInstanceDay = 10

// The fixed caps on a Test send from the System sender (ADR 0041): a way to cause mail from
// the platform's own domain, so no environment variable raises them.
const (
	TestSendPerUserHour     = 5
	TestSendPerWorkspaceDay = 20
)

// Rule is the throttle of one Kind (ADR 0025): after Threshold failures within
// Window the next attempt must wait Base, doubling with every further failure up to
// Cap, measured from the last failure. A Threshold of 0 disables the Kind: nothing
// is counted and nothing waits. A Rule without a Base (a budget) never makes an attempt
// wait, and one whose Cap is below its Base waits the Base.
type Rule struct {
	Threshold int
	Window    time.Duration
	Base      time.Duration
	Cap       time.Duration
}

// Wait is how long the next attempt must wait, counted from the last failure, when the
// Window holds the given number of failures.
func (r Rule) Wait(failures int) time.Duration {
	// The library substitutes 100 ms for a Min of zero and 10 s for a Max of zero, where
	// a Rule means no wait and no room to grow.
	if r.Threshold <= 0 || failures < r.Threshold || r.Base <= 0 {
		return 0
	}
	// No jitter: the wait is the ADR 0025 schedule, the same for every attempt.
	b := backoff.Backoff{Min: r.Base, Max: max(r.Cap, r.Base), Factor: 2}
	return b.ForAttempt(float64(failures - r.Threshold))
}

// ResetRule is the password-reset budget: at most threshold mails per address per
// hour (granted with Take; there is no delay).
func ResetRule(threshold int) Rule { return Rule{Threshold: threshold, Window: time.Hour} }

// LoginRule is the login throttle: threshold failures in 15 minutes, then 1 s, 2 s,
// ... capped at 15 minutes. No hard lockout: a delay always ends.
func LoginRule(threshold int) Rule {
	return Rule{Threshold: threshold, Window: 15 * time.Minute, Base: time.Second, Cap: 15 * time.Minute}
}

// Attempts counts failed attempts per normalized email and Kind in Postgres, so the
// count follows the account (not the source IP) and is exact across replicas. Rows
// are written for unknown emails too, so the table cannot be used to enumerate
// accounts. It takes the raw client: AuthAttempt has no Workspace (see the package
// doc). now is injectable, because this is the one path whose time cannot come from
// httprate.
type Attempts struct {
	ent   *ent.Client
	now   func() time.Time
	rules map[Kind]Rule
}

// AttemptsOption tunes NewAttempts.
type AttemptsOption func(*Attempts)

// WithRule sets the throttle of a Kind. Until it is set a Kind is not throttled.
func WithRule(kind Kind, rule Rule) AttemptsOption {
	return func(a *Attempts) { a.rules[kind] = rule }
}

// WithRateLimits sets the throttle of every Kind from the configured limits, so the
// app and the test harness build the module the same way.
func WithRateLimits(limits config.RateLimits) AttemptsOption {
	return func(a *Attempts) {
		a.rules[KindLogin] = LoginRule(limits.LoginFailures)
		a.rules[KindStaffLogin] = LoginRule(limits.LoginFailures)
		a.rules[KindPasswordReset] = ResetRule(limits.ForgotAddress)
		// These separate address budgets have the same configured size. Sign-up and verification
		// resend share KindSignUp, including the notice to the owner of a Verified address.
		a.rules[KindSignUp] = ResetRule(limits.ForgotAddress)
		a.rules[KindEmailChange] = ResetRule(limits.ForgotAddress)
	}
}

// NewAttempts builds the module over the ent client, on the Instance clock now.
func NewAttempts(client *ent.Client, now func() time.Time, opts ...AttemptsOption) *Attempts {
	// Every Kind starts disabled but with its window, so a bare module (the purge
	// job's) still knows when a row is stale.
	a := &Attempts{ent: client, now: now, rules: map[Kind]Rule{
		KindLogin:         LoginRule(0),
		KindStaffLogin:    LoginRule(0),
		KindPasswordReset: ResetRule(0),
		KindSignUp:        ResetRule(0),
		KindEmailChange:   ResetRule(0),
		// Not configurable: always on, with their own windows.
		KindTestSendUser:         {Threshold: TestSendPerUserHour, Window: time.Hour},
		KindTestSendWorkspace:    {Threshold: TestSendPerWorkspaceDay, Window: 24 * time.Hour},
		KindConfirmation:         {Threshold: ConfirmationsPerDestinationDay, Window: 24 * time.Hour},
		KindConfirmationInstance: {Threshold: ConfirmationsPerDestinationInstanceDay, Window: 24 * time.Hour},
	}}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

func (a *Attempts) rule(kind Kind) (Rule, bool) {
	r, ok := a.rules[kind]
	return r, ok && r.Threshold > 0
}

// The unique constraint of the attempts' table (ADR 0106): one counter per address and Kind.
var _ = db.Declare(
	db.Fault("authattempt_email_kind", "a counter is inserted ON CONFLICT (email, kind) DO UPDATE"),
)

// RecordFailure counts one failed attempt. Failures older than the Rule's window
// start a new count.
func (a *Attempts) RecordFailure(ctx context.Context, kind Kind, email string) error {
	rule, ok := a.rule(kind)
	if !ok {
		return nil
	}
	key, ok := addressKey(email)
	if !ok {
		return nil
	}
	now := a.now()
	n, err := a.ent.AuthAttempt.Update().
		Where(authattempt.Email(key), authattempt.KindEQ(kind), authattempt.LastAttemptAtGTE(now.Add(-rule.Window))).
		AddFailures(1).
		SetLastAttemptAt(now).
		Save(ctx)
	if err != nil || n > 0 {
		return err
	}
	// No current row: insert one, or restart a stale one (the unique key makes a
	// concurrent first failure collapse into one row).
	return a.ent.AuthAttempt.Create().
		SetEmail(key).
		SetKind(kind).
		SetFailures(1).
		SetLastAttemptAt(now).
		OnConflictColumns(authattempt.FieldEmail, authattempt.FieldKind).
		UpdateNewValues().
		Exec(ctx)
}

// RecordSuccess resets the counter of the address.
func (a *Attempts) RecordSuccess(ctx context.Context, kind Kind, email string) error {
	key, ok := addressKey(email)
	if _, throttled := a.rule(kind); !throttled || !ok {
		return nil
	}
	_, err := a.ent.AuthAttempt.Delete().
		Where(authattempt.Email(key), authattempt.KindEQ(kind)).
		Exec(ctx)
	return err
}

// Delay reports how long the address must still wait before the next attempt; 0
// means it may proceed.
func (a *Attempts) Delay(ctx context.Context, kind Kind, email string) (time.Duration, error) {
	rule, throttled := a.rule(kind)
	key, ok := addressKey(email)
	if !throttled || !ok {
		return 0, nil
	}
	row, err := a.ent.AuthAttempt.Query().
		Where(authattempt.Email(key), authattempt.KindEQ(kind)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	now := a.now()
	if now.Sub(row.LastAttemptAt) > rule.Window {
		return 0, nil
	}
	wait := rule.Wait(row.Failures)
	// No wait is none however the clock reads against the last failure.
	if wait == 0 {
		return 0, nil
	}
	until := row.LastAttemptAt.Add(wait)
	return max(until.Sub(now), 0), nil
}

// Take grants one slot of a budget Kind (password reset: at most Threshold slots per
// Window) to an address and reports whether it was granted. See take.
func (a *Attempts) Take(ctx context.Context, kind Kind, email string) (bool, error) {
	key, ok := addressKey(email)
	if !ok {
		// Mail goes to an address, so one that is none is granted no slot.
		return false, nil
	}
	refusal, err := a.take(ctx, a.ent.AuthAttempt, kind, key)
	return refusal == ratelimit.Refusal{}, err
}

// counterKey is the counter key of a Kind that counts per User or per Workspace instead
// of per address. It shares the column of an address (a plain string key, see the AuthAttempt
// schema), so the prefix keeps the two apart: "user:7" is never an Email case.
func counterKey(owner string, id int64) string {
	return owner + ":" + strconv.FormatInt(id, 10)
}

// addressKey is the counter key of an address as typed: its Email case. ok is false for input that
// is no address: it belongs to no account and gets no counter, so nothing is written for it, no
// wait is owed on it and no mail slot is granted to it.
func addressKey(raw string) (key string, ok bool) {
	parsed, err := emailaddress.Parse(raw)
	if err != nil {
		return "", false
	}
	return parsed.String(), true
}

// take grants one slot of a budget Kind to key through client, or returns the Refusal: how long
// until the budget frees a slot (a Window after the last granted slot) and its size. Check and
// count are one statement (an upsert whose update is conditional), so concurrent
// requests for one key cannot each see a free slot: exactly Threshold of them are
// granted. A refused request changes nothing. A Kind that is not throttled always
// grants; the Rule's Base and Cap are not involved.
func (a *Attempts) take(ctx context.Context, client *ent.AuthAttemptClient, kind Kind, key string) (ratelimit.Refusal, error) {
	rule, ok := a.rule(kind)
	if !ok {
		return ratelimit.Refusal{}, nil
	}
	now := a.now()
	cutoff := now.Add(-rule.Window)
	row := sql.Table(authattempt.Table)
	// A stale row restarts the count; a current one counts up while a slot is left. Otherwise
	// nothing is updated.
	free := sql.Or(
		sql.LT(row.C(authattempt.FieldLastAttemptAt), cutoff),
		sql.LT(row.C(authattempt.FieldFailures), rule.Threshold),
	)
	granted, err := countAttempt(ctx, client, attempt{
		kind: kind, key: key, now: now,
		condition: free, stale: sql.OpLT, cutoff: cutoff,
	})
	if err != nil || granted {
		return ratelimit.Refusal{}, err
	}
	// Refused: the one read that says when the window frees a slot.
	current, err := client.Query().
		Where(authattempt.Email(key), authattempt.KindEQ(kind)).
		Only(ctx)
	if err != nil {
		return ratelimit.Refusal{}, err
	}
	wait := max(current.LastAttemptAt.Add(rule.Window).Sub(now), time.Second)
	return ratelimit.Refusal{Wait: wait, Limit: rule.Threshold}, nil
}

// attempt is one attempt to count at now on the counter of kind and key. An existing counter is
// updated only when condition holds, and its count restarts at 1 when its last attempt is stale:
// stale compares it true with cutoff.
type attempt struct {
	kind      Kind
	key       string
	now       time.Time
	condition *sql.Predicate
	stale     sql.Op
	cutoff    time.Time
}

// countAttempt counts the attempt in one upsert, a new counter starting at 1, and reports whether
// it did.
func countAttempt(ctx context.Context, client *ent.AuthAttemptClient, a attempt) (bool, error) {
	_, err := client.Create().
		SetEmail(a.key).
		SetKind(a.kind).
		SetFailures(1).
		SetLastAttemptAt(a.now).
		OnConflict(
			sql.ConflictColumns(authattempt.FieldEmail, authattempt.FieldKind),
			sql.UpdateWhere(a.condition),
			sql.ResolveWith(func(u *sql.UpdateSet) {
				// raw sql: a CASE that restarts or increments the count in ON CONFLICT DO UPDATE; ent
				// upserts only set a value or the excluded one.
				u.Set(authattempt.FieldFailures, sql.ExprFunc(func(b *sql.Builder) {
					b.WriteString("CASE WHEN ").Ident(authattempt.Table).WriteByte('.').Ident(authattempt.FieldLastAttemptAt).
						WriteOp(a.stale).Arg(a.cutoff).
						WriteString(" THEN 1 ELSE ").Ident(authattempt.Table).WriteByte('.').Ident(authattempt.FieldFailures).
						WriteString(" + 1 END")
				}))
				u.SetExcluded(authattempt.FieldLastAttemptAt)
			}),
		).
		ID(ctx)
	return db.Inserted(err)
}

// refund gives back a slot take granted, for a request that a second budget then refused.
func (a *Attempts) refund(ctx context.Context, kind Kind, key string) error {
	return a.ent.AuthAttempt.Update().
		Where(authattempt.Email(key), authattempt.KindEQ(kind), authattempt.FailuresGT(0)).
		AddFailures(-1).
		Exec(ctx)
}

// TakeTestSend grants one Test send from the System sender (ADR 0041): a slot of the
// User's hourly budget and one of the Workspace's daily budget. It returns the zero
// Refusal when both were granted, else the Refusal of the budget that was spent. A
// request the Workspace budget refuses gives the User's slot back.
func (a *Attempts) TakeTestSend(ctx context.Context, userID, workspaceID int64) (ratelimit.Refusal, error) {
	userKey := counterKey("user", userID)
	refusal, err := a.take(ctx, a.ent.AuthAttempt, KindTestSendUser, userKey)
	if err != nil || refusal != (ratelimit.Refusal{}) {
		return refusal, err
	}
	refusal, err = a.take(ctx, a.ent.AuthAttempt, KindTestSendWorkspace, counterKey("workspace", workspaceID))
	if err != nil || refusal != (ratelimit.Refusal{}) {
		err = errors.Join(err, a.refund(ctx, KindTestSendUser, userKey))
	}
	return refusal, err
}

// TakeConfirmation grants one confirmation email to destination that the Workspace workspaceID asks
// for, under both caps (ADRs 0013 and 0315), or returns the Refusal: how long until the spent cap,
// the Workspace's or the Instance's, frees a slot.
func (a *Attempts) TakeConfirmation(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error) {
	return a.takeConfirmationTx(ctx, workspaceID, destination.String())
}

// TakeLinkConfirmation grants one confirmation email or fresh Preference page link to destination
// that a request with a signed link of the Workspace workspaceID asks for. It is held to the
// Workspace's cap alone and neither reads nor takes the Instance's, so other Workspaces cannot spend
// what the person asks for with their own mail (ADR 0315).
func (a *Attempts) TakeLinkConfirmation(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error) {
	return a.takeWorkspaceConfirmation(ctx, a.ent.AuthAttempt, workspaceID, destination.String())
}

// TakeConfirmationIn reserves a Form submit's confirmation in the same transaction as the job that
// sends it, under both caps: anyone can type an address into a form. A
// refusal leaves that transaction usable and both counters as they were.
func (a *Attempts) TakeConfirmationIn(ctx context.Context, bus *events.Bus, scope *ent.Scoped, destination emailaddress.Address) (ratelimit.Refusal, error) {
	client, err := bus.UnscopedIn(scope)
	if err != nil {
		return ratelimit.Refusal{}, err
	}
	var refusal ratelimit.Refusal
	err = scope.Savepoint(ctx, func() error {
		refusal, err = a.takeConfirmation(ctx, client.AuthAttempt, scope.WorkspaceID(), destination.String())
		if err == nil && refusal != (ratelimit.Refusal{}) {
			return errRefused
		}
		return err
	})
	if errors.Is(err, errRefused) {
		return refusal, nil
	}
	return refusal, err
}

// TakeTelegramPreference reserves a fresh Preference link for a Telegram user, across the
// Workspace's bots. Only a signed link asks for one, so it is held to the Workspace's cap alone, as
// TakeLinkConfirmation is.
func (a *Attempts) TakeTelegramPreference(ctx context.Context, workspaceID int64, destination string) (ratelimit.Refusal, error) {
	return a.takeWorkspaceConfirmation(ctx, a.ent.AuthAttempt, workspaceID, "telegram:"+destination)
}

// errRefused rolls back the savepoint of a confirmation one of its two counters refused.
var errRefused = errors.New("throttle: refused")

// takeConfirmationTx is takeConfirmation in a transaction of its own, committed only when granted.
func (a *Attempts) takeConfirmationTx(ctx context.Context, workspaceID int64, destination string) (ratelimit.Refusal, error) {
	tx, err := a.ent.Tx(ctx)
	if err != nil {
		return ratelimit.Refusal{}, err
	}
	defer func() { _ = tx.Rollback() }()
	refusal, err := a.takeConfirmation(ctx, tx.AuthAttempt, workspaceID, destination)
	if err != nil || refusal != (ratelimit.Refusal{}) {
		return refusal, err
	}
	return refusal, tx.Commit()
}

// takeConfirmation takes a slot of the Workspace's counter and then one of the Instance's. The
// caller's transaction or savepoint rolls back a refusal, so a refusal from either leaves both as
// they were. Every caller of both locks the two rows in this order, so concurrent reservations of one
// Destination cannot deadlock.
func (a *Attempts) takeConfirmation(ctx context.Context, client *ent.AuthAttemptClient, workspaceID int64, destination string) (ratelimit.Refusal, error) {
	refusal, err := a.takeWorkspaceConfirmation(ctx, client, workspaceID, destination)
	if err != nil || refusal != (ratelimit.Refusal{}) {
		return refusal, err
	}
	return a.take(ctx, client, KindConfirmationInstance, "confirmation:"+destinationHash(destination))
}

// takeWorkspaceConfirmation takes a slot of the Workspace's counter of destination.
func (a *Attempts) takeWorkspaceConfirmation(ctx context.Context, client *ent.AuthAttemptClient, workspaceID int64, destination string) (ratelimit.Refusal, error) {
	return a.take(ctx, client, KindConfirmation, counterKey("confirmation", workspaceID)+":"+destinationHash(destination))
}

// destinationHash keys a Destination's counters by its SHA-256, so no counter keeps an address an
// Erasure would have to reach.
func destinationHash(destination string) string {
	sum := sha256.Sum256([]byte(destination))
	return hex.EncodeToString(sum[:])
}

// Purge deletes the rows whose last failure is past their Kind's window (a delay is
// never longer than the window, so they no longer matter) and reports how many. One DELETE
// covers every Kind, drain.Size rows at a time; a Kind without a Rule is left alone.
func (a *Attempts) Purge(ctx context.Context) (int, error) {
	now := a.now()
	stale := make([]predicate.AuthAttempt, 0, len(a.rules))
	for _, kind := range slices.Sorted(maps.Keys(a.rules)) {
		cutoff := now.Add(-a.rules[kind].Window)
		stale = append(stale, authattempt.And(authattempt.KindEQ(kind), authattempt.LastAttemptAtLT(cutoff)))
	}
	batch := db.Batch(drain.Size, authattempt.Or(stale...))
	return drain.Batches(drain.Size, func() (int, error) {
		return a.ent.AuthAttempt.Delete().Where(batch).Exec(ctx)
	})
}

// Counter is the counter of one Kind, as the login and signup modules see it: the Kind is
// bound, so a caller cannot count a User's failures under the Staff Kind or the reverse.
type Counter struct {
	attempts *Attempts
	kind     Kind
}

// For binds the Kind of a failure counter.
func (a *Attempts) For(kind Kind) Counter { return Counter{attempts: a, kind: kind} }

// Check refuses an address that must still wait out its delay (Attempts.Delay) with a
// *ratelimit.WaitError of the per-account login policy, which says how long, the failure threshold
// of the Kind and the module's clock. It is nil when the address may proceed.
func (c Counter) Check(ctx context.Context, email string) error {
	wait, err := c.attempts.Delay(ctx, c.kind, email)
	if err != nil || wait <= 0 {
		return err
	}
	rule, _ := c.attempts.rule(c.kind)
	return &ratelimit.WaitError{Wait: wait, Limit: rule.Threshold, Policy: ratelimit.PolicyLoginAccount, At: c.attempts.now()}
}

// RecordFailure is Attempts.RecordFailure for the bound Kind.
func (c Counter) RecordFailure(ctx context.Context, email string) error {
	return c.attempts.RecordFailure(ctx, c.kind, email)
}

// RecordSuccess is Attempts.RecordSuccess for the bound Kind.
func (c Counter) RecordSuccess(ctx context.Context, email string) error {
	return c.attempts.RecordSuccess(ctx, c.kind, email)
}
