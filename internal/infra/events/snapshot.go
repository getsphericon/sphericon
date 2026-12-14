package events

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
)

// WithinSnapshotTx runs fn in a read-only REPEATABLE READ transaction, for a report whose figures
// must agree (ADR 0064): every query fn runs through ts reads the one snapshot taken at its first,
// so a write that commits meanwhile is in all of them or in none. Nothing is written or published.
//
// In tests on go-txdb the options are ignored and the transaction is a savepoint of the test's own.
func (b *Bus) WithinSnapshotTx(ctx context.Context, s *ent.Scoped, fn func(ts *ent.Scoped) error) error {
	tx, err := b.client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return fmt.Errorf("begin snapshot tx: %w", err)
	}
	// Every way out but the commit rolls back, a panic included; after the commit it does nothing.
	defer func() { _ = tx.Rollback() }()
	if err := fn(s.InTx(tx.Client(), nil)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit snapshot tx: %w", err)
	}
	return nil
}
