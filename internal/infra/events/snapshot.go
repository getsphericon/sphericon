package events

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/getsphericon/sphericon/ent/scoped"
)

// SnapshotWrites makes the snapshot transaction a read-write one (PROTOTYPE #4619).
var SnapshotWrites bool

// WithinSnapshotTx runs fn in a read-only REPEATABLE READ transaction, for a report whose figures
// must agree (ADR 0064): every query fn runs through ts reads the one snapshot taken at its first,
// so a write that commits meanwhile is in all of them or in none. Nothing is written or published.
//
// Each query is planned for the values it is given. From a statement's sixth run on a connection
// Postgres may plan it once for any values (plan_cache_mode), and a report's Workspace and period
// decide its plan: a year of a million emails took five times as long on the shared one.
//
// In tests on go-txdb the options are ignored and the transaction is a savepoint of the test's own.
//
// PROTOTYPE (#4619): the transaction is read-only, so Postgres refuses the temporary tables that the sets
// of ids are copied to; SnapshotWrites lets them in.
func (b *Bus) WithinSnapshotTx(ctx context.Context, s *scoped.Scoped, fn func(ts *scoped.Scoped) error) error {
	tx, err := b.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: !SnapshotWrites})
	if err != nil {
		return fmt.Errorf("begin snapshot tx: %w", err)
	}
	// Every way out but the commit rolls back, a panic included; after the commit it does nothing.
	defer func() { _ = tx.Rollback() }()
	// raw sql: SET is a server command.
	if _, err := tx.Client().ExecContext(ctx, "SET LOCAL plan_cache_mode = force_custom_plan"); err != nil {
		return fmt.Errorf("plan the snapshot tx's queries for their values: %w", err)
	}
	if err := fn(s.InTx(tx.Client(), nil)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit snapshot tx: %w", err)
	}
	return nil
}
