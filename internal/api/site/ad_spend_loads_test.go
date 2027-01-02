package site_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adspendload"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// A file of ad spend is undone by its load (ADR 0427). The loads of Adundo, which Uma owns, are named after what is
// left of them (fixtures/ad_spend_loads.yml): the later one took a day over from the earlier.

// adundoRows are the rows of Adundo as the fixtures hold them. The day that both files gave is also one of an entry
// by hand and of the API, in this order.
var adundoRows = []string{
	"2026-02-01 /Brand 3 USD", "2026-03-01 /Brand 10 USD", "2026-03-02 /Brand 21 USD", "2026-03-02 /Brand 1 USD",
	"2026-03-02 /Brand 2 USD", "2026-03-03 /Brand 30 USD", "2026-03-04 /Brand 4 USD", "2026-03-05 /Brand 5 USD",
}

// adundoLoads are the loads of Adundo, in the order they were made.
var adundoLoads = []int64{
	fixtures.AdSpendLoadAdundoEarlierID, fixtures.AdSpendLoadAdundoLaterID, fixtures.AdSpendLoadAdundoTakenOverID,
	fixtures.AdSpendLoadAdundoDeactivatedID, fixtures.AdSpendLoadAdundoOrphanID,
}

// adSpendLoadsOf are the stored loads of the Workspace, the earliest first.
func adSpendLoadsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []*ent.AdSpendLoad {
	t.Helper()
	loads, err := env.Unscoped.AdSpendLoad.Query().Where(adspendload.WorkspaceID(workspaceID)).Order(adspendload.ByID()).All(t.Context())
	require.NoError(t, err)
	return loads
}

func adSpendLoadIDs(loads []*ent.AdSpendLoad) []int64 {
	return lo.Map(loads, func(l *ent.AdSpendLoad, _ int) int64 { return l.ID })
}

// assertAdundoStays fails unless Adundo has every row and every load of its fixtures.
func assertAdundoStays(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	rows := adSpendLines(adSpendOf(t, env, fixtures.AdundoID))
	assert.Equal(t, adundoRows, rows)
	loads := adSpendLoadIDs(adSpendLoadsOf(t, env, fixtures.AdundoID))
	assert.Equal(t, adundoLoads, loads)
}

// spendLoads and undoSpendLoad are steps of the walk of audit_explicit_test.go.
func spendLoads(t *testing.T, c *siteapi.Client, workspaceID int64) []siteapi.SiteAdSpendLoadResource {
	t.Helper()
	list, err := c.SiteAdSpendLoadsList(t.Context(), siteapi.SiteAdSpendLoadsListParams{WorkspaceID: idStr(workspaceID)})
	require.NoError(t, err)
	return list.Items
}

func undoSpendLoad(t *testing.T, c *siteapi.Client, workspaceID int64, id siteapi.EntityID, rows int32) error {
	t.Helper()
	// test writes: the caller checks the undo
	return c.SiteAdSpendLoadsUndo(t.Context(), fakeUndoAdSpendLoadForm(rows),
		siteapi.SiteAdSpendLoadsUndoParams{WorkspaceID: idStr(workspaceID), AdSpendLoadID: id})
}

func adundoUndoParams(load int64) siteapi.SiteAdSpendLoadsUndoParams {
	return siteapi.SiteAdSpendLoadsUndoParams{WorkspaceID: eid(fixtures.AdundoID), AdSpendLoadID: eid(load)}
}

// The rows of an entry, of the API, of other loads and of a file from before the loads stay, and no value that a load
// replaced comes back.
func TestSiteAdSpendLoadsUndoDeletesTheRowsThatAreStillOfTheLoad(t *testing.T) {
	for name, tc := range map[string]struct {
		load        int64
		confirmed   int32
		rows        []string
		loads       []int64
		auditedDiff map[string]any
	}{
		"one that lost a row to a later file": {
			fixtures.AdSpendLoadAdundoEarlierID, 1,
			[]string{
				"2026-02-01 /Brand 3 USD", "2026-03-02 /Brand 21 USD", "2026-03-02 /Brand 1 USD", "2026-03-02 /Brand 2 USD",
				"2026-03-03 /Brand 30 USD", "2026-03-04 /Brand 4 USD", "2026-03-05 /Brand 5 USD",
			},
			[]int64{
				fixtures.AdSpendLoadAdundoLaterID, fixtures.AdSpendLoadAdundoTakenOverID,
				fixtures.AdSpendLoadAdundoDeactivatedID, fixtures.AdSpendLoadAdundoOrphanID,
			},
			map[string]any{adspend.DiffDeleted: 1.0, adspend.DiffReplaced: 0.0},
		},
		"one that replaced a row": {
			fixtures.AdSpendLoadAdundoLaterID, 2,
			[]string{
				"2026-02-01 /Brand 3 USD", "2026-03-01 /Brand 10 USD", "2026-03-02 /Brand 1 USD", "2026-03-02 /Brand 2 USD",
				"2026-03-04 /Brand 4 USD", "2026-03-05 /Brand 5 USD",
			},
			[]int64{
				fixtures.AdSpendLoadAdundoEarlierID, fixtures.AdSpendLoadAdundoTakenOverID,
				fixtures.AdSpendLoadAdundoDeactivatedID, fixtures.AdSpendLoadAdundoOrphanID,
			},
			map[string]any{adspend.DiffDeleted: 2.0, adspend.DiffReplaced: 1.0},
		},
		"one whose Member left": {
			fixtures.AdSpendLoadAdundoOrphanID, 1,
			[]string{
				"2026-02-01 /Brand 3 USD", "2026-03-01 /Brand 10 USD", "2026-03-02 /Brand 21 USD", "2026-03-02 /Brand 1 USD",
				"2026-03-02 /Brand 2 USD", "2026-03-03 /Brand 30 USD", "2026-03-04 /Brand 4 USD",
			},
			[]int64{
				fixtures.AdSpendLoadAdundoEarlierID, fixtures.AdSpendLoadAdundoLaterID, fixtures.AdSpendLoadAdundoTakenOverID,
				fixtures.AdSpendLoadAdundoDeactivatedID,
			},
			map[string]any{adspend.DiffDeleted: 1.0, adspend.DiffReplaced: 0.0},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			uma := env.SiteActor(t, fixtures.AdundoOwnerUmaEmail)
			params := adundoUndoParams(tc.load)
			form := fakeUndoAdSpendLoadForm(tc.confirmed)

			err := uma.SiteAdSpendLoadsUndo(t.Context(), form, params)

			require.NoError(t, err)
			rows := adSpendLines(adSpendOf(t, env, fixtures.AdundoID))
			assert.Equal(t, tc.rows, rows)
			loads := adSpendLoadIDs(adSpendLoadsOf(t, env, fixtures.AdundoID))
			assert.Equal(t, tc.loads, loads)
			audited := env.AuditEntries(t, fixtures.AdundoID, auditaction.AdSpendUndoImport)
			diffs, targets := auditDiffs(audited), auditTargetIDs(audited)
			assert.Equal(t, []map[string]any{tc.auditedDiff}, diffs)
			assert.Equal(t, []string{string(params.AdSpendLoadID)}, targets)
			assert.Equal(t, "ad_spend_load", audited[0].TargetType)
		})
	}
}

// The Member confirmed a number of rows that the load has no more, so what they confirmed is not what the undo would do.
func TestSiteAdSpendLoadsUndoRefusesANumberOfRowsThatNoLongerHolds(t *testing.T) {
	env := testhelper.Setup(t)
	uma := env.SiteActor(t, fixtures.AdundoOwnerUmaEmail)
	for name, tc := range map[string]struct {
		load      int64
		confirmed int32
	}{
		"a row is gone":      {fixtures.AdSpendLoadAdundoEarlierID, 2},
		"every row is gone":  {fixtures.AdSpendLoadAdundoTakenOverID, 1},
		"none was confirmed": {fixtures.AdSpendLoadAdundoTakenOverID, 0},
	} {
		t.Run(name, func(t *testing.T) {
			params := adundoUndoParams(tc.load)
			form := fakeUndoAdSpendLoadForm(tc.confirmed)

			err := uma.SiteAdSpendLoadsUndo(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			assertAdundoStays(t, env)
		})
	}
}

func TestSiteAdSpendLoadsUndoIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mira := env.SiteActor(t, fixtures.AdundoMemberMiraEmail)
	params := adundoUndoParams(fixtures.AdSpendLoadAdundoEarlierID)
	form := fakeUndoAdSpendLoadForm(1)

	err := mira.SiteAdSpendLoadsUndo(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assertAdundoStays(t, env)
}

func TestSiteAdSpendLoadsUndoFindsNoLoadOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	uma := env.SiteActor(t, fixtures.AdundoOwnerUmaEmail)
	params := adundoUndoParams(fixtures.AdSpendLoadGlobexID)
	form := fakeUndoAdSpendLoadForm(1)

	err := uma.SiteAdSpendLoadsUndo(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	row, err := env.Unscoped.AdSpend.Get(t.Context(), fixtures.AdSpendGlobexID)
	require.NoError(t, err)
	assert.Equal(t, new(int64(fixtures.AdSpendLoadGlobexID)), row.AdSpendLoadID)
}

// One statement records 1000 removals, and the file of Adwhole gave 1001 rows. A Warehouse feed takes each of them away
// (TestWarehouseFeedLoadTakesAwayAnUndoneFileOfAdSpend).
func TestSiteAdSpendLoadsUndoRecordsTheRemovalOfEveryRow(t *testing.T) {
	const first, rows = 4205000, 1001
	env := testhelper.Setup(t)
	uma := env.SiteActor(t, fixtures.AdundoOwnerUmaEmail)
	params := siteapi.SiteAdSpendLoadsUndoParams{WorkspaceID: eid(fixtures.AdwholeID), AdSpendLoadID: eid(fixtures.AdSpendLoadAdwholeID)}
	form := fakeUndoAdSpendLoadForm(rows)

	err := uma.SiteAdSpendLoadsUndo(t.Context(), form, params)

	require.NoError(t, err)
	left := adSpendIDs(adSpendOf(t, env, fixtures.AdwholeID))
	assert.Empty(t, left)
	removals, err := env.Unscoped.AnalyticsRemoval.Query().
		Where(analyticsremoval.WorkspaceID(fixtures.AdwholeID), analyticsremoval.KindEQ(analyticsremovalkind.AdSpend)).All(t.Context())
	require.NoError(t, err)
	removed := lo.Map(removals, func(r *ent.AnalyticsRemoval, _ int) int64 { return lo.FromPtr(r.SubjectID) })
	assert.ElementsMatch(t, lo.RangeFrom(int64(first), rows), removed)
}

func TestSiteAdSpendLoadsListTellsAMemberWhatIsLeftOfEach(t *testing.T) {
	env := testhelper.Setup(t)
	mira := env.SiteActor(t, fixtures.AdundoMemberMiraEmail)
	params := siteapi.SiteAdSpendLoadsListParams{WorkspaceID: eid(fixtures.AdundoID)}
	on := func(day int) siteapi.Timestamp { return siteapi.Timestamp(adDay(2026, time.March, day)) }
	uma, noah := siteapi.NewNilString(fixtures.AdundoOwnerUmaName), siteapi.NewNilString(fixtures.AdundoAdminNoahName)

	list, err := mira.SiteAdSpendLoadsList(t.Context(), params)

	require.NoError(t, err)
	for i, load := range list.Items {
		list.Items[i].CreatedAt = signinUTC(load.CreatedAt)
	}
	assert.Equal(t, []siteapi.SiteAdSpendLoadResource{
		{ID: eid(fixtures.AdSpendLoadAdundoOrphanID), CreatedAt: on(6), LoadedBy: siteapi.NilString{Null: true}, RowCount: 1, RowsLeft: 1},
		{ID: eid(fixtures.AdSpendLoadAdundoDeactivatedID), CreatedAt: on(5), LoadedBy: noah, RowCount: 1, RowsLeft: 1},
		{ID: eid(fixtures.AdSpendLoadAdundoTakenOverID), CreatedAt: on(4), LoadedBy: uma, RowCount: 1},
		{ID: eid(fixtures.AdSpendLoadAdundoLaterID), CreatedAt: on(3), LoadedBy: uma, RowCount: 2, RowsLeft: 2, ReplacedRows: 1},
		{ID: eid(fixtures.AdSpendLoadAdundoEarlierID), CreatedAt: on(2), LoadedBy: uma, RowCount: 2, RowsLeft: 1},
	}, list.Items, "the latest first")
}

// The files of Adfiles were loaded before the app kept its loads.
func TestSiteAdSpendLoadsListHasNoFileFromBeforeTheLoads(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := siteapi.SiteAdSpendLoadsListParams{WorkspaceID: eid(fixtures.AdfilesID)}

	list, err := adam.SiteAdSpendLoadsList(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, list.Items)
}

// The file has two right rows and six wrong ones.
func TestSiteAdSpendLoadFileKeepsALoadOfItsRightRows(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := adSpendLoadParams(eid(fixtures.InitechID))
	form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(adSpendMixedFile)}

	_, err := olga.SiteAdSpendLoadFile(t.Context(), form, params)

	require.NoError(t, err)
	load, err := env.Unscoped.AdSpendLoad.Query().Where(adspendload.WorkspaceID(fixtures.InitechID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new(int64(fixtures.InitechOwnerMembershipID)), load.MembershipID)
	assert.Equal(t, 2, load.RowCount)
	rows := adSpendOf(t, env, fixtures.InitechID)
	of := lo.Map(rows, func(r *ent.AdSpend, _ int) int64 { return lo.FromPtr(r.AdSpendLoadID) })
	assert.Equal(t, []int64{load.ID, load.ID}, of)
	replaced := lo.Map(rows, func(r *ent.AdSpend, _ int) bool { return r.ReplacedEarlier })
	assert.Equal(t, []bool{false, false}, replaced)
	audited := env.AuditEntries(t, fixtures.InitechID, auditaction.AdSpendImport)
	targets := auditTargetIDs(audited)
	assert.Equal(t, []string{string(eid(load.ID))}, targets, "an import and its undo name the same load")
	assert.Equal(t, "ad_spend_load", audited[0].TargetType)
}

// A row given again is of the later load, also when nothing in it changed and when only one of the two files knew the
// campaign's ID.
func TestSiteAdSpendLoadFileTakesARowGivenAgainFromTheEarlierLoad(t *testing.T) {
	for name, tc := range map[string]struct{ again, line string }{
		"with the same values": {"2026-03-01,,Brand,USD,10", "2026-03-01 /Brand 10 USD"},
		"with the campaign ID": {"2026-03-01,17,Brand,USD,10", "2026-03-01 17/Brand 10 USD"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			uma := env.SiteActor(t, fixtures.AdundoOwnerUmaEmail)
			params := adSpendLoadParams(eid(fixtures.AdundoID))
			form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(adSpendFile("day,campaign_id,campaign,currency,spend", tc.again))}

			_, err := uma.SiteAdSpendLoadFile(t.Context(), form, params)

			require.NoError(t, err)
			loads := adSpendLoadsOf(t, env, fixtures.AdundoID)
			later := loads[len(loads)-1]
			assert.NotContains(t, adundoLoads, later.ID)
			assert.Equal(t, 1, later.RowCount)
			row, err := env.Unscoped.AdSpend.Get(t.Context(), fixtures.AdSpendAdundoEarlierID)
			require.NoError(t, err)
			lines := adSpendLines([]*ent.AdSpend{row})
			assert.Equal(t, []string{tc.line}, lines)
			assert.Equal(t, &later.ID, row.AdSpendLoadID)
			assert.True(t, row.ReplacedEarlier)
		})
	}
}

// Neither of two rows of one campaign and day is right, so the file gives nothing to undo.
func TestSiteAdSpendLoadFileWithoutARightRowIsNoLoad(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := adSpendLoadParams(eid(fixtures.InitechID))
	file := adSpendFile("day,campaign,currency,spend", "2026-03-01,Brand,USD,10", "2026-03-01,Brand,USD,20")
	form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}

	_, err := olga.SiteAdSpendLoadFile(t.Context(), form, params)

	require.NoError(t, err)
	loads := adSpendLoadsOf(t, env, fixtures.InitechID)
	assert.Empty(t, loads)
}

// Noah is Deactivated, as a deletion asks.
func TestSiteMembershipsDeleteLeavesTheLoadsOfAdSpend(t *testing.T) {
	env := testhelper.Setup(t)
	uma := env.SiteActor(t, fixtures.AdundoOwnerUmaEmail)
	params := siteapi.SiteMembershipsDeleteParams{WorkspaceID: eid(fixtures.AdundoID), MembershipID: eid(fixtures.AdundoDeactivatedMembershipID)}

	err := uma.SiteMembershipsDelete(t.Context(), params)

	require.NoError(t, err)
	assertAdundoStays(t, env)
	load, err := env.Unscoped.AdSpendLoad.Get(t.Context(), fixtures.AdSpendLoadAdundoDeactivatedID)
	require.NoError(t, err)
	assert.Empty(t, load.MembershipID)
}
