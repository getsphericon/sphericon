package entclient_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspacefeed"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"
)

// Every update of an edited row that changes something moves its revision (ADR 0119, ADR 0168): no
// column is exempt, whoever writes it, so the delivery worker's turn-off of an endpoint makes an
// open editor stale as an owner's edit does.
func TestEveryUpdateThatChangesSomethingMovesTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.WebhookCodebasicsID)
	revision := func() int64 {
		t.Helper()
		return env.Unscoped.WebhookEndpoint.GetX(ctx, id).Revision
	}
	before := revision()

	// test writes: the update of an edited row moving its revision is the subject
	env.Unscoped.WebhookEndpoint.UpdateOneID(id).SetURL("https://hooks.example.com/renamed").ExecX(ctx)
	assert.Equal(t, before+1, revision(), "a column an editor sends")

	// test writes: the update of a column no editor sends moving the revision is the subject
	env.Unscoped.WebhookEndpoint.UpdateOneID(id).AddHealthGeneration(1).ExecX(ctx)
	assert.Equal(t, before+2, revision(), "a column no editor sends")

	// test writes: the job's update moving the revision is the subject
	env.Unscoped.WebhookEndpoint.UpdateOneID(id).SetDisabledAt(time.Now()).SetDisabledReason(webhookdisabled.ReasonGone).ExecX(ctx)
	assert.Equal(t, before+3, revision(), "a job's write")
}

// An update that writes no column but updated_at (a Contact's Tag change touches the Contact) is a
// write of what an editor shows: it moves the revision.
func TestAnUpdateOfNoColumnMovesTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID).Revision

	// test writes: an update that names no column moving the revision is the subject
	env.Unscoped.Contact.UpdateOneID(fixtures.ContactAliceID).ExecX(ctx)

	assert.Equal(t, before+1, env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID).Revision)
}

// The write stamp alone says that something beside the row changed: a Warehouse feed sends the row again, and who
// edits it sees no change. With another column it is an update like any other.
func TestAnUpdateOfTheStampAloneIsNoChangeOfTheRow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)

	// test writes: an update of the stamp alone keeping the revision is the subject
	env.Unscoped.Contact.Update().Where(contact.ID(fixtures.ContactAliceID)).SetWrittenXid(0).ExecX(ctx)
	stamped := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	// test writes: an update of the stamp and of a column moving the revision is the subject
	env.Unscoped.Contact.Update().Where(contact.ID(fixtures.ContactAliceID)).SetWrittenXid(0).SetLastName("Okafor").ExecX(ctx)
	edited := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)

	assert.Greater(t, stamped.WrittenXid, before.WrittenXid)
	assert.Equal(t, before.Revision, stamped.Revision)
	assert.Equal(t, before.UpdatedAt, stamped.UpdatedAt)
	assert.Equal(t, before.Revision+1, edited.Revision)
	assert.True(t, edited.UpdatedAt.After(before.UpdatedAt))
}

// A write that changes nothing writes nothing (ADR 0119): an update that sets every column it names
// to the value the row holds moves neither the revision nor updated_at, so a save that changed
// nothing leaves every open editor fresh.
func TestAnUpdateThatChangesNothingWritesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)

	// test writes: an update that changes nothing writing nothing is the subject
	got := env.Unscoped.EmailTemplate.UpdateOneID(before.ID).SetName(before.Name).SetSubject(before.Subject).SaveX(ctx)

	after := env.Unscoped.EmailTemplate.GetX(ctx, before.ID)
	assert.Equal(t, before.Revision, after.Revision)
	assert.True(t, before.UpdatedAt.Equal(after.UpdatedAt), "updated_at stays")
	assert.Equal(t, before.Revision, got.Revision, "the update returns the row as it is")
}

// What a write that changes nothing is: a JSON value compares by value, whatever the order of its
// keys, and a time at the microseconds Postgres keeps; an edge change, a sealed column (sealed anew,
// the same plaintext reads as new ciphertext) and a no-op over a stale revision are no no-ops. Each
// case writes over the state a fixture row holds: Acme holds no second-factor requirement, Umbrella
// holds one since 2026-03-01.
func TestWhatAnUnchangedWriteIs(t *testing.T) {
	cases := []struct {
		name      string
		workspace int64 // the Workspace whose stamp the write is compared on
		write     func(ctx context.Context, t *testing.T, env *testhelper.TestEnv) error
		unchanged bool
	}{
		{
			name:      "JSON with its keys reordered",
			workspace: fixtures.AcmeID,
			write: func(ctx context.Context, t *testing.T, env *testhelper.TestEnv) error {
				t.Helper()
				// The stored document read back and written with its keys in another order.
				var doc []map[string]any
				require.NoError(t, json.Unmarshal(env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID).Doc, &doc))
				reordered, err := json.Marshal(doc)
				require.NoError(t, err)
				require.NotEqual(t, string(env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID).Doc), string(reordered), "the keys are in another order")
				// test writes: a JSON value compared by value, whatever its key order, is the subject
				return env.Unscoped.EmailTemplate.UpdateOneID(fixtures.TemplateWelcomeID).SetDoc(reordered).Exec(ctx)
			},
			unchanged: true,
		},
		{
			name:      "JSON of another value",
			workspace: fixtures.AcmeID,
			write: func(ctx context.Context, _ *testing.T, env *testhelper.TestEnv) error {
				// test writes: a JSON value of another value moving the revision is the subject
				return env.Unscoped.EmailTemplate.UpdateOneID(fixtures.TemplateWelcomeID).SetDoc(json.RawMessage(`[{"a":2}]`)).Exec(ctx)
			},
		},
		{
			name:      "a time with nanoseconds",
			workspace: fixtures.UmbrellaID,
			write: func(ctx context.Context, _ *testing.T, env *testhelper.TestEnv) error {
				stored := *env.DB.Workspace.GetX(ctx, fixtures.UmbrellaID).SecondFactorRequiredAt
				// test writes: a time compared at the microseconds Postgres keeps is the subject
				return env.DB.Workspace.UpdateOneID(fixtures.UmbrellaID).SetSecondFactorRequiredAt(stored.Add(100 * time.Nanosecond)).Exec(ctx)
			},
			unchanged: true,
		},
		{
			name:      "a time a microsecond later",
			workspace: fixtures.UmbrellaID,
			write: func(ctx context.Context, _ *testing.T, env *testhelper.TestEnv) error {
				stored := *env.DB.Workspace.GetX(ctx, fixtures.UmbrellaID).SecondFactorRequiredAt
				// test writes: a time a microsecond later moving the revision is the subject
				return env.DB.Workspace.UpdateOneID(fixtures.UmbrellaID).SetSecondFactorRequiredAt(stored.Add(time.Microsecond)).Exec(ctx)
			},
		},
		{
			name:      "a sealed column sealed anew",
			workspace: fixtures.AcmeID,
			write: func(ctx context.Context, t *testing.T, env *testhelper.TestEnv) error {
				t.Helper()
				plaintext, err := testhelper.Cipher(t).Decrypt(env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeDefaultID).ConfigEncrypted)
				require.NoError(t, err)
				// test writes: a sealed column sealed anew moving the revision is the subject
				return env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetConfigEncrypted(seal(t, string(plaintext))).Exec(ctx)
			},
		},
		{
			name:      "a column cleared that holds nothing",
			workspace: fixtures.AcmeID,
			write: func(ctx context.Context, _ *testing.T, env *testhelper.TestEnv) error {
				// test writes: clearing a column that holds nothing changing nothing is the subject
				return env.DB.Workspace.UpdateOneID(fixtures.AcmeID).ClearSecondFactorRequiredAt().Exec(ctx)
			},
			unchanged: true,
		},
		{
			name:      "a column cleared that holds a value",
			workspace: fixtures.UmbrellaID,
			write: func(ctx context.Context, _ *testing.T, env *testhelper.TestEnv) error {
				// test writes: clearing a column that holds a value moving the revision is the subject
				return env.DB.Workspace.UpdateOneID(fixtures.UmbrellaID).ClearSecondFactorRequiredAt().Exec(ctx)
			},
		},
		{
			name:      "a value set where the row holds nothing",
			workspace: fixtures.AcmeID,
			write: func(ctx context.Context, _ *testing.T, env *testhelper.TestEnv) error {
				// test writes: setting a value where the row holds nothing moving the revision is the subject
				return env.DB.Workspace.UpdateOneID(fixtures.AcmeID).SetSecondFactorRequiredAt(time.Date(2026, 3, 1, 12, 0, 0, 123456789, time.UTC)).Exec(ctx)
			},
		},
		{
			name:      "an edge change, even one that moves no row",
			workspace: fixtures.AcmeID,
			write: func(ctx context.Context, _ *testing.T, env *testhelper.TestEnv) error {
				// test writes: an edge change that moves no row moving the revision is the subject
				return env.DB.Workspace.UpdateOneID(fixtures.AcmeID).RemoveTagIDs(fixtures.TagGlobexID).Exec(ctx)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			before := revisionOf(ctx, env, tc.workspace)

			err := tc.write(ctx, t, env)
			after := revisionOf(ctx, env, tc.workspace)

			require.NoError(t, err)
			assert.Equal(t, tc.unchanged, before == after, "the write leaves the revision and updated_at: %v", tc.unchanged)
		})
	}
}

// A write that changes nothing over a revision the row has moved past is refused like any other.
func TestANoOpOverAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)

	// test writes: a no-op write over a stale revision being refused is the subject
	err := env.Unscoped.EmailTemplate.UpdateOneID(before.ID).Where(emailtemplate.Revision(before.Revision - 1)).SetName(before.Name).Exec(ctx)

	assert.True(t, ent.IsNotFound(err), "%v", err)
}

// A write that changes something reads nothing first: the UPDATE itself is conditioned on changing
// the row, so no query of the row precedes it.
func TestAChangeIsWrittenWithoutReadingTheRowFirst(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	queries := testhelper.CountQueries(env)

	// test writes: the statements a changing write sends are the subject
	env.Unscoped.EmailTemplate.UpdateOneID(fixtures.TemplateWelcomeID).SetName("Renamed").ExecX(ctx)

	read := queries.Load()
	assert.Zero(t, read)
}

// The condition is the update's own: a write of several columns, each of which another row holds
// otherwise, moves only the row it names.
func TestAConditionedWriteMovesOnlyItsRow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	other := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateAuthoredID).Revision
	welcome := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)

	// test writes: the condition of a conditioned write moving only its row is the subject
	env.Unscoped.EmailTemplate.UpdateOneID(welcome.ID).SetName(welcome.Name).SetSubject("Renamed").ExecX(ctx)

	assert.Equal(t, welcome.Revision+1, env.Unscoped.EmailTemplate.GetX(ctx, welcome.ID).Revision)
	assert.Equal(t, other, env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateAuthoredID).Revision)
}

// A write that changes nothing inside a transaction leaves the transaction's other writes, before
// and after it, to commit with it.
func TestANoOpInsideATransactionKeepsItsOtherWrites(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	welcome := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the writes before and after a no-op committing with the transaction are the subject
		testhelper.UnscopedOf(tx).EmailTemplate.UpdateOneID(fixtures.TemplateAuthoredID).SetName("Before").ExecX(ctx)
		// test writes: a no-op inside a transaction is the subject
		testhelper.UnscopedOf(tx).EmailTemplate.UpdateOneID(welcome.ID).SetName(welcome.Name).ExecX(ctx)
		// test writes: the writes before and after a no-op committing with the transaction are the subject
		return testhelper.UnscopedOf(tx).EmailTemplate.UpdateOneID(fixtures.TemplateAuthoredID).SetSubject("After").Exec(ctx)
	})

	authored := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateAuthoredID)
	assert.Equal(t, []string{"Before", "After"}, []string{authored.Name, authored.Subject})
	assert.Equal(t, welcome.Revision, env.Unscoped.EmailTemplate.GetX(ctx, welcome.ID).Revision)
}

// The hooks after Revision record nothing for a write that changes nothing: it reaches them as a
// write that failed, so a Workspace discarded again at the moment it holds takes no new position in
// the Service feed.
func TestANoOpTakesNoPositionInTheFeed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	discard := func(tx *ent.Client) error {
		// test writes: the first discard takes a feed position (asserted) and its repeat at the moment the Workspace holds takes none
		return tx.Workspace.UpdateOneID(fixtures.AcmeID).SetDiscardedAt(at).Exec(ctx)
	}
	position := func() int64 {
		return env.DB.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(fixtures.AcmeID)).OnlyX(ctx).FeedPosition
	}
	start := position()
	env.Feed(t, discard)
	before := position()
	require.Greater(t, before, start, "a discard takes a position")

	env.Feed(t, discard)

	assert.Equal(t, before, position())
}

// A guard decides before looking at any row: outside a transaction it refuses a write of a column
// its hook keeps even when the write would change nothing, as it refuses the write itself.
func TestAGuardRefusesANoOpOfAColumnItKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// Bluth is discarded already: the write names the moment it holds.
	at := *env.DB.Workspace.GetX(ctx, fixtures.BluthID).DiscardedAt

	// test writes: the guard refusing a no-op write of a column it keeps is the subject
	err := env.DB.Workspace.UpdateOneID(fixtures.BluthID).SetDiscardedAt(at).Exec(ctx)

	assert.ErrorIs(t, err, workspacefeed.ErrNeedsTransaction)
}

// stamp is what moves on a write of the rows the cases touch: the revision and updated_at of each.
type stamp struct {
	template, workspace, integration       int64
	templateAt, workspaceAt, integrationAt time.Time
}

func revisionOf(ctx context.Context, env *testhelper.TestEnv, workspace int64) stamp {
	tpl := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	ws := env.DB.Workspace.GetX(ctx, workspace)
	in := env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeDefaultID)
	return stamp{tpl.Revision, ws.Revision, in.Revision, tpl.UpdatedAt.UTC(), ws.UpdatedAt.UTC(), in.UpdatedAt.UTC()}
}

func seal(t *testing.T, plaintext string) string {
	t.Helper()
	sealed, err := testhelper.Cipher(t).Encrypt([]byte(plaintext))
	require.NoError(t, err)
	return sealed
}

// A hard delete of an Event leaves a removal for each row it deletes, in the transaction of the
// delete, however the delete is made: the Analytics store follows it (ADR 0347).
func TestAHardDeleteOfEventsRecordsAHardRemovalForEachRow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	doomed := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactAliceID)).IDsX(ctx)
	require.NotEmpty(t, doomed, "the fixture Contact has Events")

	// test writes: the delete the removals record is the subject
	env.Unscoped.Event.Delete().Where(event.ContactID(fixtures.ContactAliceID)).ExecX(ctx)

	got := env.Unscoped.AnalyticsRemoval.Query().Where(analyticsremoval.WorkspaceID(fixtures.AcmeID), analyticsremoval.KindEQ(analyticsremovalkind.Event)).AllX(ctx)
	ids := lo.Map(got, func(r *ent.AnalyticsRemoval, _ int) int64 { return *r.SubjectID })
	assert.ElementsMatch(t, doomed, ids)
}
