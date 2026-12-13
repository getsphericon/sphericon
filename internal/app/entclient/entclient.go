// Package entclient builds the ent client of the application, with every hook it carries (ADR
// 0107): the ones a write needs to move another module's log in its own transaction (the Workspace
// and User feeds, the Tracking host log, and the Enterprise Edition's Usage peak). Each such hook
// records the change in the transaction the write runs in, and refuses it outside a transaction.
// The client runs over the application's driver (db.Driver), so each of its transactions is the
// application's. It is the wiring's, so the database package knows none of those modules, and the
// core none of the Edition's.
package entclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"entgo.io/ent/dialect"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/domain/identity/usertombstones"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspacefeed"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackinghostchanges"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// Clients builds the ent client of one Instance: with the core's recorded logs, then the
// Enterprise Edition's it was made WithEdition. The application builds one (internal/app) and the
// test harness builds its own clients through that one.
type Clients struct {
	// logs are the hooks of the logs a write moves in its own transaction.
	logs []ent.Hook
}

// coreLogs are the hooks of the core's recorded logs: the Workspace and User feeds and the Tracking
// host log.
var coreLogs = []ent.Hook{workspacefeed.Hook, usertombstones.Hook, trackinghostchanges.Hook}

// Core is the clients of the core alone, without the Enterprise Edition's hooks: for a test of a
// core module, and a tool that changes nothing the Edition watches.
var Core = Clients{logs: coreLogs}

// WithEdition is the clients that carry the Enterprise Edition's recorded logs with the core's,
// as ee.Hooks returns them.
func WithEdition(hooks ...ent.Hook) Clients {
	return Clients{logs: append(slices.Clone(coreLogs), hooks...)}
}

// New is the application's client over the pool. A change a hook records (a Workspace or User feed
// change, a Tracking host change, a change of the Usage peak) is made only inside a transaction:
// client.Tx, or a transaction of the bus (events.Bus.WithinTx).
func (c Clients) New(sqlDB *sql.DB) *ent.Client {
	return c.over(db.NewDriver(sqlDB))
}

// over is the application's client over drv.
func (c Clients) over(drv dialect.Driver) *ent.Client {
	client := ent.NewClient(ent.Driver(drv))
	client.Use(Revision)
	client.Use(c.logs...)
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
