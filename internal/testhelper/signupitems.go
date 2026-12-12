package testhelper

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/signupitem"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// PutSignupItemsInEffect brings the fixture Sign-up items with these ids back into use, which only a
// test does (a deleted item is never restored): the fixture Instance asks nothing at sign-up, so a
// test that wants items asked or listed lifts some of them instead of creating items.
func (env *TestEnv) PutSignupItemsInEffect(ctx context.Context, ids ...int64) {
	if err := env.DB.SignupItem.Update().Where(signupitem.IDIn(ids...)).ClearDiscardedAt().Exec(ctx); err != nil {
		panic(err)
	}
}

// ConsentRecords is the Consent records module over a client of a test's own database (one from
// RealDB), for a test that builds a module needing it outside Setup.
func ConsentRecords(client *ent.Client, bus *events.Bus) *consentrecords.Module {
	return consentrecords.New(client, bus, SignupItems(client, bus))
}

// SignupItems is the Sign-up items module over a client and a bus of a test, recording its changes
// in the Instance audit log as the wiring does.
func SignupItems(client *ent.Client, bus *events.Bus) *signupitems.Module {
	return signupitems.New(client, bus, time.Now, instanceauditentries.New(client).RecordSignupItem)
}

// RemoveEveryUser leaves the Instance with no User, the state of a first run, which the fixtures
// never are. The Users go with the foreign keys switched off for the one statement, so what refers
// to them stays behind: a test that calls it asks only whether anyone has signed up yet, and the
// test's transaction rolls it back.
func (env *TestEnv) RemoveEveryUser(ctx context.Context) {
	tx, err := env.SQLDB.BeginTx(ctx, nil)
	if err != nil {
		panic(err)
	}
	// raw sql: ent has no statement for the session role; it keeps the foreign keys from refusing the delete.
	if _, err := tx.ExecContext(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
		panic(errors.Join(err, tx.Rollback()))
	}
	// raw sql: the Users go without the hooks and guards the ent client carries, and with the foreign keys off.
	if _, err := tx.ExecContext(ctx, `DELETE FROM users`); err != nil {
		panic(errors.Join(err, tx.Rollback()))
	}
	// raw sql: puts the foreign keys back for the rest of the test.
	if _, err := tx.ExecContext(ctx, `SET LOCAL session_replication_role = DEFAULT`); err != nil {
		panic(errors.Join(err, tx.Rollback()))
	}
	if err := tx.Commit(); err != nil {
		panic(err)
	}
}
