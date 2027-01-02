package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"sync"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
)

// Driver is the application's ent driver: ent's driver over the pool, whose transactions are the
// application's (Tx). It is the decoration of dialect.Driver that ent points to for what a
// transaction carries beyond ent's own (ent/ent#3583); ent's Tx and its commit hooks run on it
// unchanged.
type Driver struct {
	*entsql.Driver
}

// NewDriver is the application's driver over the pool.
func NewDriver(pool *sql.DB) *Driver {
	return &Driver{Driver: entsql.OpenDB(dialect.Postgres, pool)}
}

// Tx begins the application's transaction: what ent's Client.Tx calls. A write that runs on a
// transaction of WithTx joins it (BeginTx): ent's own savepoints are not needed, as it commits or
// rolls back as a whole.
func (d *Driver) Tx(ctx context.Context) (dialect.Tx, error) {
	return d.BeginTx(ctx, nil)
}

// Exec runs a statement, on the transaction the context joins (WithTx) or on the pool.
func (d *Driver) Exec(ctx context.Context, query string, args, v any) error {
	if t, ok := joined(ctx); ok {
		return t.Exec(ctx, query, args, v)
	}
	return d.Driver.Exec(ctx, query, args, v)
}

// Query runs a query, on the transaction the context joins (WithTx) or on the pool.
func (d *Driver) Query(ctx context.Context, query string, args, v any) error {
	if t, ok := joined(ctx); ok {
		return t.Query(ctx, query, args, v)
	}
	return d.Driver.Query(ctx, query, args, v)
}

// joinedKey is the context key of the transaction a write runs in (WithTx).
type joinedKey struct{}

// WithTx is ctx with t as the transaction every statement of a mutation of a client outside any
// transaction runs in: the WrittenXID hook opens one for a write that has none, so the row takes the
// id of the transaction that wrote it (ADR 0432). The driver reads it and nothing else does.
func WithTx(ctx context.Context, t *Tx) context.Context {
	return context.WithValue(ctx, joinedKey{}, t)
}

// joined is the transaction ctx joins (WithTx); ok is false when it joins none.
func joined(ctx context.Context) (*Tx, bool) {
	t, ok := ctx.Value(joinedKey{}).(*Tx)
	return t, ok
}

// nested is the transaction a write that joined one asks for: the joined transaction, which the
// write neither commits nor rolls back.
type nested struct{ *Tx }

func (nested) Commit() error   { return nil }
func (nested) Rollback() error { return nil }

// BeginTx begins the application's transaction with opts: what ent's Client.BeginTx calls. Like Tx,
// Exec and Query it joins the transaction ctx joins (WithTx), whose options stand.
func (d *Driver) BeginTx(ctx context.Context, opts *sql.TxOptions) (dialect.Tx, error) {
	if t, ok := joined(ctx); ok {
		return nested{t}, nil
	}
	tx, err := d.Driver.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	entTx, ok := tx.(*entsql.Tx)
	if !ok {
		return nil, errors.Join(fmt.Errorf("db: ent's driver began a %T, not its *sql.Tx", tx), tx.Rollback())
	}
	sqlTx, ok := entTx.Tx.(*sql.Tx)
	if !ok {
		return nil, errors.Join(fmt.Errorf("db: ent's transaction runs on a %T, not a *sql.Tx", entTx.Tx), tx.Rollback())
	}
	return &Tx{Tx: entTx, sql: sqlTx, ctx: ctx}, nil
}

// PreCommit is work a transaction does once, right before it commits.
type PreCommit interface {
	Run(ctx context.Context) error
}

// Tx is the application's transaction, an ent.Tx's underlying one (ent.Tx.Underlying): ent's
// transaction on the pool, which also runs work right before it commits (BeforeCommit) and holds
// values bound to it (Bind).
type Tx struct {
	// Tx is ent's transaction, whose ExecContext and QueryContext ent's Client reaches through it.
	*entsql.Tx

	// sql is the *sql.Tx under Tx.
	sql *sql.Tx
	// ctx is the context the transaction began with, which the work before the commit runs in:
	// Commit takes none (dialect.Tx), and database/sql binds the transaction to it too.
	ctx context.Context //nolint:containedctx // Commit takes no context; ent's own Tx keeps the one it began with the same way.

	mu sync.Mutex
	// work is the work registered by BeforeCommit, in order, and byKey the same work by key.
	work  []PreCommit
	byKey map[any]PreCommit
	bound map[any]any
	// after is what runs once the commit succeeded (AfterCommit), in order.
	after []func()
	// xid is the transaction's id (XID), read once.
	xid    uint64
	hasXID bool
}

// entTx is the ent.Tx m runs in; ok is false for a mutation outside a transaction.
func entTx(m ent.Mutation) (_ *ent.Tx, ok bool) {
	txm, ok := m.(interface{ Tx() (*ent.Tx, error) })
	if !ok {
		return nil, false
	}
	tx, err := txm.Tx()
	return tx, err == nil
}

// Of is the application's transaction m runs in, also when its client joined one (WithTx); ok is
// false for a mutation outside a transaction, or in one of a client over another driver.
func Of(m ent.Mutation) (_ *Tx, ok bool) {
	tx, ok := entTx(m)
	if !ok {
		return nil, false
	}
	switch u := tx.Underlying().(type) {
	case *Tx:
		return u, true
	case nested:
		return u.Tx, true
	}
	return nil, false
}

// RecordInTx is the hook of a change that moves a log in its own transaction (ADR 0241): changes
// tells such a mutation before it reads any row, record records it in the transaction it runs in,
// and a change outside a transaction is refused with refusal.
func RecordInTx(changes func(ent.Mutation) bool, refusal error, record ent.Hook) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		recorded := record(next)
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if !changes(m) {
				return next.Mutate(ctx, m)
			}
			if _, ok := entTx(m); !ok {
				return nil, refusal
			}
			return recorded.Mutate(ctx, m)
		})
	}
}

// IDMutation is a mutation that can read the ids of the rows it selects, as ent's generated ones do.
type IDMutation interface {
	ent.Mutation
	IDs(ctx context.Context) ([]int64, error)
}

// MutateByIDs applies m through next and hands then the ids m selected, read before the write,
// which may delete the rows or change what selects them. then is not called when m selects none or
// fails.
func MutateByIDs(ctx context.Context, next ent.Mutator, m IDMutation, then func(ids []int64) error) (ent.Value, error) {
	ids, err := m.IDs(ctx)
	if err != nil {
		return nil, err
	}
	v, err := next.Mutate(ctx, m)
	if err != nil || len(ids) == 0 {
		return v, err
	}
	return v, then(ids)
}

// SQL is the *sql.Tx the transaction runs on, for a library that inserts in it (River's InsertTx).
func (t *Tx) SQL() *sql.Tx {
	return t.sql
}

// BeforeCommit registers what mk makes to run right before the transaction commits, unless work is
// registered under key already, and returns the work under key: a transaction that changes many
// rows does the work once.
func (t *Tx) BeforeCommit(key any, mk func() PreCommit) PreCommit {
	t.mu.Lock()
	defer t.mu.Unlock()
	if w, ok := t.byKey[key]; ok {
		return w
	}
	if t.byKey == nil {
		t.byKey = map[any]PreCommit{}
	}
	w := mk()
	t.byKey[key] = w
	t.work = append(t.work, w)
	return w
}

// Current is the transaction m runs in, or else the one ctx joins (WithTx); ok is false when there is
// neither.
func Current(ctx context.Context, m ent.Mutation) (*Tx, bool) {
	if t, ok := Of(m); ok {
		return t, true
	}
	return joined(ctx)
}

// InTransaction runs fn in the transaction of m (Current), which fn is given; with none, in one it opens
// on m's client for it, the context joined to it, and commits when fn returns. A hook that must write
// beside a mutation in one transaction, whether or not its caller began one, takes it so.
func InTransaction(ctx context.Context, m ent.Mutation, fn func(context.Context, *Tx) (ent.Value, error)) (ent.Value, error) {
	if tx, ok := Current(ctx, m); ok {
		return fn(ctx, tx)
	}
	cm, ok := m.(interface{ Client() *ent.Client })
	if !ok {
		return nil, fmt.Errorf("the %s write has no client to open a transaction on", m.Type())
	}
	entTx, err := cm.Client().Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("opening the transaction of a %s write: %w", m.Type(), err)
	}
	tx, ok := entTx.Underlying().(*Tx)
	if !ok {
		return nil, errors.Join(fmt.Errorf("the %s write's client runs on another driver", m.Type()), entTx.Rollback())
	}
	// a panic between the transaction and its commit rolls it back too
	committed := false
	defer func() {
		if !committed {
			_ = entTx.Rollback()
		}
	}()
	v, err := fn(WithTx(ctx, tx), tx)
	if err != nil {
		return nil, err
	}
	committed = true
	return v, entTx.Commit()
}

// XID is the id of the transaction, `pg_current_xact_id()` (`xid8`, which never wraps), read once
// when first asked and kept: a transaction that writes many rows asks the database once (ADR 0432).
func (t *Tx) XID(ctx context.Context) (uint64, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.hasXID {
		return t.xid, nil
	}
	var id string
	// raw sql: pg_current_xact_id is a server function; ent has no entity or predicate for it.
	if err := t.sql.QueryRowContext(ctx, "SELECT pg_current_xact_id()::text").Scan(&id); err != nil {
		return 0, fmt.Errorf("reading the transaction's id: %w", err)
	}
	xid, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("reading the transaction's id %q: %w", id, err)
	}
	t.xid, t.hasXID = xid, true
	return xid, nil
}

// Bind binds v to the transaction under key.
func (t *Tx) Bind(key, v any) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.bound == nil {
		t.bound = map[any]any{}
	}
	t.bound[key] = v
}

// Bound is the value bound to the transaction under key; ok is false when none is.
func (t *Tx) Bound(key any) (_ any, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	v, ok := t.bound[key]
	return v, ok
}

// AfterCommit registers f to run once the transaction has committed, in order: a transaction that
// rolls back, or whose commit fails, runs none of it.
func (t *Tx) AfterCommit(f func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.after = append(t.after, f)
}

// Mark is what ent's Savepoint takes when a savepoint begins: restore puts back the work registered
// (BeforeCommit, AfterCommit) and the values bound (Bind) as they are now, so that a savepoint rolled
// back leaves nothing of what its writes registered. Bind a new value at each write; do not mutate the
// bound one.
func (t *Tx) Mark() (restore func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	work, after := len(t.work), len(t.after)
	byKey, bound := maps.Clone(t.byKey), maps.Clone(t.bound)
	return func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.work, t.after = t.work[:work], t.after[:after]
		t.byKey, t.bound = byKey, bound
	}
}

// Commit runs the work registered before the commit, then commits, then runs what was registered
// to run after it (AfterCommit). A failure of the work rolls the transaction back and is returned,
// as database/sql leaves a transaction whose commit failed.
func (t *Tx) Commit() error {
	if err := t.runBeforeCommit(); err != nil {
		return errors.Join(err, t.Rollback())
	}
	if err := t.Tx.Commit(); err != nil {
		return err
	}
	t.mu.Lock()
	after := t.after
	t.after = nil
	t.mu.Unlock()
	for _, f := range after {
		f()
	}
	return nil
}

// InTx is a client that may run in a transaction: the *ent.Client, and the *scoped.Scoped bound to it.
type InTx interface {
	Underlying() (dialect.Tx, bool)
}

// IsInTx reports whether in runs in a transaction: what a function that joins its caller's, or opens
// one of its own, asks. It hands the transaction to nobody, as Underlying does.
func IsInTx(in InTx) bool {
	_, ok := in.Underlying()
	return ok
}

// AfterCommit runs f once the transaction in is bound to has committed, for work that must count
// only what committed (a counter): a rollback runs none of it. A client outside a transaction, or
// in one that is not the application's, wrote its changes already, so f runs at once.
func AfterCommit(in InTx, f func()) {
	if u, ok := in.Underlying(); ok {
		if tx, ok := u.(*Tx); ok {
			tx.AfterCommit(f)
			return
		}
	}
	f()
}

// runBeforeCommit runs the registered work in order, including what the work itself registers; the
// first error stops it.
func (t *Tx) runBeforeCommit() error {
	for i := 0; ; i++ {
		t.mu.Lock()
		if i >= len(t.work) {
			t.mu.Unlock()
			return nil
		}
		w := t.work[i]
		t.mu.Unlock()
		if err := w.Run(t.ctx); err != nil {
			return fmt.Errorf("before commit: %w", err)
		}
	}
}
