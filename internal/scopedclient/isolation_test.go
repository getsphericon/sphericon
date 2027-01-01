package scopedclient_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const acme, globex int64 = fixtures.AcmeID, fixtures.GlobexID

// missingID is the id of no row of any table.
const missingID int64 = 1 << 40

// refusable runs a write under the savepoint of ADR 0106, as a caller that must go on after a
// refused reference does; it declares no constraint, since the scoped client reads the reference.
var refusable = db.Declare()

// firstID returns the lowest id of the entity's rows in the Workspace, read through
// the raw client. A missing row means a fixture row is missing for the entity.
func firstID(ctx context.Context, t *testing.T, c *ent.Client, entities []*scoped.ScopedEntity, name string, ws int64) int64 {
	t.Helper()
	e, ok := lo.Find(entities, func(e *scoped.ScopedEntity) bool { return e.Name == name })
	require.True(t, ok, "no scoped entity %s", name)
	ids, err := e.IDs(ctx, c, ws)
	require.NoError(t, err)
	require.NotEmpty(t, ids, "add a %s fixture row to workspace %d", name, ws)
	return ids[0]
}

// remapInto points every reference a replanted row stores at the first row of the Workspace; a
// reference the source row does not store stays unset.
func remapInto(ctx context.Context, t *testing.T, c *ent.Client, entities []*scoped.ScopedEntity, ws int64) func(edge, entity string, stored int64) int64 {
	t.Helper()
	return func(_, entity string, stored int64) int64 {
		if stored == 0 {
			return 0
		}
		return firstID(ctx, t, c, entities, entity, ws)
	}
}

// inAcme runs write on Acme's scope in a transaction of the bus, as production makes every write
// (a write a hook watches, such as a Contact's, is refused anywhere else), and returns its error;
// the transaction rolls back on one.
func inAcme(ctx context.Context, env *testhelper.TestEnv, write func(scope *scoped.Scoped) error) error {
	return env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
		return write(scoped.New(tx, acme))
	})
}

// replantInAcme re-creates the Globex row in Acme with every reference pointed at an
// Acme row. A unique index (e.g. one run per automation and contact) can reject a
// pairing, so it tries the next Acme rows, each attempt in a transaction of its own.
func replantInAcme(ctx context.Context, t *testing.T, env *testhelper.TestEnv, entities []*scoped.ScopedEntity, e *scoped.ScopedEntity, from int64) (int64, error) {
	t.Helper()
	acmeIDs := map[string][]int64{}
	for _, te := range entities {
		ids, err := te.IDs(ctx, env.DB, acme)
		require.NoError(t, err)
		acmeIDs[te.Name] = ids
	}
	for attempt := 0; ; attempt++ {
		exhausted := false
		remap := func(_, target string, stored int64) int64 {
			if stored == 0 {
				return 0
			}
			ids := acmeIDs[target]
			require.NotEmpty(t, ids, "add a %s fixture row to workspace %d", target, acme)
			exhausted = attempt >= len(ids)
			return ids[attempt%len(ids)]
		}
		var ws int64
		err := inAcme(ctx, env, func(scope *scoped.Scoped) (err error) {
			ws, err = e.Replant(ctx, scope, from, scoped.ReplantCreate, remap)
			return err
		})
		if err == nil {
			return ws, nil
		}
		if !ent.IsConstraintError(err) || exhausted {
			return 0, err
		}
	}
}

// ownerRefsOfKeyedChildren are the references, "Entity.edge", that hold the owner of an owner key's
// child (ent.OwnerKeys): an Automation Version's Automation, a recipient's Broadcast. A row that a
// keyed row names cannot move to another owner, and Postgres checks that before the row's own
// Workspace key (the keys that restrict the referenced columns of a row fire before those that
// check its references), so the isolation test sets such a reference on a row nobody names.
func ownerRefsOfKeyedChildren(t *testing.T, entities []*scoped.ScopedEntity) map[string]bool {
	t.Helper()
	owners := map[string]bool{}
	for _, k := range ent.OwnerKeys {
		child, ok := lo.Find(entities, func(e *scoped.ScopedEntity) bool { return e.Table == k.Child })
		require.True(t, ok, "no scoped entity of table %s", k.Child)
		for _, r := range lo.Filter(child.Refs, func(r scoped.ScopedRef, _ int) bool { return r.Name+"_id" == k.ChildOwner }) {
			owners[child.Name+"."+r.Name] = true
		}
	}
	return owners
}

// subjectOf is the row of e whose reference ref the isolation test sets: the Workspace's first row,
// or a new row of its own when ref holds the owner of a keyed child, which no keyed row names.
func subjectOf(ctx context.Context, t *testing.T, env *testhelper.TestEnv, entities []*scoped.ScopedEntity, e *scoped.ScopedEntity, first, from int64, ownerOfKeyed bool) int64 {
	t.Helper()
	if !ownerOfKeyed {
		return first
	}
	before, err := e.IDs(ctx, env.DB, acme)
	require.NoError(t, err)
	_, err = replantInAcme(ctx, t, env, entities, e, from)
	require.NoError(t, err)
	after, err := e.IDs(ctx, env.DB, acme)
	require.NoError(t, err)
	added, _ := lo.Difference(after, before)
	require.NotEmpty(t, added, "the row replanted in Acme")
	return added[0]
}

// requireRefused holds err to be ErrNotInWorkspace naming the edge. A unique key over the reference
// itself (a row per endpoint) is checked before the foreign key, and Globex's row already holds its
// target, so that refusal of a foreign row stands for it; a missing row has no such row.
func requireRefused(t *testing.T, err error, missing bool, edge, target, what string) {
	t.Helper()
	unique, isPg := errors.AsType[*pgconn.PgError](err)
	if isPg && unique.Code == pgerrcode.UniqueViolation && !missing {
		return
	}
	require.ErrorIs(t, err, scoped.ErrNotInWorkspace, "edge %s -> %s, %s", edge, target, what)
	require.ErrorContains(t, err, edge+": "+target, "the refusal names the edge")
}

// replantRefusing re-creates the Globex row in Acme by via with the edge bad set to the id to and
// every other reference at an Acme row, and returns the error. A unique key that does not hold the
// bad edge is checked before the foreign key, so it tries the next Acme rows for the other
// references, as replantInAcme does, and last makes room as replantMakingRoom does.
func replantRefusing(ctx context.Context, t *testing.T, env *testhelper.TestEnv, entities []*scoped.ScopedEntity, e *scoped.ScopedEntity, own []int64, from int64, via scoped.ReplantVia, bad string, to int64) error {
	t.Helper()
	acmeIDs := map[string][]int64{}
	for _, te := range entities {
		ids, err := te.IDs(ctx, env.DB, acme)
		require.NoError(t, err)
		acmeIDs[te.Name] = ids
	}
	try := func(attempt int, makeRoom bool) (retry bool, err error) {
		exhausted, varied := false, false
		err = inAcme(ctx, env, func(scope *scoped.Scoped) error {
			clearSingleton(ctx, t, scope, e, own)
			if makeRoom {
				if err := deleteUnheld(ctx, scope, e, own); err != nil {
					return err
				}
			}
			_, err := e.Replant(ctx, scope, from, via, func(edge, target string, stored int64) int64 {
				if edge == bad {
					return to
				}
				if stored == 0 {
					return 0
				}
				ids := acmeIDs[target]
				require.NotEmpty(t, ids, "add a %s fixture row to workspace %d", target, acme)
				varied = true
				exhausted = attempt >= len(ids)
				return ids[attempt%len(ids)]
			})
			return err
		})
		clash := err != nil && !errors.Is(err, scoped.ErrNotInWorkspace) && ent.IsConstraintError(err)
		return clash && varied && !exhausted, err
	}
	for attempt := 0; ; attempt++ {
		retry, err := try(attempt, false)
		if err == nil || errors.Is(err, scoped.ErrNotInWorkspace) || !ent.IsConstraintError(err) {
			return err
		}
		if !retry {
			break
		}
	}
	_, err := try(0, true)
	return err
}

// clearSingleton removes a singleton entity's own row (a Workspace holds at most one), so the
// re-created foreign copy can take its place.
func clearSingleton(ctx context.Context, t *testing.T, scope *scoped.Scoped, e *scoped.ScopedEntity, own []int64) {
	t.Helper()
	if e.Singleton {
		require.NoError(t, e.Delete(ctx, scope, own[0]), e.Name)
	}
}

// deleteUnheld deletes the rows of e that no row of another entity holds: a Segment version that an Ad
// audience names stays, and the place of any other is room enough.
func deleteUnheld(ctx context.Context, scope *scoped.Scoped, e *scoped.ScopedEntity, ids []int64) error {
	for _, id := range ids {
		err := refusable.Write(ctx, scope, func() error { return e.Delete(ctx, scope, id) })
		held, isPg := errors.AsType[*pgconn.PgError](err)
		if isPg && held.Code == pgerrcode.RestrictViolation {
			continue
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// replantMakingRoom is replantInAcme, for an entity of one row per row it references (an
// Integration's provider state) too: when every Acme row it could reference has its own, those go to
// make room, and the row is re-created again.
func replantMakingRoom(ctx context.Context, t *testing.T, env *testhelper.TestEnv, entities []*scoped.ScopedEntity, e *scoped.ScopedEntity, own []int64, from int64) (int64, error) {
	t.Helper()
	ws, err := replantInAcme(ctx, t, env, entities, e, from)
	if !ent.IsConstraintError(err) {
		return ws, err
	}
	if err := inAcme(ctx, env, func(scope *scoped.Scoped) error {
		return deleteUnheld(ctx, scope, e, own)
	}); err != nil {
		return 0, err
	}
	return replantInAcme(ctx, t, env, entities, e, from)
}

// names lists the schema names of the entities.
func names(entities []*scoped.ScopedEntity) []string {
	return lo.Map(entities, func(e *scoped.ScopedEntity, _ int) string { return e.Name })
}

// TestScopedClientIsolation runs over the GENERATED list of workspace-mixin entities,
// so a new entity is covered by adding the workspace mixin to its schema.
func TestScopedClientIsolation(t *testing.T) {
	entities := scoped.ScopedEntities()
	require.NotEmpty(t, entities)

	for _, e := range entities {
		t.Run(e.Name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			read := scoped.New(env.DB, acme)

			own, err := e.IDs(ctx, env.DB, acme)
			require.NoError(t, err)
			foreign, err := e.IDs(ctx, env.DB, globex)
			require.NoError(t, err)
			require.NotEmpty(t, own, "add a %s fixture row to Acme", e.Name)
			require.NotEmpty(t, foreign, "add a %s fixture row to Globex", e.Name)

			t.Run("own row is reachable", func(t *testing.T) {
				_, err := e.Get(ctx, read, own[0])
				require.NoError(t, err)
				require.NoError(t, inAcme(ctx, env, func(scope *scoped.Scoped) error { return e.Touch(ctx, scope, own[0]) }))
				var n int
				require.NoError(t, inAcme(ctx, env, func(scope *scoped.Scoped) (err error) {
					n, err = e.BulkTouch(ctx, scope, own[0])
					return err
				}))
				assert.Equal(t, 1, n)
			})

			t.Run("foreign row reads as not found and cannot be changed", func(t *testing.T) {
				id := foreign[0]
				_, err := e.Get(ctx, read, id)
				assert.True(t, ent.IsNotFound(err), "Get")
				assert.True(t, ent.IsNotFound(inAcme(ctx, env, func(scope *scoped.Scoped) error { return e.Touch(ctx, scope, id) })), "UpdateOneID")
				var n int
				require.NoError(t, inAcme(ctx, env, func(scope *scoped.Scoped) (err error) {
					n, err = e.BulkTouch(ctx, scope, id)
					return err
				}))
				assert.Zero(t, n, "Update().Where")
				assert.True(t, ent.IsNotFound(inAcme(ctx, env, func(scope *scoped.Scoped) error { return e.Delete(ctx, scope, id) })), "DeleteOneID")
				require.NoError(t, inAcme(ctx, env, func(scope *scoped.Scoped) (err error) {
					n, err = e.BulkDelete(ctx, scope, id)
					return err
				}))
				assert.Zero(t, n, "Delete().Where")

				after, err := e.IDs(ctx, env.DB, globex)
				require.NoError(t, err)
				assert.Equal(t, foreign, after, "the foreign rows are untouched")
			})

			t.Run("a foreign reference is refused", func(t *testing.T) {
				ownerRefs := ownerRefsOfKeyedChildren(t, entities)
				for _, ref := range e.Refs {
					subject := subjectOf(ctx, t, env, entities, e, own[0], foreign[0], ownerRefs[e.Name+"."+ref.Name])
					target := firstID(ctx, t, env.DB, entities, ref.Target, globex)
					err := inAcme(ctx, env, func(scope *scoped.Scoped) error { return ref.Set(ctx, scope, subject, target) })
					require.ErrorIs(t, err, scoped.ErrNotInWorkspace, "ref %s -> %s", ref.Name, ref.Target)
					require.ErrorContains(t, err, ref.Name+": "+ref.Target, "the refusal names the edge")

					// A row that does not exist answers as another Workspace's does.
					err = inAcme(ctx, env, func(scope *scoped.Scoped) error { return ref.Set(ctx, scope, subject, missingID) })
					require.ErrorIs(t, err, scoped.ErrNotInWorkspace, "missing ref %s -> %s", ref.Name, ref.Target)
					require.ErrorContains(t, err, ref.Name+": "+ref.Target, "the refusal names the edge")

					// Through the refusable-write savepoint the caller's transaction goes on.
					require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
						scope := scoped.New(tx, acme)
						refused := refusable.Write(ctx, scope, func() error { return ref.Set(ctx, scope, subject, target) })
						require.ErrorIs(t, refused, scoped.ErrNotInWorkspace, "ref %s -> %s", ref.Name, ref.Target)
						return e.Touch(ctx, scope, subject)
					}), "the transaction runs its next statement after the refusal of %s", ref.Name)
				}
				// The same reference to an own row is accepted.
				for _, ref := range e.Refs {
					ownTarget := firstID(ctx, t, env.DB, entities, ref.Target, acme)
					err := inAcme(ctx, env, func(scope *scoped.Scoped) error { return ref.Set(ctx, scope, own[0], ownTarget) })
					assert.NotErrorIs(t, err, scoped.ErrNotInWorkspace, "own ref %s -> %s", ref.Name, ref.Target)
				}
			})

			t.Run("a create, a bulk create and an upsert refuse a foreign or a missing reference", func(t *testing.T) {
				// remap names every reference the row sets, an unset one included, so the edges are
				// read from a create that is rolled back.
				type edge struct{ name, target string }
				var edges []edge
				errSeen := errors.New("edges seen")
				err := inAcme(ctx, env, func(scope *scoped.Scoped) error {
					clearSingleton(ctx, t, scope, e, own)
					_, replantErr := e.Replant(ctx, scope, foreign[0], scoped.ReplantCreate, func(name, target string, _ int64) int64 {
						edges = append(edges, edge{name, target})
						return 0
					})
					// the create is rolled back either way: its own error is not what is read here
					return errors.Join(errSeen, replantErr)
				})
				require.ErrorIs(t, err, errSeen)

				for _, bad := range edges {
					targets := map[string]int64{
						"another Workspace's row": firstID(ctx, t, env.DB, entities, bad.target, globex),
						"a missing row":           missingID,
					}
					for _, via := range replantVias(e) {
						for what, to := range targets {
							err := replantRefusing(ctx, t, env, entities, e, own, foreign[0], via, bad.name, to)
							requireRefused(t, err, to == missingID, bad.name, bad.target, fmt.Sprintf("via %d, set to %s", via, what))
						}
					}
				}
			})

			t.Run("create sets the workspace and refuses foreign references", func(t *testing.T) {
				// The foreign fixture row is re-created without its workspace_id:
				// the new row lands in Acme only because the scoped create set it.
				require.NoError(t, inAcme(ctx, env, func(scope *scoped.Scoped) error {
					clearSingleton(ctx, t, scope, e, own)
					return nil
				}))
				ws, err := replantMakingRoom(ctx, t, env, entities, e, own, foreign[0])
				require.NoError(t, err)
				assert.Equal(t, acme, ws)

				referenced := false
				err = inAcme(ctx, env, func(scope *scoped.Scoped) error {
					_, err := e.Replant(ctx, scope, foreign[0], scoped.ReplantCreate, func(_, _ string, id int64) int64 {
						referenced = referenced || id != 0
						return id // keeps pointing at the Globex row
					})
					return err
				})
				// A unique key over the reference (a row per endpoint) is checked before the foreign
				// key, so the row is refused all the same: it is not created either way.
				unique, ok := errors.AsType[*pgconn.PgError](err)
				refused := !referenced || errors.Is(err, scoped.ErrNotInWorkspace) || ok && unique.Code == pgerrcode.UniqueViolation
				assert.True(t, refused, "a reference to a foreign row is refused: %v", err)
			})
		})
	}
}

// A Workspace is write-once (ADR 0242): no update builder of a Workspace-owned entity, ent's own or
// the scoped client's, has a setter that names a Workspace. Read from the registry, so an entity
// added later is covered.
func TestNoUpdateBuilderCanNameAWorkspace(t *testing.T) {
	for _, e := range scoped.ScopedEntities() {
		require.NotEmpty(t, e.UpdateBuilders, e.Name)
		for _, b := range e.UpdateBuilders {
			for _, name := range []string{"SetWorkspaceID", "SetNillableWorkspaceID", "SetWorkspace", "ClearWorkspace"} {
				_, has := b.MethodByName(name)
				assert.False(t, has, "%s has %s: a row could move to another Workspace", b, name)
			}
		}
	}
}

// The scoped client reads a refused reference by the name of the key the database holds, which Atlas
// shortens when it is long (email_template_transactional_u_<md5>), so the names it knows are held
// against the database's own: a key it does not know would answer as a bare constraint error.
func TestEveryCompositeWorkspaceKeyIsKnownByItsDatabaseName(t *testing.T) {
	env := testhelper.Setup(t)

	inDatabase := testhelper.CompositeWorkspaceKeys(t, env.SQLDB)
	known := scoped.WorkspaceKeyNames()

	assert.ElementsMatch(t, inDatabase, known)
}

// replantVias are the ways Replant writes a row of e: through an upsert too when e has its builders.
func replantVias(e *scoped.ScopedEntity) []scoped.ReplantVia {
	if e.Upsert {
		return []scoped.ReplantVia{scoped.ReplantCreate, scoped.ReplantBulk, scoped.ReplantUpsert}
	}
	return []scoped.ReplantVia{scoped.ReplantCreate, scoped.ReplantBulk}
}
