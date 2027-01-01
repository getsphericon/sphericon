package db

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

// A Constraint is what the owner of a table declares for one of its unique (or exclusion)
// constraints, by the constraint's exact name (ADR 0106): the refusal a write that breaks it
// becomes, or a fault no client can cause.
type Constraint struct {
	name    string
	refusal error
	reason  string
}

// Refusal declares that a write breaking the constraint named is refused with err, the owner's
// exported sentinel: the subject's state, which a client can reach (a taken key).
func Refusal(constraint string, err error) Constraint {
	return Constraint{name: constraint, refusal: err}
}

// Fault declares that no client can break the constraint named, for the reason given (a random
// token, a key the code derives): a write that breaks it is a fault and its error goes up as it is.
func Fault(constraint, reason string) Constraint {
	return Constraint{name: constraint, reason: reason}
}

// Constraints are the declarations of one owner, made beside the functions that write its tables.
type Constraints struct {
	list []Constraint
}

// Declare makes the declarations of one owner. It is called once per owner, for a package-level
// variable, so the declarations sit beside the writes they guard.
func Declare(cs ...Constraint) Constraints {
	return Constraints{list: slices.Clone(cs)}
}

// Savepointer is the handle a write runs on, an *ent.Client or a *scoped.Scoped: it runs a function
// under a savepoint of the transaction it is bound to, or as it is when it is bound to none.
type Savepointer interface {
	Savepoint(ctx context.Context, fn func() error) error
}

// Write runs write on the handle it writes through, under a savepoint when that handle is bound to
// a transaction, so a refused write leaves the caller's transaction usable whoever opened it. The
// error of the write is read against the declarations: a unique or exclusion violation of a
// constraint declared a refusal is that refusal; any other error, a fault's or a foreign key's
// violation included, is returned unchanged (a scoped write has already read the violation of a
// composite Workspace key as scoped.ErrNotInWorkspace, which the savepoint then returns as it is).
func (cs Constraints) Write(ctx context.Context, on Savepointer, write func() error) error {
	return cs.read(on.Savepoint(ctx, write))
}

// Inserted reads the error of an insert written ON CONFLICT ... DO NOTHING, the way a write that is
// done when its row is already there says so (ADR 0106), or ON CONFLICT ... DO UPDATE with a
// condition: ent reports the insert it skipped, or the update the condition refused, as
// sql.ErrNoRows. It reports whether the row was written, and any other error as it is.
func Inserted(err error) (bool, error) {
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, sql.ErrNoRows):
		return false, nil
	}
	return false, err
}

// read is the declared refusal err stands for, or err.
func (cs Constraints) read(err error) error {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return err
	}
	if pgErr.Code != pgerrcode.UniqueViolation && pgErr.Code != pgerrcode.ExclusionViolation {
		return err
	}
	for _, c := range cs.list {
		if c.name == pgErr.ConstraintName && c.refusal != nil {
			return c.refusal
		}
	}
	return err
}
