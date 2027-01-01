package site_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// loadSpendRows loads a file of the plain formats, its rows as "2026-03-01,17,Brand,10.5".
func loadSpendRows(t *testing.T, c *siteapi.Client, rows ...string) {
	t.Helper()
	// test writes: the callers check the load and its rows
	loadSpend(t, c, "Day,Campaign ID,Campaign,Spend,Currency\n"+strings.Join(rows, ",USD\n")+",USD\n",
		siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, siteapi.ContactImportDecimalSeparatorPoint)
}

func spendLoads(t *testing.T, c *siteapi.Client, workspaceID int64) []siteapi.SiteAdSpendLoadResource {
	t.Helper()
	list, err := c.SiteAdSpendLoadsList(t.Context(), siteapi.SiteAdSpendLoadsListParams{WorkspaceID: idStr(workspaceID)})
	require.NoError(t, err)
	return list.Items
}

// loadLines are the loads as "who: given, left, replaced", the latest first.
func loadLines(loads []siteapi.SiteAdSpendLoadResource) []string {
	return lo.Map(loads, func(l siteapi.SiteAdSpendLoadResource, _ int) string {
		return fmt.Sprintf("%s: %d given, %d left, %d replaced", l.LoadedBy.Or("-"), l.RowCount, l.RowsLeft, l.ReplacedRows)
	})
}

func undoSpendLoad(t *testing.T, c *siteapi.Client, workspaceID int64, id siteapi.EntityID, rows int32) error {
	t.Helper()
	// test writes: the callers check the undo or its refusal
	return c.SiteAdSpendLoadsUndo(t.Context(), &siteapi.SiteUndoAdSpendLoadInput{ConfirmedRows: rows},
		siteapi.SiteAdSpendLoadsUndoParams{WorkspaceID: idStr(workspaceID), AdSpendLoadID: id})
}

func TestALoadOfAdSpendIsUndoneAndLeavesTheOthers(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	_, err := enterSpend(t, owner, spendEntry(t, "Brand", "2026-03-02", "2026-03-02", "1"))
	require.NoError(t, err)
	// test writes: the row of the API is one that the undo has to leave
	_, err = env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeAdSpendRead, apitokens.ScopeAdSpendWrite)).AdSpendBatchUpsert(t.Context(), &externalapi.UpsertAdSpendInput{Rows: []externalapi.AdSpendInput{{
		CampaignName: externalapi.NewOptNilAdCampaignName("Brand"), Day: spendDay(t, "2026-03-02"), Currency: "USD", Spend: "2",
	}}}, externalapi.AdSpendBatchUpsertParams{})
	require.NoError(t, err)
	loadSpendRows(t, owner, "2026-03-01,,Brand,10", "2026-03-02,,Brand,20")
	loadSpendRows(t, owner, "2026-03-02,,Brand,21", "2026-03-03,,Brand,30")

	loads := spendLoads(t, owner, fixtures.InitechID)
	lines := loadLines(loads)
	assert.Equal(t, []string{
		fixtures.InitechOwnerOlgaName + ": 2 given, 2 left, 1 replaced",
		fixtures.InitechOwnerOlgaName + ": 2 given, 1 left, 0 replaced",
	}, lines, "the row that both gave is of the later")
	later, earlier := loads[0].ID, loads[1].ID

	err = undoSpendLoad(t, owner, fixtures.InitechID, earlier, 1)
	require.NoError(t, err)
	kept := spendLines(initechSpend(t, owner))
	assert.ElementsMatch(t, []string{"2026-03-03 Brand 30.00 USD", "2026-03-02 Brand 21.00 USD", "2026-03-02 Brand 2.00 USD", "2026-03-02 Brand 1.00 USD"}, kept)

	err = undoSpendLoad(t, owner, fixtures.InitechID, later, 2)
	require.NoError(t, err)
	left := spendLines(initechSpend(t, owner))
	assert.ElementsMatch(t, []string{"2026-03-02 Brand 2.00 USD", "2026-03-02 Brand 1.00 USD"}, left, "the value that was replaced does not come back")
	none := spendLoads(t, owner, fixtures.InitechID)
	assert.Empty(t, none)
	err = undoSpendLoad(t, owner, fixtures.InitechID, later, 2)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	undone := env.AuditEntries(t, fixtures.InitechID, auditaction.AdSpendUndoImport)
	diffs, targets := auditDiffs(t, undone), auditTargetIDs(undone)
	assert.Equal(t, []string{`{"deleted":1,"replaced":0}`, `{"deleted":2,"replaced":1}`}, diffs)
	assert.Equal(t, []string{string(earlier), string(later)}, targets)
	imported := auditTargetIDs(env.AuditEntries(t, fixtures.InitechID, auditaction.AdSpendImport))
	assert.Subset(t, imported, []string{string(earlier), string(later)}, "an import and its undo name the same load")
}

// A row given again is of the later load, also when nothing in it changed and when only one of the two files knew the
// campaign's ID.
func TestARowOfAdSpendGivenAgainIsOfTheLaterLoad(t *testing.T) {
	for name, again := range map[string]string{
		"with the same values": "2026-03-01,,Brand,10",
		"with the campaign ID": "2026-03-01,17,Brand,10",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
			loadSpendRows(t, owner, "2026-03-01,,Brand,10")
			loadSpendRows(t, owner, again)

			loads := spendLoads(t, owner, fixtures.InitechID)
			lines := loadLines(loads)
			assert.Equal(t, []string{
				fixtures.InitechOwnerOlgaName + ": 1 given, 1 left, 1 replaced",
				fixtures.InitechOwnerOlgaName + ": 1 given, 0 left, 0 replaced",
			}, lines)
			err := undoSpendLoad(t, owner, fixtures.InitechID, loads[1].ID, 1)
			testhelper.SiteRefusal(t, err, http.StatusConflict)
			kept := spendLines(initechSpend(t, owner))
			assert.Equal(t, []string{"2026-03-01 Brand 10.00 USD"}, kept)
		})
	}
}

// The Member confirmed a number of rows. One of them was deleted meanwhile, so what they confirmed is not what the undo
// would do.
func TestTheUndoOfALoadThatChangedIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	loadSpendRows(t, owner, "2026-03-01,,Brand,10", "2026-03-02,,Brand,20")
	id := spendLoads(t, owner, fixtures.InitechID)[0].ID
	first := spendIDsByDay(initechSpend(t, owner))["2026-03-01"]
	require.NoError(t, owner.SiteAdSpendDeleteMany(t.Context(), &siteapi.SiteDeleteAdSpendInput{Ids: []siteapi.EntityID{first}},
		siteapi.SiteAdSpendDeleteManyParams{WorkspaceID: idStr(fixtures.InitechID)}))

	err := undoSpendLoad(t, owner, fixtures.InitechID, id, 2)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	kept := spendLines(initechSpend(t, owner))
	assert.Equal(t, []string{"2026-03-02 Brand 20.00 USD"}, kept, "a refused undo deletes nothing")
	err = undoSpendLoad(t, owner, fixtures.InitechID, id, 1)
	require.NoError(t, err)
	left := initechSpend(t, owner)
	assert.Empty(t, left)
}

// A file without a right row gives nothing to undo.
func TestAFileWithoutARightRowIsNoLoad(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	loadSpendRows(t, owner, "2026-03-01,,Brand,10", "2026-03-01,,Brand,20")

	loads := spendLoads(t, owner, fixtures.InitechID)

	assert.Empty(t, loads)
}

// The files of Adstock were loaded before the app kept its loads.
func TestAFileOfAdSpendFromBeforeTheLoadsIsNotAmongThem(t *testing.T) {
	env := testhelper.Setup(t)

	loads := spendLoads(t, env.SiteActor(t, fixtures.AdstockOwnerEmail), fixtures.AdstockID)

	assert.Empty(t, loads)
}

func TestALoadOfAdSpendOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := undoSpendLoad(t, owner, fixtures.AcmeID, idStr(fixtures.AdSpendLoadGlobexID), 1)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendGlobexID)
	loads := spendLoads(t, owner, fixtures.AcmeID)
	ids := lo.Map(loads, func(l siteapi.SiteAdSpendLoadResource, _ int) siteapi.EntityID { return l.ID })
	assert.Equal(t, []siteapi.EntityID{idStr(fixtures.AdSpendLoadAcmeID)}, ids)
}

func TestAMemberSeesTheLoadsOfAdSpendAndCannotUndoOne(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	lines := loadLines(spendLoads(t, member, fixtures.AcmeID))
	assert.Equal(t, []string{fixtures.AdminAliceName + ": 2 given, 1 left, 1 replaced"}, lines)

	err := undoSpendLoad(t, member, fixtures.AcmeID, idStr(fixtures.AdSpendLoadAcmeID), 1)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendOfAFileID)
}

func TestALoadOfAdSpendOutlivesTheMemberWhoMadeIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	deactivateReactivateAndDeleteAcmeAdmin(t, owner)

	lines := loadLines(spendLoads(t, owner, fixtures.AcmeID))

	assert.Equal(t, []string{"-: 2 given, 1 left, 1 replaced"}, lines)
	err := undoSpendLoad(t, owner, fixtures.AcmeID, idStr(fixtures.AdSpendLoadAcmeID), 1)
	require.NoError(t, err)
}
