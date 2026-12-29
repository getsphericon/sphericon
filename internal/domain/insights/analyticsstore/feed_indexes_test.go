package analyticsstore_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// writeFollowed writes n rows of every table followed by its write stamp in the Workspace, in the
// transaction tx.
func writeFollowed(t *testing.T, tx *ent.Tx, workspaceID int64, prefix string, n int) {
	t.Helper()
	ctx := t.Context()
	s := tx.Client().Scoped(workspaceID)
	unscoped := testhelper.UnscopedOf(tx.Client())
	rows := lo.Range(n)
	// test writes: the Contacts whose indexes are the subject
	require.NoError(t, s.Contact().CreateBulk(lo.Map(rows, func(int, int) *ent.ContactScopedCreate {
		return s.Contact().Create().SetSource(contactsource.Manual)
	})...).Exec(ctx))
	// test writes: the Events whose indexes are the subject
	require.NoError(t, s.Event().CreateBulk(lo.Map(rows, func(int, int) *ent.EventScopedCreate {
		return s.Event().Create().SetAction("page.viewed")
	})...).Exec(ctx))
	// test writes: the Orders whose indexes are the subject
	orders, err := s.Order().CreateBulk(lo.Map(rows, func(i, _ int) *ent.OrderScopedCreate {
		return s.Order().Create().SetOrderID(fmt.Sprintf("%s-%d", prefix, i)).SetCurrency("USD")
	})...).Save(ctx)
	require.NoError(t, err)
	// test writes: the Order movements whose indexes are the subject
	require.NoError(t, s.OrderMovement().CreateBulk(lo.Map(orders, func(o *ent.Order, _ int) *ent.OrderMovementScopedCreate {
		return s.OrderMovement().Create().SetOrderID(o.ID).SetKind(orderfactkind.Completed).SetCurrency("USD").
			SetChange(decimal.NewFromInt(1)).SetOccurredAt(time.Now())
	})...).Exec(ctx))
	// test writes: the removals whose indexes are the subject
	require.NoError(t, unscoped.AnalyticsRemoval.CreateBulk(lo.Map(rows, func(i, _ int) *ent.AnalyticsRemovalCreate {
		return unscoped.AnalyticsRemoval.Create().SetWorkspaceID(workspaceID).SetKind(analyticsremovalkind.Event).SetSubjectID(int64(i + 1))
	})...).Exec(ctx))
}

// committed runs write in a transaction, commits it and returns the transaction's id.
func committed(t *testing.T, env *testhelper.TestEnv, write func(tx *ent.Tx)) uint64 {
	t.Helper()
	tx, err := env.DB.Tx(t.Context())
	require.NoError(t, err)
	xid := writingTransaction(t, tx)
	write(tx)
	require.NoError(t, tx.Commit())
	return xid
}

// planOf is PostgreSQL's plan of the query, the statistics of the table brought up to date first.
func planOf(t *testing.T, env *testhelper.TestEnv, table, query string) string {
	t.Helper()
	tx, err := env.DB.Tx(t.Context())
	require.NoError(t, err)
	defer func() { require.NoError(t, tx.Rollback()) }()
	conn, ok := tx.Underlying().(*db.Tx)
	require.True(t, ok, "the client runs on the application's driver")
	// raw sql: ANALYZE is a server command.
	require.NoError(t, conn.Exec(t.Context(), "ANALYZE "+table, []any{}, nil))
	var rows entsql.Rows
	// raw sql: EXPLAIN is a server command.
	require.NoError(t, conn.Query(t.Context(), "EXPLAIN "+query, []any{}, &rows))
	defer cleanup.Close(rows, "the query plan")
	var lines []string
	require.NoError(t, entsql.ScanSlice(rows, &lines))
	return strings.Join(lines, "\n")
}

// A Warehouse feed reads what one Workspace wrote between two transactions (ADR 0417): among the
// writes of others, that read takes the index that starts with the Workspace.
func TestOneWorkspacesChangesAreReadByTheIndexThatStartsWithIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	// Few of the old writes and few of the new ones are Acme's: an index of the Workspace alone
	// reads its history, and one of the stamp alone reads every Workspace's new writes.
	committed(t, env, func(tx *ent.Tx) {
		writeFollowed(t, tx, fixtures.AcmeID, "acme-old", 500)
		writeFollowed(t, tx, fixtures.InitechID, "initech-old", 4000)
	})
	position := committed(t, env, func(tx *ent.Tx) {
		writeFollowed(t, tx, fixtures.InitechID, "initech-new", 500)
		writeFollowed(t, tx, fixtures.AcmeID, "acme-new", 5)
	})
	horizon := committed(t, env, func(*ent.Tx) {})

	for table, index := range map[string]string{
		"contacts":           "contact_workspace_id_written_xid_id",
		"events":             "event_workspace_id_written_xid_id",
		"orders":             "order_workspace_id_written_xid_id",
		"order_movements":    "ordermovement_workspace_id_written_xid_id",
		"analytics_removals": "analyticsremoval_workspace_id_written_xid_id",
	} {
		t.Run(table, func(t *testing.T) {
			plan := planOf(t, env, table, fmt.Sprintf(
				"SELECT id FROM %s WHERE workspace_id = %d AND written_xid >= '%d'::xid8 AND written_xid < '%d'::xid8 ORDER BY written_xid, id",
				table, fixtures.AcmeID, position, horizon))

			assert.Contains(t, plan, index)
		})
	}
}
