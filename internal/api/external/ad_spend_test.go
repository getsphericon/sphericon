package external_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adspend"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// noAdSpendClient writes ad spend in Initech, whose fixtures hold none, for a test that reads the
// whole of what is kept.
func noAdSpendClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeAdSpendRead, apitokens.ScopeAdSpendWrite))
}

// spendlabClient is the script of Spendlab, which keeps the spend of its fixtures.
func spendlabClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SpendlabID, apitokens.ScopeAdSpendRead, apitokens.ScopeAdSpendWrite))
}

func spendDay(t *testing.T, day string) time.Time {
	t.Helper()
	at, err := time.Parse(time.DateOnly, day)
	require.NoError(t, err)
	return at
}

// spendRow is a row in US dollars of the campaign with the id.
func spendRow(t *testing.T, campaignID, day, spend string) externalapi.AdSpendInput {
	t.Helper()
	return externalapi.AdSpendInput{
		AccountID: externalapi.NewOptNilAdPlatformID("123-456-7890"), CampaignID: externalapi.NewOptNilAdPlatformID(externalapi.AdPlatformID(campaignID)),
		CampaignName: externalapi.NewOptNilAdCampaignName("Brand"), Day: spendDay(t, day), Currency: "USD", Spend: externalapi.MoneyAmount(spend),
		Impressions: externalapi.NewOptNilAdSpendCount(100), Clicks: externalapi.NewOptNilAdSpendCount(5),
	}
}

// spendForm is a batch of the rows.
func spendForm(rows ...externalapi.AdSpendInput) *externalapi.UpsertAdSpendInput {
	return &externalapi.UpsertAdSpendInput{Rows: rows}
}

func spendStatuses(results []externalapi.AdSpendBatchItemResult) []externalapi.AdSpendBatchStatus {
	return lo.Map(results, func(r externalapi.AdSpendBatchItemResult, _ int) externalapi.AdSpendBatchStatus { return r.Status })
}

// keptSpend is the spend stored of the Workspace, as "account campaign name day spend currency".
func keptSpend(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	rows, err := env.Unscoped.AdSpend.Query().Where(adspend.WorkspaceID(workspaceID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.AdSpend, _ int) string {
		return fmt.Sprintf("%s %s %s %s %s %s", r.AccountID, r.CampaignID, r.CampaignName, r.Day.UTC().Format(time.DateOnly), r.Spend.StringFixed(2), r.Currency)
	})
}

// spendlabSpend is what Spendlab's fixtures keep, as keptSpend writes it.
func spendlabSpend() []string {
	return []string{
		"123-456-7890 17 Brand 2026-03-01 1.00 USD", "123-456-7890 17 Brand 2026-03-02 11.00 USD",
		"123-456-7890 21 Twin 2026-03-01 1.00 USD", "123-456-7890 22 Twin 2026-03-01 2.00 USD",
		"123-456-7890  Search 2026-03-01 4.00 USD",
	}
}

// A row is named by its account, campaign and day: sent again, it replaces the one before in place.
func TestExternalAdSpendSentAgainReplacesTheRow(t *testing.T) {
	env := testhelper.Setup(t)
	c := spendlabClient(t, env)
	before := env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendSpendlabBrandSecondDayID)
	again := spendRow(t, "17", "2026-03-02", "1200")
	again.CampaignName, again.Currency = externalapi.NewOptNilAdCampaignName("Brand renamed"), "JPY"
	again.Clicks = externalapi.OptNilAdSpendCount{}
	form := spendForm(again)

	sent, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	statuses := spendStatuses(sent.Results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{externalapi.AdSpendBatchStatusSaved}, statuses)
	row := env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendSpendlabBrandSecondDayID)
	assert.Equal(t, "Brand renamed", row.CampaignName)
	assert.Equal(t, "JPY", row.Currency)
	assert.Equal(t, "1200", row.Spend.String())
	assert.Equal(t, new(int64(100)), row.Impressions)
	assert.Nil(t, row.Clicks)
	assert.Equal(t, before.CreatedAt, row.CreatedAt)
	kept := keptSpend(t, env, fixtures.SpendlabID)
	want := spendlabSpend()
	want[1] = "123-456-7890 17 Brand renamed 2026-03-02 1200.00 JPY"
	assert.ElementsMatch(t, want, kept)
}

// A row sent again moves the two marks a reader finds a corrected figure by: when it changed, and the
// transaction that wrote it, which a Warehouse feed reads by (ADR 0417).
func TestExternalAdSpendSentAgainIsStampedAnew(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendOfTheAPIID)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendWrite)

	form := spendForm(externalapi.AdSpendInput{
		AccountID: externalapi.NewOptNilAdPlatformID("act_1001"), CampaignID: externalapi.NewOptNilAdPlatformID("23850000000000001"),
		Day: spendDay(t, "2026-03-02"), Currency: "JPY", Spend: "1801",
	})

	_, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	after := env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendOfTheAPIID)
	assert.Equal(t, "1801", after.Spend.String())
	assert.Greater(t, after.WrittenXid, before.WrittenXid)
	assert.Greater(t, after.UpdatedAt, before.UpdatedAt)
}

// A row sent again by its ID alone keeps the name.
func TestExternalAdSpendSentWithoutItsNameKeepsIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := spendlabClient(t, env)
	byID := spendRow(t, "17", "2026-03-01", "2")
	byID.CampaignName = externalapi.OptNilAdCampaignName{}
	form := spendForm(byID)

	_, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	kept := keptSpend(t, env, fixtures.SpendlabID)
	want := spendlabSpend()
	want[0] = "123-456-7890 17 Brand 2026-03-01 2.00 USD"
	assert.ElementsMatch(t, want, kept)
}

// A row by the name alone is a row of the campaign held under that name.
func TestExternalAdSpendByNameIsARowOfTheCampaignOfThatName(t *testing.T) {
	env := testhelper.Setup(t)
	c := spendlabClient(t, env)
	form := spendForm(spendRow(t, "", "2026-03-01", "3"))

	_, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	kept := keptSpend(t, env, fixtures.SpendlabID)
	want := spendlabSpend()
	want[0] = "123-456-7890 17 Brand 2026-03-01 3.00 USD"
	assert.ElementsMatch(t, want, kept)
}

// A name that several campaigns with an ID have says neither, so its row is refused with the reason.
func TestExternalAdSpendByANameOfSeveralCampaignsIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := spendlabClient(t, env)
	row := spendRow(t, "", "2026-03-01", "4")
	row.CampaignName = externalapi.NewOptNilAdCampaignName("Twin")
	form := spendForm(row)

	sent, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	statuses := spendStatuses(sent.Results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{externalapi.AdSpendBatchStatusFailed}, statuses)
	fields := testhelper.FieldDetails(sent.Results[0].Error.Value.Errors)
	assert.Contains(t, fields, "/rows/0/campaignId")
	kept := keptSpend(t, env, fixtures.SpendlabID)
	assert.ElementsMatch(t, spendlabSpend(), kept)
}

// An amount of more characters than any amount has is refused at its field before it is read.
func TestExternalAnEndlessAmountOfAdSpendIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := spendlabClient(t, env)
	form := spendForm(spendRow(t, "17", "2026-03-01", "1."+strings.Repeat("0", 64)))

	sent, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	fields := testhelper.FieldDetails(sent.Results[0].Error.Value.Errors)
	assert.Contains(t, fields, "/rows/0/spend")
	kept := keptSpend(t, env, fixtures.SpendlabID)
	assert.ElementsMatch(t, spendlabSpend(), kept)
}

// Another account, another campaign and another day is another row, and so is another name with no ID.
func TestExternalAdSpendKeepsARowForEachName(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	otherAccount, byName := spendRow(t, "17", "2026-03-01", "2"), spendRow(t, "", "2026-03-01", "4")
	otherAccount.AccountID = externalapi.NewOptNilAdPlatformID("act_1")
	byName.CampaignName = externalapi.NewOptNilAdCampaignName("Search")
	form := spendForm(spendRow(t, "17", "2026-03-01", "1"), otherAccount, spendRow(t, "18", "2026-03-01", "3"), byName, spendRow(t, "17", "2026-03-02", "5"))

	_, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	kept := keptSpend(t, env, fixtures.InitechID)
	assert.ElementsMatch(t, []string{
		"123-456-7890 17 Brand 2026-03-01 1.00 USD", "act_1 17 Brand 2026-03-01 2.00 USD",
		"123-456-7890 18 Brand 2026-03-01 3.00 USD", "123-456-7890  Search 2026-03-01 4.00 USD",
		"123-456-7890 17 Brand 2026-03-02 5.00 USD",
	}, kept)
}

// A row by a name with no ID, sent again, replaces the one before.
func TestExternalAdSpendByNameSentAgainReplacesTheRow(t *testing.T) {
	env := testhelper.Setup(t)
	c := spendlabClient(t, env)
	row := spendRow(t, "", "2026-03-01", "40")
	row.CampaignName = externalapi.NewOptNilAdCampaignName("Search")
	form := spendForm(row)

	_, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	stored := env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendSpendlabByNameID)
	assert.Equal(t, "40", stored.Spend.String())
	kept := keptSpend(t, env, fixtures.SpendlabID)
	want := spendlabSpend()
	want[4] = "123-456-7890  Search 2026-03-01 40.00 USD"
	assert.ElementsMatch(t, want, kept)
}

// A wrong row says why and stops no other. Of two rows with one name neither is kept.
func TestExternalAWrongRowOfAdSpendStopsNoOther(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	unnamed, tooExact := spendRow(t, "", "2026-03-01", "1"), spendRow(t, "19", "2026-03-01", "1.005")
	unnamed.CampaignName = externalapi.OptNilAdCampaignName{}
	form := spendForm(spendRow(t, "17", "2026-03-01", "10"), unnamed, tooExact, spendRow(t, "18", "2026-03-01", "1"), spendRow(t, "18", "2026-03-01", "2"))

	sent, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	failed, saved := externalapi.AdSpendBatchStatusFailed, externalapi.AdSpendBatchStatusSaved
	statuses := spendStatuses(sent.Results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{saved, failed, failed, failed, failed}, statuses)
	unnamedFields := testhelper.FieldDetails(sent.Results[1].Error.Value.Errors)
	assert.Contains(t, unnamedFields, "/rows/1/campaignName")
	tooExactFields := testhelper.FieldDetails(sent.Results[2].Error.Value.Errors)
	assert.Contains(t, tooExactFields, "/rows/2/spend")
	assert.NotEmpty(t, sent.Results[3].Error.Value.Detail)
	kept := keptSpend(t, env, fixtures.InitechID)
	assert.Equal(t, []string{"123-456-7890 17 Brand 2026-03-01 10.00 USD"}, kept)
}

// A row by the name alone that is wrong elsewhere is still a row of the campaign held under that name.
func TestExternalAWrongRowOfAdSpendByNameRefusesTheRowOfItsCampaign(t *testing.T) {
	env := testhelper.Setup(t)
	c := spendlabClient(t, env)
	renamed := spendRow(t, "17", "2026-03-01", "10")
	renamed.CampaignName = externalapi.NewOptNilAdCampaignName("Renamed")
	form := spendForm(renamed, spendRow(t, "", "2026-03-01", "1.005"))

	sent, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	failed := externalapi.AdSpendBatchStatusFailed
	statuses := spendStatuses(sent.Results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{failed, failed}, statuses)
	ownFields := testhelper.FieldDetails(sent.Results[1].Error.Value.Errors)
	assert.Contains(t, ownFields, "/rows/1/spend")
	kept := keptSpend(t, env, fixtures.SpendlabID)
	assert.ElementsMatch(t, spendlabSpend(), kept)
}

// 1 January of the year 1 is no day of spend: its row is refused at its field.
func TestExternalAdSpendOfTheZeroDayIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	form := spendForm(spendRow(t, "17", "0001-01-01", "1"), spendRow(t, "", "0001-01-01", "2"))

	sent, err := c.AdSpendBatchUpsert(t.Context(), form, externalapi.AdSpendBatchUpsertParams{})

	require.NoError(t, err)
	failed := externalapi.AdSpendBatchStatusFailed
	statuses := spendStatuses(sent.Results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{failed, failed}, statuses)
	fields := testhelper.FieldDetails(sent.Results[0].Error.Value.Errors)
	assert.Contains(t, fields, "/rows/0/day")
	kept := keptSpend(t, env, fixtures.InitechID)
	assert.Empty(t, kept)
}

func TestExternalTheAdSpendListIsNarrowedToAPeriod(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendRead)
	params := externalapi.AdSpendListParams{
		From: externalapi.NewOptDate(spendDay(t, "2026-03-02")), To: externalapi.NewOptDate(spendDay(t, "2026-03-02")),
	}

	page, err := c.AdSpendList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(r externalapi.AdSpendResource, _ int) externalapi.EntityID { return r.ID })
	assert.ElementsMatch(t, []externalapi.EntityID{
		entityIDString(fixtures.AdSpendLaunchSecondDayID), entityIDString(fixtures.AdSpendOfAFileID), entityIDString(fixtures.AdSpendOfTheAPIID),
	}, ids)
}

func TestExternalARowOfAdSpendIsDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendWrite)
	params := externalapi.AdSpendDeleteParams{AdSpendID: entityIDString(fixtures.AdSpendOfTheAPIID)}

	err := c.AdSpendDelete(t.Context(), params)

	require.NoError(t, err)
	_, err = env.Unscoped.AdSpend.Get(t.Context(), fixtures.AdSpendOfTheAPIID)
	assert.True(t, ent.IsNotFound(err), "the row is gone: %v", err)
}

func TestExternalARowOfAdSpendOfAnotherWorkspaceIsNotDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendWrite)
	params := externalapi.AdSpendDeleteParams{AdSpendID: entityIDString(fixtures.AdSpendGlobexID)}

	err := c.AdSpendDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	kept, err := env.Unscoped.AdSpend.Query().Where(adspend.ID(fixtures.AdSpendGlobexID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, kept)
}

func TestExternalARowOfAdSpendEnteredByHandIsNotDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendWrite)
	params := externalapi.AdSpendDeleteParams{AdSpendID: entityIDString(fixtures.AdSpendLaunchFirstDayID)}

	err := c.AdSpendDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	kept, err := env.Unscoped.AdSpend.Query().Where(adspend.ID(fixtures.AdSpendLaunchFirstDayID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, kept)
}

// A load of a file is made in the app, and read through the API too.
func TestExternalTheLoadsOfAdSpendSayWhatIsLeft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendRead)

	loads, err := c.AdSpendLoadsList(t.Context(), externalapi.AdSpendLoadsListParams{})

	require.NoError(t, err)
	lines := lo.Map(loads.Items, func(l externalapi.AdSpendLoadResource, _ int) string {
		return fmt.Sprintf("%s by %s: %d given, %d left, %d replaced", l.ID, l.LoadedBy.Or("-"), l.RowCount, l.RowsLeft, l.ReplacedRows)
	})
	assert.Equal(t, []string{"1 by Alice: 2 given, 1 left, 1 replaced"}, lines)
}

func TestExternalALoadOfAdSpendIsUndone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendWrite)
	form := &externalapi.UndoAdSpendLoadInput{ConfirmedRows: 1}
	params := externalapi.AdSpendLoadsUndoParams{AdSpendLoadID: entityIDString(fixtures.AdSpendLoadAcmeID)}

	err := c.AdSpendLoadsUndo(t.Context(), form, params)

	require.NoError(t, err)
	rows, err := env.Unscoped.AdSpend.Query().Where(adspend.IDIn(fixtures.AdSpendOfAFileID, fixtures.AdSpendOfTheAPIID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.AdSpendOfTheAPIID}, rows, "the file's row is gone and no other")
	_, err = env.Unscoped.AdSpendLoad.Get(t.Context(), fixtures.AdSpendLoadAcmeID)
	assert.True(t, ent.IsNotFound(err), "the load is gone: %v", err)
}

func TestExternalALoadOfAdSpendIsNotUndone(t *testing.T) {
	for name, tc := range map[string]struct {
		load, row int64
		confirmed int32
		status    int
	}{
		"when other rows than confirmed are left": {fixtures.AdSpendLoadAcmeID, fixtures.AdSpendOfAFileID, 2, http.StatusConflict},
		"when it is another Workspace's":          {fixtures.AdSpendLoadGlobexID, fixtures.AdSpendGlobexID, 1, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeAdSpendWrite)
			form := &externalapi.UndoAdSpendLoadInput{ConfirmedRows: tc.confirmed}
			params := externalapi.AdSpendLoadsUndoParams{AdSpendLoadID: entityIDString(tc.load)}

			err := c.AdSpendLoadsUndo(t.Context(), form, params)

			testhelper.ExternalRefusal(t, err, tc.status)
			rows, err := env.Unscoped.AdSpend.Query().Where(adspend.AdSpendLoadID(tc.load)).IDs(t.Context())
			require.NoError(t, err)
			assert.Equal(t, []int64{tc.row}, rows)
			kept, err := env.Unscoped.AdSpendLoad.Get(t.Context(), tc.load)
			require.NoError(t, err)
			assert.Equal(t, tc.load, kept.ID)
		})
	}
}

// The list is newest day first, a day's rows newest first, and each row is shown whole.
func TestExternalAdSpendIsListedNewestDayFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := spendlabClient(t, env)
	day := spendDay(t, "2026-03-02")

	page, err := c.AdSpendList(t.Context(), externalapi.AdSpendListParams{})

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(r externalapi.AdSpendResource, _ int) externalapi.EntityID { return r.ID })
	require.Equal(t, []externalapi.EntityID{
		entityIDString(fixtures.AdSpendSpendlabBrandSecondDayID), entityIDString(fixtures.AdSpendSpendlabByNameID),
		entityIDString(fixtures.AdSpendSpendlabTwinTwoID), entityIDString(fixtures.AdSpendSpendlabTwinOneID),
		entityIDString(fixtures.AdSpendSpendlabBrandFirstDayID),
	}, ids)
	// The decoded times carry the machine's zone: both sides are compared in UTC.
	first := page.Items[0]
	first.CreatedAt = externalapi.Timestamp(time.Time(first.CreatedAt).UTC())
	first.UpdatedAt = externalapi.Timestamp(time.Time(first.UpdatedAt).UTC())
	stamped := externalapi.Timestamp(time.Date(2026, time.March, 4, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, externalapi.AdSpendResource{
		ID: entityIDString(fixtures.AdSpendSpendlabBrandSecondDayID), Origin: externalapi.AdSpendOriginAPI,
		AccountID: externalapi.NewNilString("123-456-7890"), CampaignID: externalapi.NewNilString("17"),
		CampaignName: externalapi.NewNilString("Brand"), Day: day, Currency: "USD", Spend: "11.00",
		Impressions: externalapi.NewNilInt64(100), Clicks: externalapi.NewNilInt64(5),
		CreatedAt: stamped, UpdatedAt: stamped,
	}, first)
}
