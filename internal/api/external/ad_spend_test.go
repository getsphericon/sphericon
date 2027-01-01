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

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// noAdSpendClient writes ad spend in Initech, whose fixtures hold none, for a test that reads the
// whole list.
func noAdSpendClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeAdSpendRead, apitokens.ScopeAdSpendWrite))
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

func sendSpend(t *testing.T, c *externalapi.Client, rows ...externalapi.AdSpendInput) []externalapi.AdSpendBatchItemResult {
	t.Helper()
	// test writes: the callers check the rows this keeps and the ones it refuses
	sent, err := c.AdSpendBatchUpsert(t.Context(), &externalapi.UpsertAdSpendInput{Rows: rows}, externalapi.AdSpendBatchUpsertParams{})
	require.NoError(t, err)
	return sent.Results
}

func listedSpend(t *testing.T, c *externalapi.Client, params externalapi.AdSpendListParams) []externalapi.AdSpendResource {
	t.Helper()
	page, err := c.AdSpendList(t.Context(), params)
	require.NoError(t, err)
	return page.Items
}

func spendStatuses(results []externalapi.AdSpendBatchItemResult) []externalapi.AdSpendBatchStatus {
	return lo.Map(results, func(r externalapi.AdSpendBatchItemResult, _ int) externalapi.AdSpendBatchStatus { return r.Status })
}

// A row is named by its account, campaign and day: sent again, it replaces the one before in place.
func TestExternalAdSpendSentAgainReplacesTheRow(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	sent := spendStatuses(sendSpend(t, c, spendRow(t, "17", "2026-03-01", "10.50"), spendRow(t, "17", "2026-03-02", "11")))
	assert.Equal(t, []externalapi.AdSpendBatchStatus{externalapi.AdSpendBatchStatusSaved, externalapi.AdSpendBatchStatusSaved}, sent)
	before := listedSpend(t, c, externalapi.AdSpendListParams{})

	again := spendRow(t, "17", "2026-03-02", "1200")
	again.CampaignName, again.Currency = externalapi.NewOptNilAdCampaignName("Brand renamed"), "JPY"
	again.Clicks = externalapi.OptNilAdSpendCount{}
	sendSpend(t, c, again)

	after := listedSpend(t, c, externalapi.AdSpendListParams{})
	want := []externalapi.AdSpendResource{
		{
			ID: before[0].ID, Origin: externalapi.AdSpendOriginAPI, AccountID: externalapi.NewNilString("123-456-7890"),
			CampaignID: externalapi.NewNilString("17"), CampaignName: externalapi.NewNilString("Brand renamed"), Day: spendDay(t, "2026-03-02"),
			Currency: "JPY", Spend: "1200", Impressions: externalapi.NewNilInt64(100), Clicks: externalapi.NilInt64{Null: true},
			CreatedAt: before[0].CreatedAt, UpdatedAt: after[0].UpdatedAt,
		},
		before[1],
	}
	assert.Equal(t, want, after)
}

// A row sent again moves the two marks a reader finds a corrected figure by: when it changed, and the
// transaction that wrote it, which a Warehouse feed reads by (ADR 0417).
func TestExternalAdSpendSentAgainIsStampedAnew(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendOfTheAPIID)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendWrite)

	sendSpend(t, c, externalapi.AdSpendInput{
		AccountID: externalapi.NewOptNilAdPlatformID("act_1001"), CampaignID: externalapi.NewOptNilAdPlatformID("23850000000000001"),
		Day: spendDay(t, "2026-03-02"), Currency: "JPY", Spend: "1801",
	})

	after := env.Unscoped.AdSpend.GetX(t.Context(), fixtures.AdSpendOfTheAPIID)
	assert.Equal(t, "1801", after.Spend.String())
	assert.Greater(t, after.WrittenXid, before.WrittenXid)
	assert.Greater(t, after.UpdatedAt, before.UpdatedAt)
}

// A row sent again by its ID alone keeps the name, so a later one by that name is still the same campaign.
func TestExternalAdSpendSentWithoutItsNameKeepsIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	sendSpend(t, c, spendRow(t, "17", "2026-03-01", "1"))
	byID := spendRow(t, "17", "2026-03-01", "2")
	byID.CampaignName = externalapi.OptNilAdCampaignName{}

	sendSpend(t, c, byID)
	named := lo.Map(listedSpend(t, c, externalapi.AdSpendListParams{}), func(r externalapi.AdSpendResource, _ int) string {
		return r.CampaignName.Value + " " + string(r.Spend)
	})
	sendSpend(t, c, spendRow(t, "", "2026-03-01", "3"))

	assert.Equal(t, []string{"Brand 2.00"}, named)
	kept := lo.Map(listedSpend(t, c, externalapi.AdSpendListParams{}), func(r externalapi.AdSpendResource, _ int) externalapi.MoneyAmount { return r.Spend })
	assert.Equal(t, []externalapi.MoneyAmount{"3.00"}, kept)
}

// A name that several campaigns with an ID have says neither, so its row is refused with the reason.
func TestExternalAdSpendByANameOfSeveralCampaignsIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	sendSpend(t, c, spendRow(t, "17", "2026-03-01", "1"), spendRow(t, "18", "2026-03-01", "2"))

	results := sendSpend(t, c, spendRow(t, "", "2026-03-01", "4"))

	statuses := spendStatuses(results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{externalapi.AdSpendBatchStatusFailed}, statuses)
	fields := testhelper.FieldDetails(results[0].Error.Value.Errors)
	assert.Contains(t, fields, "/rows/0/campaignId")
	kept := lo.Map(listedSpend(t, c, externalapi.AdSpendListParams{}), func(r externalapi.AdSpendResource, _ int) externalapi.MoneyAmount { return r.Spend })
	assert.ElementsMatch(t, []externalapi.MoneyAmount{"1.00", "2.00"}, kept)
}

// An amount of more characters than any amount has is refused at its field before it is read.
func TestExternalAnEndlessAmountOfAdSpendIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)

	results := sendSpend(t, c, spendRow(t, "17", "2026-03-01", "1."+strings.Repeat("0", 64)))

	fields := testhelper.FieldDetails(results[0].Error.Value.Errors)
	assert.Contains(t, fields, "/rows/0/spend")
}

// Another account, another campaign and another day is another row, and so is another name with no ID.
func TestExternalAdSpendKeepsARowForEachName(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	otherAccount, byName := spendRow(t, "17", "2026-03-01", "2"), spendRow(t, "", "2026-03-01", "4")
	otherAccount.AccountID = externalapi.NewOptNilAdPlatformID("act_1")
	byName.CampaignName = externalapi.NewOptNilAdCampaignName("Search")

	sendSpend(t, c, spendRow(t, "17", "2026-03-01", "1"), otherAccount, spendRow(t, "18", "2026-03-01", "3"), byName, spendRow(t, "17", "2026-03-02", "5"))
	byName.Spend = "40"
	sendSpend(t, c, byName)

	kept := lo.Map(listedSpend(t, c, externalapi.AdSpendListParams{}), func(r externalapi.AdSpendResource, _ int) externalapi.MoneyAmount { return r.Spend })
	assert.ElementsMatch(t, []externalapi.MoneyAmount{"1.00", "2.00", "3.00", "40.00", "5.00"}, kept)
}

// A wrong row says why and stops no other. Of two rows with one name neither is kept.
func TestExternalAWrongRowOfAdSpendStopsNoOther(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	unnamed, tooExact := spendRow(t, "", "2026-03-01", "1"), spendRow(t, "19", "2026-03-01", "1.005")
	unnamed.CampaignName = externalapi.OptNilAdCampaignName{}

	results := sendSpend(t, c, spendRow(t, "17", "2026-03-01", "10"), unnamed, tooExact, spendRow(t, "18", "2026-03-01", "1"), spendRow(t, "18", "2026-03-01", "2"))

	failed, saved := externalapi.AdSpendBatchStatusFailed, externalapi.AdSpendBatchStatusSaved
	statuses := spendStatuses(results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{saved, failed, failed, failed, failed}, statuses)
	unnamedFields := testhelper.FieldDetails(results[1].Error.Value.Errors)
	assert.Contains(t, unnamedFields, "/rows/1/campaignName")
	tooExactFields := testhelper.FieldDetails(results[2].Error.Value.Errors)
	assert.Contains(t, tooExactFields, "/rows/2/spend")
	assert.NotEmpty(t, results[3].Error.Value.Detail)
	kept := lo.Map(listedSpend(t, c, externalapi.AdSpendListParams{}), func(r externalapi.AdSpendResource, _ int) externalapi.MoneyAmount { return r.Spend })
	assert.Equal(t, []externalapi.MoneyAmount{"10.00"}, kept)
}

// A row by the name alone that is wrong elsewhere is still a row of the campaign held under that name.
func TestExternalAWrongRowOfAdSpendByNameRefusesTheRowOfItsCampaign(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)
	sendSpend(t, c, spendRow(t, "17", "2026-03-01", "1"))
	before := listedSpend(t, c, externalapi.AdSpendListParams{})
	renamed := spendRow(t, "17", "2026-03-01", "10")
	renamed.CampaignName = externalapi.NewOptNilAdCampaignName("Renamed")

	results := sendSpend(t, c, renamed, spendRow(t, "", "2026-03-01", "1.005"))

	failed := externalapi.AdSpendBatchStatusFailed
	statuses := spendStatuses(results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{failed, failed}, statuses)
	ownFields := testhelper.FieldDetails(results[1].Error.Value.Errors)
	assert.Contains(t, ownFields, "/rows/1/spend")
	after := listedSpend(t, c, externalapi.AdSpendListParams{})
	assert.Equal(t, before, after)
}

// 1 January of the year 1 is no day of spend: its row is refused at its field.
func TestExternalAdSpendOfTheZeroDayIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := noAdSpendClient(t, env)

	results := sendSpend(t, c, spendRow(t, "17", "0001-01-01", "1"), spendRow(t, "", "0001-01-01", "2"))

	failed := externalapi.AdSpendBatchStatusFailed
	statuses := spendStatuses(results)
	assert.Equal(t, []externalapi.AdSpendBatchStatus{failed, failed}, statuses)
	fields := testhelper.FieldDetails(results[0].Error.Value.Errors)
	assert.Contains(t, fields, "/rows/0/day")
}

func TestExternalTheAdSpendListIsNarrowedToAPeriod(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendRead)

	rows := listedSpend(t, c, externalapi.AdSpendListParams{
		From: externalapi.NewOptDate(spendDay(t, "2026-03-02")), To: externalapi.NewOptDate(spendDay(t, "2026-03-02")),
	})

	ids := lo.Map(rows, func(r externalapi.AdSpendResource, _ int) externalapi.EntityID { return r.ID })
	assert.Contains(t, ids, entityIDString(fixtures.AdSpendOfAFileID))
	assert.Contains(t, ids, entityIDString(fixtures.AdSpendOfTheAPIID))
	assert.NotContains(t, ids, entityIDString(fixtures.AdSpendLaunchFirstDayID))
	assert.NotContains(t, ids, entityIDString(fixtures.AdSpendGlobexID))
}

func TestExternalARowOfAdSpendIsDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendWrite)
	remove := func(id int64) error {
		// test writes: the callers check the delete or its refusal
		return c.AdSpendDelete(t.Context(), externalapi.AdSpendDeleteParams{AdSpendID: entityIDString(id)})
	}

	require.NoError(t, remove(fixtures.AdSpendOfTheAPIID))
	testhelper.ExternalRefusal(t, remove(fixtures.AdSpendOfTheAPIID), http.StatusNotFound)
	testhelper.ExternalRefusal(t, remove(fixtures.AdSpendGlobexID), http.StatusNotFound)
	testhelper.ExternalRefusal(t, remove(fixtures.AdSpendLaunchFirstDayID), http.StatusConflict)
}

// A load of a file is made in the app, and read and undone through the API too.
func TestExternalALoadOfAdSpendIsUndone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAdSpendRead, apitokens.ScopeAdSpendWrite)
	undo := func(id int64, rows int32) error {
		// test writes: the callers check the undo or its refusal
		return c.AdSpendLoadsUndo(t.Context(), &externalapi.UndoAdSpendLoadInput{ConfirmedRows: rows}, externalapi.AdSpendLoadsUndoParams{AdSpendLoadID: entityIDString(id)})
	}

	before, err := c.AdSpendLoadsList(t.Context(), externalapi.AdSpendLoadsListParams{})
	require.NoError(t, err)
	lines := lo.Map(before.Items, func(l externalapi.AdSpendLoadResource, _ int) string {
		return fmt.Sprintf("%s by %s: %d given, %d left, %d replaced", l.ID, l.LoadedBy.Or("-"), l.RowCount, l.RowsLeft, l.ReplacedRows)
	})
	assert.Equal(t, []string{"1 by Alice: 2 given, 1 left, 1 replaced"}, lines)

	err = undo(fixtures.AdSpendLoadAcmeID, 2)
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	err = undo(fixtures.AdSpendLoadGlobexID, 1)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	err = undo(fixtures.AdSpendLoadAcmeID, 1)
	require.NoError(t, err)

	ids := lo.Map(listedSpend(t, c, externalapi.AdSpendListParams{}), func(r externalapi.AdSpendResource, _ int) externalapi.EntityID { return r.ID })
	assert.NotContains(t, ids, entityIDString(fixtures.AdSpendOfAFileID))
	assert.Contains(t, ids, entityIDString(fixtures.AdSpendOfTheAPIID))
	err = undo(fixtures.AdSpendLoadAcmeID, 1)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}
