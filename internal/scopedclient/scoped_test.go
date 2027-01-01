package scopedclient_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

func TestScopedOverTransaction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	t.Run("commit keeps the write", func(t *testing.T) {
		tx, err := env.DB.Tx(ctx)
		require.NoError(t, err)
		// test writes: the scoped create over a transaction committing with it is the subject
		created, err := scoped.New(tx.Client(), acme).Tag().Create().
			SetName("via-tx").SetNameKey("via-tx").
			Save(ctx)
		require.NoError(t, err)
		assert.Equal(t, acme, created.WorkspaceID)
		require.NoError(t, tx.Commit())

		got, err := scoped.New(env.DB, acme).Tag().Get(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, "via-tx", got.Name)
	})

	t.Run("a foreign reference is refused inside the transaction", func(t *testing.T) {
		tx, err := env.DB.Tx(ctx)
		require.NoError(t, err)
		// test writes: the scoped create refusing a foreign reference inside a transaction is the subject
		_, err = scoped.New(tx.Client(), acme).ContactTag().Create().
			SetContactID(fixtures.ContactGlobexID).
			SetTagID(fixtures.TagVipID).
			Save(ctx)
		require.ErrorIs(t, err, scoped.ErrNotInWorkspace)
		require.NoError(t, tx.Rollback())
	})

	t.Run("rollback drops the write", func(t *testing.T) {
		tx, err := env.DB.Tx(ctx)
		require.NoError(t, err)
		// test writes: the scoped create over a transaction rolled back with it is the subject
		_, err = scoped.New(tx.Client(), acme).Tag().Create().SetName("via-tx-rolled-back").SetNameKey("via-tx-rolled-back").Save(ctx)
		require.NoError(t, err)
		require.NoError(t, tx.Rollback())

		exists, err := scoped.New(env.DB, acme).Tag().Query().Where(tag.Name("via-tx-rolled-back")).Exist(ctx)
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

func TestScopedOverEventsBusTx(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := env.Bus.WithinTx(ctx, func(c *ent.Client) error {
		// test writes: the scoped create over the bus transaction is the subject
		_, err := scoped.New(c, acme).Tag().Create().
			SetName("via-bus").SetNameKey("via-bus").
			Save(ctx)
		return err
	})
	require.NoError(t, err)
	exists, err := scoped.New(env.DB, acme).Tag().Query().Where(tag.Name("via-bus")).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, exists)

	err = env.Bus.WithinTx(ctx, func(c *ent.Client) error {
		// test writes: the scoped create refusing a foreign reference over the bus transaction is the subject
		_, err := scoped.New(c, acme).ContactTag().Create().
			SetContactID(fixtures.ContactGlobexID).
			SetTagID(fixtures.TagVipID).
			Save(ctx)
		return err
	})
	require.ErrorIs(t, err, scoped.ErrNotInWorkspace)

	// The scoped read over the bus's client is confined too.
	err = env.Bus.WithinTx(ctx, func(c *ent.Client) error {
		_, err := scoped.New(c, acme).Tag().Get(ctx, fixtures.TagGlobexID)
		require.True(t, ent.IsNotFound(err))
		return nil
	})
	require.NoError(t, err)
}

func TestScopedConditionalBulkUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acmeScope := scoped.New(env.DB, acme)

	t.Run("a claim wins once", func(t *testing.T) {
		claim := func() int {
			// test writes: the scoped conditional update claiming a row once is the subject
			n, err := acmeScope.Broadcast().Update().
				Where(broadcast.ID(fixtures.BroadcastScheduledID), broadcast.SendStateEQ(sendstate.Scheduled)).
				SetSendState(sendstate.Sending).
				SetSendingStartedAt(time.Now()).
				Save(ctx)
			require.NoError(t, err)
			return n
		}
		assert.Equal(t, 1, claim())
		assert.Equal(t, 0, claim(), "the fence stops the second claim")
	})

	t.Run("a foreign row is never claimed", func(t *testing.T) {
		// test writes: the scoped update never claiming a foreign row is the subject
		n, err := acmeScope.Broadcast().Update().
			Where(broadcast.ID(fixtures.BroadcastGlobexID)).
			SetSendState(sendstate.Sending).
			Save(ctx)
		require.NoError(t, err)
		assert.Zero(t, n)
		got, err := env.Unscoped.Broadcast.Get(ctx, fixtures.BroadcastGlobexID)
		require.NoError(t, err)
		assert.NotEqual(t, sendstate.Sending, got.SendState)
	})

	t.Run("update-by-id carries an extra fence", func(t *testing.T) {
		// test writes: the scoped update-by-id carrying an extra fence is the subject
		err := acmeScope.Broadcast().UpdateOneID(fixtures.BroadcastDraftID).
			Where(broadcast.SendStateEQ(sendstate.Sent)).
			SetName("fenced").
			Exec(ctx)
		assert.True(t, ent.IsNotFound(err))
	})

	t.Run("a reference set by a bulk update is refused naming the edge", func(t *testing.T) {
		// A refused write aborts the transaction it runs in, so it runs in one of its own.
		err := inAcme(ctx, env, func(s *scoped.Scoped) error {
			// test writes: the scoped bulk update verifying a reference it sets is the subject
			return s.Broadcast().Update().
				Where(broadcast.ID(fixtures.BroadcastDraftID)).
				SetSegmentID(fixtures.SegmentGlobexID).
				Exec(ctx)
		})
		require.ErrorIs(t, err, scoped.ErrNotInWorkspace)
		assert.ErrorContains(t, err, "segment: Segment")
	})
}

func TestScopedConditionalBulkDelete(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// test writes: the scoped conditional bulk delete confined to its Workspace is the subject
	n, err := scoped.New(env.DB, acme).Tag().Delete().Where(tag.NameNEQ("")).Exec(ctx)
	require.NoError(t, err)
	assert.Positive(t, n)

	mine, err := env.Unscoped.Tag.Query().Where(tag.WorkspaceID(acme)).All(ctx)
	require.NoError(t, err)
	assert.Empty(t, mine, "every Acme tag is deleted")
	foreign, err := env.Unscoped.Tag.Query().Where(tag.WorkspaceID(globex)).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.TagGlobexID}, foreign, "the foreign tag is left")
}

func TestScopedUpsert(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acmeScope := scoped.New(env.DB, acme)

	t.Run("ignore converges on one row", func(t *testing.T) {
		for range 2 {
			// test writes: the scoped upsert converging on one row is the subject
			require.NoError(t, acmeScope.Tag().Create().SetName("upserted").SetNameKey("upserted").
				OnConflictColumns(tag.FieldNameKey, tag.FieldWorkspaceID).Ignore().Exec(ctx))
		}
		upserted, err := acmeScope.Tag().Query().Where(tag.Name("upserted")).Only(ctx)
		require.NoError(t, err, "one row")
		assert.Equal(t, "upserted", upserted.NameKey)
		assert.Equal(t, acme, upserted.WorkspaceID)
	})

	t.Run("update new values on the unique key", func(t *testing.T) {
		vip, err := acmeScope.Tag().Get(ctx, fixtures.TagVipID)
		require.NoError(t, err)
		// test writes: the scoped upsert updating new values on the unique key is the subject
		id, err := acmeScope.Tag().Create().SetName("Very important").SetNameKey(vip.NameKey).
			OnConflictColumns(tag.FieldNameKey, tag.FieldWorkspaceID).
			Update(func(u *scoped.TagScopedUpsert) { u.UpdateName() }).
			ID(ctx)
		require.NoError(t, err)
		assert.Equal(t, int64(fixtures.TagVipID), id)
		got, err := acmeScope.Tag().Get(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, "Very important", got.Name)
	})

	t.Run("a foreign reference is refused", func(t *testing.T) {
		err := inAcme(ctx, env, func(s *scoped.Scoped) error {
			// test writes: the scoped upsert refusing a foreign reference is the subject
			return s.BroadcastRecipient().Create().
				SetBroadcastID(fixtures.BroadcastDraftID).
				SetContactID(fixtures.ContactGlobexID).
				OnConflictColumns(broadcastrecipient.FieldWorkspaceID, broadcastrecipient.FieldBroadcastID, broadcastrecipient.FieldContactID).
				Ignore().
				Exec(ctx)
		})
		require.ErrorIs(t, err, scoped.ErrNotInWorkspace)
		assert.ErrorContains(t, err, "contact: Contact")
	})

	t.Run("a conflicting row of another Workspace is not updated", func(t *testing.T) {
		// tracked_links.token is unique across Workspaces, so this conflicts with Globex's row.
		foreign, err := env.Unscoped.TrackedLink.Get(ctx, fixtures.TrackedLinkGlobexID)
		require.NoError(t, err)
		// test writes: the scoped upsert leaving the conflicting row of another Workspace alone is the subject
		err = scoped.New(env.DB, acme).TrackedLink().Create().
			SetToken(foreign.Token).
			SetURL("https://example.com/hijack").
			OnConflictColumns(trackedlink.FieldToken).
			Update(func(u *scoped.TrackedLinkScopedUpsert) { u.UpdateUpdatedAt() }).
			Exec(ctx)
		// Whether the database reports the unmatched row as an error is its business;
		// the foreign row must be exactly as it was.
		_ = err
		got, err := env.Unscoped.TrackedLink.Get(ctx, fixtures.TrackedLinkGlobexID)
		require.NoError(t, err)
		assert.Equal(t, foreign.URL, got.URL)
		assert.WithinDuration(t, foreign.UpdatedAt, got.UpdatedAt, 0)
		assert.Equal(t, globex, got.WorkspaceID)
	})
}

func TestScopedCreateBulk(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acmeScope := scoped.New(env.DB, acme)
	br := acmeScope.BroadcastRecipient()

	newRecipient := func(contactID int64) *scoped.BroadcastRecipientScopedCreate {
		// test writes: the scoped bulk create builder is the subject
		return br.Create().SetBroadcastID(fixtures.BroadcastDraftID).SetContactID(contactID)
	}

	t.Run("one foreign reference refuses the whole batch", func(t *testing.T) {
		err := inAcme(ctx, env, func(s *scoped.Scoped) error {
			tbr := s.BroadcastRecipient()
			create := func(contactID int64) *scoped.BroadcastRecipientScopedCreate {
				// test writes: the scoped bulk create refusing a batch with one foreign reference is the subject
				return tbr.Create().SetBroadcastID(fixtures.BroadcastDraftID).SetContactID(contactID)
			}
			// test writes: the scoped bulk create refusing a batch with one foreign reference is the subject
			return tbr.CreateBulk(create(fixtures.ContactAliceID), create(fixtures.ContactGlobexID)).Exec(ctx)
		})
		require.ErrorIs(t, err, scoped.ErrNotInWorkspace)
		require.ErrorContains(t, err, "contact: Contact")
		rows, err := br.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID)).All(ctx)
		require.NoError(t, err)
		assert.Empty(t, rows)
	})

	t.Run("creates the rows in the Workspace, idempotently with on-conflict ignore", func(t *testing.T) {
		for range 2 {
			// test writes: the scoped bulk create idempotent with on-conflict ignore is the subject
			require.NoError(t, br.CreateBulk(
				newRecipient(fixtures.ContactAliceID),
				newRecipient(fixtures.ContactBobID),
			).OnConflictColumns(broadcastrecipient.FieldWorkspaceID, broadcastrecipient.FieldBroadcastID, broadcastrecipient.FieldContactID).Ignore().Exec(ctx))
		}
		rows, err := br.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID)).All(ctx)
		require.NoError(t, err)
		contactIDs := lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
		require.ElementsMatch(t, []int64{fixtures.ContactAliceID, fixtures.ContactBobID}, contactIDs)
		for _, r := range rows {
			assert.Equal(t, acme, r.WorkspaceID)
		}
	})

	t.Run("creates a batch of references to own rows", func(t *testing.T) {
		contacts := []int64{fixtures.ContactAliceID, fixtures.ContactBobID, fixtures.ContactCarolID}
		builders := make([]*scoped.BroadcastRecipientScopedCreate, len(contacts))
		for i, id := range contacts {
			// test writes: the scoped create builders of a batch are the subject
			builders[i] = br.Create().SetBroadcastID(fixtures.BroadcastAuthoredID).SetContactID(id)
		}
		// test writes: the scoped bulk create of references to own rows is the subject
		require.NoError(t, br.CreateBulk(builders...).Exec(ctx))
		rows, err := br.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastAuthoredID)).All(ctx)
		require.NoError(t, err)
		assert.ElementsMatch(t, contacts, lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }))
	})

	t.Run("a builder of another scope is refused", func(t *testing.T) {
		// test writes: the scoped create builder of another scope is the subject
		other := scoped.New(env.DB, globex).BroadcastRecipient().Create().
			SetBroadcastID(fixtures.BroadcastGlobexID).SetContactID(fixtures.ContactGlobexID)
		// test writes: the scoped bulk create refusing a builder of another scope is the subject
		err := br.CreateBulk(other).Exec(ctx)
		assert.ErrorIs(t, err, scoped.ErrNotInWorkspace)
	})
}

func TestScopedGroupBy(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	actions, err := scoped.New(env.DB, acme).Event().Query().GroupBy(event.FieldAction).Strings(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, actions)
	assert.NotContains(t, actions, fixtures.EventGlobexAction)

	foreign, err := scoped.New(env.DB, globex).Event().Query().GroupBy(event.FieldAction).Strings(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.EventGlobexAction}, foreign)
}

func TestScopedWorkspaceIsTheOwnRow(t *testing.T) {
	env := testhelper.Setup(t)

	ws, err := scoped.New(env.DB, fixtures.GlobexID).Workspace(t.Context())
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.GlobexID, ws.ID)
	assert.EqualValues(t, fixtures.GlobexID, ws.ID)
}

// Modify hands a modifier assignment-only access: it can compute a column, but an
// assignment to workspace_id is refused and never moves a row to another Workspace.
func TestScopedUpdateModifyCannotAssignTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, acme)

	// test writes: the scoped update's computed assignment on a regular column is the subject
	n, err := s.ConnectionLimiter().Update().
		Modify(func(a *scoped.ScopedAssign) { a.Set("second_tokens", 0.5) }).
		Save(ctx)
	require.NoError(t, err)
	assert.Positive(t, n, "a computed assignment on a regular column goes through")

	// test writes: the scoped update refusing an assignment to workspace_id is the subject
	_, err = s.ConnectionLimiter().Update().
		Modify(func(a *scoped.ScopedAssign) { a.Set("workspace_id", globex) }).
		Save(ctx)
	require.ErrorIs(t, err, scoped.ErrWorkspaceAssign)

	row, err := env.Unscoped.ConnectionLimiter.Get(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, acme, row.WorkspaceID, "the row stayed in its Workspace")
}
