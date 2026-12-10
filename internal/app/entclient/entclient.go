// Package entclient builds every ent client of the application, with every hook a client carries
// (ADR 0107): the ones a write needs to move another module's log in its own transaction (the
// Workspace and User feeds, the Tracking host log, and the Enterprise Edition's Usage peak). Each
// such hook comes with a guard: a client bound to a transaction runs the hooks, any other client
// runs the guards, which refuse the change the hook would record. It is the wiring's, so the
// database package knows none of those modules, and the core none of the Edition's.
package entclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/domain/identity/usertombstones"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspacefeed"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackinghostchanges"
	"github.com/getsphericon/sphericon/internal/usecase/useractivityerasure"
)

// Clients builds the ent clients of one Instance: the core's recorded logs, then the Enterprise
// Edition's it was made WithEdition. The application builds one (internal/app) and the test
// harness builds its own clients through that one.
type Clients struct {
	logs []recordedLog
}

// recordedLog is a log a write moves in its own transaction: the hook a client bound to a
// transaction runs, and the guard any other client runs in its place.
type recordedLog struct{ hook, guard ent.Hook }

// coreLogs are the core's recorded logs: the Workspace and User feeds and the Tracking host log.
var coreLogs = []recordedLog{
	{workspacefeed.Hook, workspacefeed.Guard},
	{usertombstones.Hook(useractivityerasure.New().Erase), usertombstones.Guard},
	{trackinghostchanges.Hook, trackinghostchanges.Guard},
}

// Core is the clients of the core alone, without the Enterprise Edition's hooks: for a test of a
// core module, and a tool that changes nothing the Edition watches.
var Core = Clients{logs: coreLogs}

// WithEdition is the clients that carry the Enterprise Edition's recorded logs with the core's,
// as ee.Hooks returns them: its hooks and their guards, the guard of each hook at the same index.
func WithEdition(hooks, guards []ent.Hook) (Clients, error) {
	if len(hooks) != len(guards) {
		return Clients{}, fmt.Errorf("entclient: the Edition gives %d hooks and %d guards; each hook needs its guard", len(hooks), len(guards))
	}
	logs := slices.Clone(coreLogs)
	for k := range hooks {
		logs = append(logs, recordedLog{hooks[k], guards[k]})
	}
	return Clients{logs: logs}, nil
}

// New is the plain client: it refuses a change a hook would record (a Workspace or User feed
// change, a Tracking host change, a change of the Usage peak), which is made only inside a
// transaction (events.Bus.WithinTx).
func (c Clients) New(sqlDB *sql.DB) *ent.Client {
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, sqlDB)))
	client.Use(Revision)
	for _, l := range c.logs {
		client.Use(l.guard)
	}
	client.Use(unchanged)
	return client
}

// NewTx is a client over a driver that runs inside one transaction (the events bus's, which
// events.New is given it for): it carries the hooks where New only guards them. Every client
// bound to a transaction is built here, so the two kinds of client keep the same hooks.
func (c Clients) NewTx(drv dialect.Driver) *ent.Client {
	client := ent.NewClient(ent.Driver(drv))
	client.Use(Revision)
	for _, l := range c.logs {
		client.Use(l.hook)
	}
	client.Use(unchanged)
	return client
}

// Revision is the hook that moves a row's revision on every update of a type that has one (ADR
// 0119, the manifest of kinds: ent.Kinds), on every client of the application, so no writer can
// forget it: an editor's write names the revision it was made on, and any other write in between
// makes it stale. No write is exempt: state a job writes lives in a table of its own beside the row
// (ADR 0168). An update of one row that changes nothing is not written at all: it returns the row,
// and neither the revision nor updated_at moves. ent.IfChanged conditions the UPDATE on changing
// the row, so a real change reads nothing before it writes; a write that matches no row is told a
// no-op or a miss by reading the row by its id and the update's own predicates. That read is
// unchanged's, the innermost hook, so the hooks between them see a no-op as a write that failed
// and record nothing. A bulk update is always written: a state move is conditioned on the state it
// leaves (ADR 0109), and an edit of one row goes by id.
func Revision(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		if !ent.Kinds[m.Type()].Revised || !m.Op().Is(ent.OpUpdate|ent.OpUpdateOne) {
			return next.Mutate(ctx, m)
		}
		reread, conditioned := ent.IfChanged(m)
		if err := m.AddField(schema.RevisionColumn, int64(1)); err != nil {
			return nil, fmt.Errorf("moving the revision of %s: %w", m.Type(), err)
		}
		if !conditioned {
			return next.Mutate(ctx, m)
		}
		v, err := next.Mutate(context.WithValue(ctx, conditionKey{}, condition{m: m, reread: reread}), m)
		if same, ok := errors.AsType[*noOpError](err); ok {
			return same.row, nil
		}
		return v, err
	})
}

// conditionKey is the context key of the condition Revision put on an update (condition).
type conditionKey struct{}

// condition is an update Revision conditioned on changing its row, and the read of that row.
type condition struct {
	m      ent.Mutation
	reread func(context.Context) (ent.Value, error)
}

// noOpError is the outcome of a conditioned update that changed nothing, carried from unchanged to
// Revision as a failure, so the hooks between them record no write.
type noOpError struct{ row ent.Value }

func (e *noOpError) Error() string { return "the update changes nothing" }

// unchanged is the innermost hook of every client: when the update Revision conditioned on
// changing its row matches no row, it reads the row by its id and the update's own predicates. A
// row found is a no-op's, handed to Revision as noOpError; none is the miss, the write's not-found.
func unchanged(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		v, err := next.Mutate(ctx, m)
		c, ok := ctx.Value(conditionKey{}).(condition)
		if !ok || c.m != m || !ent.IsNotFound(err) {
			return v, err
		}
		row, rerr := c.reread(ctx)
		if ent.IsNotFound(rerr) {
			return v, err
		}
		if rerr != nil {
			return nil, fmt.Errorf("reading the row of a %s update that wrote nothing: %w", m.Type(), rerr)
		}
		return nil, &noOpError{row: row}
	})
}
