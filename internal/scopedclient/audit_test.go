package scopedclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

var johnActor = events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID), Name: "John"}

// auditEntries decodes the Audit entries published so far in this test's transaction.
func auditEntries(t *testing.T, env *testhelper.TestEnv) []*events.AuditEntry {
	t.Helper()
	return testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
}

func diffJSON(t *testing.T, e *events.AuditEntry) string {
	t.Helper()
	b, err := json.Marshal(e.Diff)
	require.NoError(t, err)
	return string(b)
}

// A Tag written under a User actor commits together with its Audit entry, in a
// transaction the wrapper opens itself; the entry carries a before/after diff.
func TestAuditedTagWritesRecordActorActionAndDiff(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.Bus.Act(scoped.New(env.DB, acme), johnActor)

	// test writes: the audited create through the scoped wrapper records its entry and diff
	created, err := s.Tag().Create().SetName("audited").SetNameKey("audited").Save(ctx)
	require.NoError(t, err)
	// test writes: the audited update through the scoped wrapper records its entry and diff
	require.NoError(t, s.Tag().UpdateOneID(created.ID).SetName("renamed").Exec(ctx))
	// test writes: the audited delete through the scoped wrapper records its entry and diff
	require.NoError(t, s.Tag().DeleteOneID(created.ID).Exec(ctx))

	got := auditEntries(t, env)
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"tag.create", "tag.update", "tag.delete"}, actions)
	for _, e := range got {
		assert.Equal(t, johnActor, e.Actor)
		assert.Equal(t, acme, e.WorkspaceID)
		assert.Equal(t, "tag", e.TargetType)
		assert.Equal(t, testhelper.ID(created.ID), e.TargetID)
	}
	assert.Equal(t, "audited", got[0].TargetName)
	createDiff := diffJSON(t, got[0])
	assert.JSONEq(t, `{"name":{"to":"audited"}}`, createDiff)
	assert.Equal(t, "renamed", got[1].TargetName)
	updateDiff := diffJSON(t, got[1])
	assert.JSONEq(t, `{"name":{"from":"audited","to":"renamed"}}`, updateDiff)
	assert.Equal(t, "renamed", got[2].TargetName, "the name is snapshotted before the row is gone")
	deleteDiff := diffJSON(t, got[2])
	assert.JSONEq(t, `{"name":{"from":"renamed"}}`, deleteDiff)
}

func TestAuditedBulkWritesRecordOneEntryPerRow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.Bus.Act(scoped.New(env.DB, acme), johnActor)

	// test writes: an audited bulk create through the scoped wrapper records one entry per row
	_, err := s.Tag().CreateBulk(s.Tag().Create().SetName("bulk-a").SetNameKey("bulk-a"), s.Tag().Create().SetName("bulk-b").SetNameKey("bulk-b")).Save(ctx)
	require.NoError(t, err)
	// test writes: an audited bulk update through the scoped wrapper records one entry per row
	n, err := s.Tag().Update().Where(tag.Name("bulk-a")).SetName("bulk-c").Save(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	// test writes: an audited bulk delete through the scoped wrapper records one entry per row
	n, err = s.Tag().Delete().Where(tag.NameHasPrefix("bulk-")).Exec(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, n)

	actions := lo.Map(auditEntries(t, env), func(e *events.AuditEntry, _ int) string { return string(e.Action) + ":" + e.TargetName })
	assert.ElementsMatch(t, []string{
		"tag.create:bulk-a", "tag.create:bulk-b", "tag.update:bulk-c", "tag.delete:bulk-c", "tag.delete:bulk-b",
	}, actions)
}

// A rolled-back mutation leaves no entry; a joined scope never opens a transaction of its
// own, so the outer transaction decides.
func TestAuditedWriteRollsBackWithItsTransaction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.Bus.Act(scoped.New(env.DB, acme), johnActor)
	boom := errors.New("boom")

	// A failed audited write (unique name) leaves no entry.
	// test writes: a failed audited create through the scoped wrapper leaves no entry
	_, err := s.Tag().Create().SetName("vip").SetNameKey("vip").Save(ctx)
	require.ErrorContains(t, err, "violates unique constraint")
	entries := auditEntries(t, env)
	assert.Empty(t, entries)

	// An outer transaction that rolls back takes the entry with it.
	err = env.Bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		// test writes: an audited create rolled back with its transaction leaves no entry
		require.NoError(t, ts.Tag().Create().SetName("rolled-back").SetNameKey("rolled-back").Exec(ctx))
		return boom
	})
	require.ErrorIs(t, err, boom)
	entries = auditEntries(t, env)
	assert.Empty(t, entries)
	exists, err := scoped.New(env.DB, acme).Tag().Query().Where(tag.Name("rolled-back")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)

	// One that commits keeps the mutation and the entry, under the scope's actor.
	require.NoError(t, env.Bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		// test writes: an audited create committed with its transaction keeps its entry under the scope's actor
		return ts.Tag().Create().SetName("kept").SetNameKey("kept").Exec(ctx)
	}))
	got := auditEntries(t, env)
	targets := lo.Map(got, func(e *events.AuditEntry, _ int) string { return string(e.Action) + ":" + e.TargetName })
	require.Equal(t, []string{"tag.create:kept"}, targets, "WithinScopedTx keeps the actor of the scope")
	assert.Equal(t, johnActor, got[0].Actor)
}

type countingOpener struct{ calls int }

func (o *countingOpener) WithinAuditTx(context.Context, *scoped.Scoped, func(*scoped.Scoped) error) error {
	o.calls++
	return errors.New("a joined scope must not open a transaction")
}

type recordingPublisher struct{ changes []scoped.AuditChange }

func (p *recordingPublisher) PublishAudit(_ context.Context, _ int64, c scoped.AuditChange) error {
	p.changes = append(p.changes, c)
	return nil
}

// "Joined, not nested": a scope bound to a transaction publishes in it and never asks its
// opener for another one. (Under go-txdb a nested transaction would be a savepoint and
// rollback would still pass, so the opener is a stub that counts.)
func TestAuditedWriteJoinsTheTransactionOfItsScope(t *testing.T) {
	env := testhelper.Setup(t)
	opener, pub := &countingOpener{}, &recordingPublisher{}
	s := scoped.New(env.DB, acme).As(johnActor, opener).InTx(env.DB, pub)

	// test writes: an audited create in a scope bound to a transaction joins it instead of opening one
	require.NoError(t, s.Tag().Create().SetName("joined").SetNameKey("joined").Exec(t.Context()))

	assert.Zero(t, opener.calls)
	actions := lo.Map(pub.changes, func(c scoped.AuditChange, _ int) auditaction.Action { return c.Action })
	require.Equal(t, []auditaction.Action{"tag.create"}, actions)
	assert.Equal(t, johnActor, pub.changes[0].Actor)
}

func TestAuditedActorWithoutAnOpenerIsAnError(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, acme).As(johnActor, nil)

	// test writes: an audited create of a scope with no opener is refused
	err := s.Tag().Create().SetName("no-opener").SetNameKey("no-opener").Exec(t.Context())
	require.ErrorIs(t, err, scoped.ErrAuditUnavailable)
}

// Ingest and actor-less scopes take the plain path: no transaction, no entry. The same
// write under a system actor is recorded and labelled.
func TestIngestAndAnonymousScopesAreNeverAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// test writes: an ingest scope's create takes the plain path with no entry
	require.NoError(t, events.Ingest(scoped.New(env.DB, acme)).Tag().Create().SetName("ingested").SetNameKey("ingested").Exec(ctx))
	// test writes: an actor-less scope's create takes the plain path with no entry
	require.NoError(t, scoped.New(env.DB, acme).Tag().Create().SetName("anonymous").SetNameKey("anonymous").Exec(ctx))
	// test writes: a system actor's create is recorded and labelled
	require.NoError(t, env.Bus.Act(scoped.New(env.DB, acme), events.Actor{Kind: events.ActorSystem}).Tag().Create().SetName("by-system").SetNameKey("by-system").Exec(ctx))

	got := auditEntries(t, env)
	targets := lo.Map(got, func(e *events.AuditEntry, _ int) string { return string(e.Action) + ":" + e.TargetName })
	require.Equal(t, []string{"tag.create:by-system"}, targets)
	assert.Equal(t, events.ActorSystem, got[0].Actor.Kind)
}

// An upsert of an audited entity can only be DO NOTHING: an insert is audited, a conflict
// writes and records nothing.
func TestAuditedUpsertRecordsOnlyTheInsert(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.Bus.Act(scoped.New(env.DB, acme), johnActor)
	upsert := func(name string) error {
		// test writes: an audited upsert through the scoped wrapper records only the insert
		return s.Tag().Create().SetName(name).SetNameKey(name).OnConflictColumns(tag.FieldNameKey, tag.FieldWorkspaceID).DoNothing().Exec(ctx)
	}

	require.NoError(t, upsert("upserted"))
	require.ErrorContains(t, upsert("upserted"), "no rows")
	require.ErrorContains(t, upsert("vip"), "no rows")
	entries := auditEntries(t, env)
	targets := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return string(e.Action) + ":" + e.TargetName })
	assert.Equal(t, []string{"tag.create:upserted"}, targets)

	// test writes: an audited upsert that updates on conflict is refused
	err := s.Tag().Create().SetName("x").SetNameKey("x").OnConflictColumns(tag.FieldNameKey, tag.FieldWorkspaceID).Ignore().Exec(ctx)
	require.ErrorIs(t, err, scoped.ErrAuditUpsert)
}

// A sensitive field records only that it changed, never its value; this is the one
// function every audited entity's diff goes through.
func TestAuditDiffRedactsSensitiveFields(t *testing.T) {
	sensitive := map[string]bool{"secret": true}

	created := scoped.AuditDiff(nil, map[string]any{"name": "n", "secret": "s3"}, sensitive)
	updated := scoped.AuditDiff(map[string]any{"name": "n", "secret": "old"}, map[string]any{"name": "n", "secret": "new"}, sensitive)
	deleted := scoped.AuditDiff(map[string]any{"name": "n", "secret": "old"}, nil, sensitive)

	assert.Equal(t, map[string]any{"name": map[string]any{"to": "n"}, "secret": "changed"}, created)
	assert.Equal(t, map[string]any{"secret": "changed"}, updated, "an unchanged field is absent")
	assert.Equal(t, map[string]any{"name": map[string]any{"from": "n"}, "secret": "changed"}, deleted)
	for _, d := range []map[string]any{created, updated, deleted} {
		b, err := json.Marshal(d)
		require.NoError(t, err)
		assert.False(t, strings.Contains(string(b), "s3") || strings.Contains(string(b), "old") || strings.Contains(string(b), "new"))
	}
}

// Every entity that opts in emits on create and delete (so a new annotated entity cannot
// silently miss a wrapper), and an update that changes none of its audited fields records no
// entry. The registry is generated from the schema.
func TestEveryAuditedEntityEmitsOnCreateAndDeleteButNotOnAnUnchangedUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.Bus.Act(scoped.New(env.DB, acme), johnActor)

	entities := scoped.ScopedEntities()
	auditedEntities := lo.Filter(entities, func(e *scoped.ScopedEntity, _ int) bool { return len(e.AuditActions) > 0 })
	require.Subset(t, names(auditedEntities), []string{"Tag", "Automation", "Integration"})
	for _, e := range auditedEntities {
		ids, err := e.IDs(ctx, env.DB, acme)
		require.NoError(t, err)
		require.NotEmpty(t, ids, e.Name)
		foreign, err := e.IDs(ctx, env.DB, globex)
		require.NoError(t, err)
		require.NotEmpty(t, foreign, e.Name)
		// The scope without an actor writes no entry, so a singleton makes room for the planted row
		// unaudited.
		clearSingleton(ctx, t, scoped.New(env.DB, acme), e, ids)
		before := len(auditEntries(t, env))

		// Create a row by planting a copy of Globex's (no unique clash with Acme's rows),
		// pointing its references at Acme rows.
		remap := remapInto(ctx, t, env.DB, entities, acme)
		_, err = e.Replant(ctx, s, foreign[0], scoped.ReplantCreate, remap)
		require.NoError(t, err, e.Name)
		// The planted row is the one Acme gained: the sequence may hand out an id below a fixture row's.
		after, err := e.IDs(ctx, env.DB, acme)
		require.NoError(t, err)
		gained, _ := lo.Difference(after, ids)
		require.NotEmpty(t, gained, e.Name)
		planted := slices.Max(gained)
		// Touch moves only updated_at, which no diff carries.
		require.NoError(t, e.Touch(ctx, s, planted), e.Name)
		require.NoError(t, e.Delete(ctx, s, planted), e.Name)

		got := auditEntries(t, env)[before:]
		plantedID := testhelper.ID(planted)
		facts := lo.Map(got, func(entry *events.AuditEntry, _ int) string {
			return string(entry.Action)[strings.LastIndex(string(entry.Action), ".")+1:] + ":" + entry.TargetID
		})
		require.Equal(t, []string{"create:" + plantedID, "delete:" + plantedID}, facts, e.Name)
		for i, verb := range []string{"create", "delete"} {
			assert.True(t, strings.HasSuffix(string(got[i].Action), "."+verb), "%s: %s", e.Name, got[i].Action)
			assert.Equal(t, johnActor, got[i].Actor, e.Name)
		}
	}
}
