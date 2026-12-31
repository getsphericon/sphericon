package site_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/adspendentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// The tests that read a whole list work in Initech, whose fixtures hold no ad spend, as its Owner:
// writing ad spend takes the Permission ad_spend:manage (ADR 0427).

func spendDay(t *testing.T, day string) time.Time {
	t.Helper()
	at, err := time.Parse(time.DateOnly, day)
	require.NoError(t, err)
	return at
}

// spendEntry is an entry by hand in US dollars.
func spendEntry(t *testing.T, campaign, first, last, spend string) *siteapi.SiteAdSpendEntryInput {
	t.Helper()
	return &siteapi.SiteAdSpendEntryInput{
		CampaignName: siteapi.AdCampaignName(campaign), FirstDay: spendDay(t, first), LastDay: spendDay(t, last),
		Currency: "USD", Spend: siteapi.MoneyAmount(spend),
	}
}

func enterSpend(t *testing.T, c *siteapi.Client, in *siteapi.SiteAdSpendEntryInput) (siteapi.EntityID, error) {
	t.Helper()
	// test writes: the callers check the entry this makes, or its refusal
	made, err := c.SiteAdSpendEntriesCreate(t.Context(), in, siteapi.SiteAdSpendEntriesCreateParams{WorkspaceID: idStr(fixtures.InitechID)})
	if err != nil {
		return "", err
	}
	return made.ID, nil
}

func initechSpend(t *testing.T, c *siteapi.Client) []siteapi.SiteAdSpendResource {
	t.Helper()
	list, err := c.SiteAdSpendList(t.Context(), siteapi.SiteAdSpendListParams{WorkspaceID: idStr(fixtures.InitechID)})
	require.NoError(t, err)
	return list.Items
}

// spendLines are the rows as "day campaign amount currency", the latest day first.
func spendLines(rows []siteapi.SiteAdSpendResource) []string {
	return lo.Map(rows, func(r siteapi.SiteAdSpendResource, _ int) string {
		return fmt.Sprintf("%s %s %s %s", r.Day.Format(time.DateOnly), r.CampaignName.Or("-"), r.Spend, r.Currency)
	})
}

// auditDiffs are what the entries say was done, as JSON.
func auditDiffs(t *testing.T, entries []*events.AuditEntry) []string {
	t.Helper()
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string {
		diff, err := json.Marshal(e.Diff)
		require.NoError(t, err)
		return string(diff)
	})
}

func spendIDsByDay(rows []siteapi.SiteAdSpendResource) map[string]siteapi.EntityID {
	return lo.SliceToMap(rows, func(r siteapi.SiteAdSpendResource) (string, siteapi.EntityID) {
		return r.Day.Format(time.DateOnly), r.ID
	})
}

func TestAnEntryOfAdSpendIsSpreadOverItsDays(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	id, err := enterSpend(t, owner, spendEntry(t, " Spring sale ", "2026-02-27", "2026-03-01", "100"))
	require.NoError(t, err)

	rows := initechSpend(t, owner)
	lines := spendLines(rows)
	assert.Equal(t, []string{"2026-03-01 Spring sale 33.33 USD", "2026-02-28 Spring sale 33.33 USD", "2026-02-27 Spring sale 33.34 USD"}, lines)
	for _, r := range rows {
		assert.Equal(t, siteapi.AdSpendOriginManual, r.Origin)
		assert.Equal(t, siteapi.NewNilEntityID(id), r.EntryID)
		assert.True(t, r.Clicks.Null, "an entry says nothing of the clicks")
	}
	audited := auditTargetIDs(env.AuditEntries(t, fixtures.InitechID, "ad_spend_entry.create"))
	assert.Equal(t, []string{string(id)}, audited)
}

// A day that stays in the period keeps its row, the others go and come.
func TestAnEntryOfAdSpendIsCorrectedAndRemoved(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	initech := idStr(fixtures.InitechID)
	id, err := enterSpend(t, owner, spendEntry(t, "Spring sale", "2026-03-01", "2026-03-03", "100"))
	require.NoError(t, err)
	before := spendIDsByDay(initechSpend(t, owner))

	corrected := spendEntry(t, "Spring sale 2026", "2026-03-02", "2026-03-04", "50.01")
	corrected.CampaignID = "17000000001"
	require.NoError(t, owner.SiteAdSpendEntriesUpdate(t.Context(), corrected, siteapi.SiteAdSpendEntriesUpdateParams{WorkspaceID: initech, EntryID: id}))

	rows := initechSpend(t, owner)
	lines := spendLines(rows)
	assert.Equal(t, []string{"2026-03-04 Spring sale 2026 16.67 USD", "2026-03-03 Spring sale 2026 16.67 USD", "2026-03-02 Spring sale 2026 16.67 USD"}, lines)
	after := spendIDsByDay(rows)
	assert.Equal(t, before["2026-03-02"], after["2026-03-02"])
	assert.Equal(t, before["2026-03-03"], after["2026-03-03"])
	read, err := owner.SiteAdSpendEntriesGet(t.Context(), siteapi.SiteAdSpendEntriesGetParams{WorkspaceID: initech, EntryID: id})
	require.NoError(t, err)
	want := siteapi.SiteAdSpendEntryResource{
		ID: id, CampaignName: "Spring sale 2026", CampaignID: "17000000001",
		FirstDay: spendDay(t, "2026-03-02"), LastDay: spendDay(t, "2026-03-04"), Currency: "USD", Spend: "50.01",
	}
	assert.Equal(t, want, *read)

	require.NoError(t, owner.SiteAdSpendEntriesDelete(t.Context(), siteapi.SiteAdSpendEntriesDeleteParams{WorkspaceID: initech, EntryID: id}))
	left := initechSpend(t, owner)
	assert.Empty(t, left)
	_, err = owner.SiteAdSpendEntriesGet(t.Context(), siteapi.SiteAdSpendEntriesGetParams{WorkspaceID: initech, EntryID: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	audited := auditActions(env.AuditEntries(t, fixtures.InitechID, "ad_spend_entry.update", "ad_spend_entry.delete"))
	assert.Equal(t, []auditaction.Action{"ad_spend_entry.update", "ad_spend_entry.delete"}, audited)
}

// Two entries of a campaign never share a day: the day would be counted twice.
func TestAnEntryOfAdSpendIsRefusedADayAnotherHas(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	_, err := enterSpend(t, owner, spendEntry(t, "Spring sale", "2026-03-01", "2026-03-03", "30"))
	require.NoError(t, err)
	april, err := enterSpend(t, owner, spendEntry(t, "Spring sale", "2026-03-04", "2026-03-05", "20"))
	require.NoError(t, err)
	_, err = enterSpend(t, owner, spendEntry(t, "Brand", "2026-03-03", "2026-03-03", "7"))
	require.NoError(t, err, "another campaign has the day to itself")
	before := spendLines(initechSpend(t, owner))

	_, err = enterSpend(t, owner, spendEntry(t, "Spring sale", "2026-03-03", "2026-03-10", "80"))
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	withID := spendEntry(t, "Spring sale", "2026-03-03", "2026-03-03", "80")
	withID.CampaignID = "17"
	_, err = enterSpend(t, owner, withID)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	err = owner.SiteAdSpendEntriesUpdate(t.Context(), spendEntry(t, "Spring sale", "2026-03-03", "2026-03-05", "60"),
		siteapi.SiteAdSpendEntriesUpdateParams{WorkspaceID: idStr(fixtures.InitechID), EntryID: april})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	after := spendLines(initechSpend(t, owner))
	assert.Equal(t, before, after, "a refused entry changes nothing")
}

func TestAnEntryOfAdSpendIsRefusedAtItsField(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	for name, tc := range map[string]struct {
		change func(*siteapi.SiteAdSpendEntryInput)
		field  string
	}{
		"no campaign":             {func(in *siteapi.SiteAdSpendEntryInput) { in.CampaignName = "  " }, "campaignName"},
		"a reversed period":       {func(in *siteapi.SiteAdSpendEntryInput) { in.LastDay = spendDay(t, "2026-02-28") }, "lastDay"},
		"a period over a year":    {func(in *siteapi.SiteAdSpendEntryInput) { in.LastDay = spendDay(t, "2027-03-02") }, "lastDay"},
		"an unknown currency":     {func(in *siteapi.SiteAdSpendEntryInput) { in.Currency = "ZZZ" }, "currency"},
		"cents of a whole amount": {func(in *siteapi.SiteAdSpendEntryInput) { in.Currency, in.Spend = "JPY", "10.5" }, "spend"},
	} {
		t.Run(name, func(t *testing.T) {
			in := spendEntry(t, "Spring sale", "2026-03-01", "2026-03-03", "100")
			tc.change(in)
			_, err := enterSpend(t, owner, in)
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refused.Fields, tc.field)
		})
	}
	rows := initechSpend(t, owner)
	assert.Empty(t, rows)
}

// previewSpend reads a file of the plain formats: 2026-03-01 and 1234.56.
func previewSpend(t *testing.T, c *siteapi.Client, file string) (*siteapi.SiteAdSpendFile, error) {
	t.Helper()
	// test writes: the preview keeps nothing: the callers check what it says of the file
	return c.SiteAdSpendPreviewFile(t.Context(), siteapi.SiteAdSpendPreviewFileReq{Data: strings.NewReader(file)}, siteapi.SiteAdSpendPreviewFileParams{
		WorkspaceID: idStr(fixtures.InitechID), DateFormat: siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, DecimalSeparator: siteapi.ContactImportDecimalSeparatorPoint,
	})
}

func loadSpend(t *testing.T, c *siteapi.Client, file string, dates siteapi.ContactImportDateFormat, separator siteapi.ContactImportDecimalSeparator) *siteapi.SiteAdSpendFile {
	t.Helper()
	// test writes: the callers check the rows the file gives
	loaded, err := c.SiteAdSpendLoadFile(t.Context(), siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}, siteapi.SiteAdSpendLoadFileParams{
		WorkspaceID: idStr(fixtures.InitechID), DateFormat: dates, DecimalSeparator: separator,
	})
	require.NoError(t, err)
	return loaded
}

// A file with wrong rows says which and why; the right ones are kept all the same.
func TestAFileOfAdSpendNamesItsWrongRowsAndKeepsTheRight(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	file := strings.Join([]string{
		"Day,Campaign ID,Campaign,Currency,Cost,Clicks,CTR",
		"2026-03-01,17,Brand,usd,10.50,5,1%",
		"01/03/2026,17,Brand,USD,10.50,5,1%",
		"2026-03-02,17,Brand,USD,ten,1.5,1%",
		"2026-03-03,17,Brand,USD,1,1,1%",
		"2026-03-03,17,Brand again,USD,2,1,1%",
		"2026-03-04,17,Brand,USD,1",
		"2026-03-05,,,USD,1,1,1%",
		`2026-03-06,,Search,JPY,"1,200",,1%`,
	}, "\n") + "\n"

	previewed, err := previewSpend(t, owner, file)
	require.NoError(t, err)
	kept := initechSpend(t, owner)
	assert.Empty(t, kept, "a preview keeps nothing")
	assert.Equal(t, int32(2), previewed.RightRows)
	assert.Equal(t, int32(6), previewed.WrongRows)
	reasons := lo.SliceToMap(previewed.Wrong, func(w siteapi.SiteAdSpendWrongRow) (int32, string) { return w.Line, w.Reason })
	lines := lo.Map(previewed.Wrong, func(w siteapi.SiteAdSpendWrongRow, _ int) int32 { return w.Line })
	assert.Equal(t, []int32{3, 4, 5, 6, 7, 8}, lines)
	assert.Contains(t, reasons[3], "Day: ")
	assert.Contains(t, reasons[4], "Cost: ")
	assert.Contains(t, reasons[4], "Clicks: ", "every wrong cell of a row is named")
	assert.Equal(t, reasons[5], reasons[6], "neither of two rows with one name is taken")
	assert.Equal(t, []string{"CTR"}, previewed.IgnoredColumns)
	first, last := siteapi.NewNilDate(spendDay(t, "2026-03-01")), siteapi.NewNilDate(spendDay(t, "2026-03-06"))
	assert.Equal(t, first, previewed.FirstDay)
	assert.Equal(t, last, previewed.LastDay)
	assert.Equal(t, []siteapi.SiteAdSpendTotal{{Currency: "JPY", Spend: "1200"}, {Currency: "USD", Spend: "10.50"}}, previewed.Totals)

	loaded := loadSpend(t, owner, file, siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, siteapi.ContactImportDecimalSeparatorPoint)
	assert.Equal(t, previewed, loaded)
	rows := initechSpend(t, owner)
	written := spendLines(rows)
	assert.Equal(t, []string{"2026-03-06 Search 1200 JPY", "2026-03-01 Brand 10.50 USD"}, written)
	assert.True(t, rows[0].Clicks.Null, "an empty cell is unknown, not zero")
	assert.Equal(t, siteapi.NewNilInt64(5), rows[1].Clicks)
	audited := auditDiffs(t, env.AuditEntries(t, fixtures.InitechID, auditaction.AdSpendImport))
	assert.Equal(t, []string{`{"failed":6,"origin":"file","saved":2}`}, audited)
}

// A file given again replaces the rows of the one before, in place.
func TestAFileOfAdSpendGivenAgainReplacesItsRows(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	iso, point := siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, siteapi.ContactImportDecimalSeparatorPoint
	loadSpend(t, owner, "day,campaign_id,campaign,currency,spend,clicks\n2026-03-01,17,Brand,USD,10,5\n2026-03-02,17,Brand,USD,11,6\n", iso, point)
	before := spendIDsByDay(initechSpend(t, owner))

	loadSpend(t, owner, "day,campaign_id,campaign,currency,spend\n2026-03-02,17,Brand renamed,EUR,12.25\n", iso, point)

	rows := initechSpend(t, owner)
	lines := spendLines(rows)
	assert.Equal(t, []string{"2026-03-02 Brand renamed 12.25 EUR", "2026-03-01 Brand 10.00 USD"}, lines)
	assert.True(t, rows[0].Clicks.Null, "a value the new row does not know is unknown")
	after := spendIDsByDay(rows)
	assert.Equal(t, before, after)
}

func TestAFileOfAdSpendIsReadInItsOwnFormats(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	loadSpend(t, owner, "\xEF\xBB\xBFDate;Campaign name;Currency code;Spend;Impressions\n03.04.2026;Marke;EUR;1.234,56;12.000\n",
		siteapi.ContactImportDateFormatDdDotMmDotYyyy, siteapi.ContactImportDecimalSeparatorComma)

	rows := initechSpend(t, owner)
	lines := spendLines(rows)
	assert.Equal(t, []string{"2026-04-03 Marke 1234.56 EUR"}, lines)
	assert.Equal(t, siteapi.NewNilInt64(12000), rows[0].Impressions)
}

func TestAFileOfAdSpendIsRefusedWholeByItsHeader(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	for name, file := range map[string]string{
		"no amount":     "day,campaign,currency\n2026-03-01,Brand,USD\n",
		"no campaign":   "day,currency,spend\n2026-03-01,USD,1\n",
		"two amounts":   "day,campaign,currency,spend,cost\n2026-03-01,Brand,USD,1,2\n",
		"too many rows": "day,campaign,currency,spend\n" + strings.Repeat("2026-03-01,Brand,USD,1\n", 50_001),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := previewSpend(t, owner, file)
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			message := testhelper.SiteMessage(refused)
			assert.NotEmpty(t, message)
		})
	}
}

// The pair of a row with an ID and one with only the same name is one campaign, in a file as between
// two of them: it takes the ID and keeps its own row.
func TestAFileOfAdSpendWithIDsReplacesTheOneWithNames(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	iso, point := siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, siteapi.ContactImportDecimalSeparatorPoint
	loadSpend(t, owner, "day,campaign,currency,spend\n2026-03-01,Brand,USD,10\n2026-03-02,Brand,USD,11\n", iso, point)
	before := spendIDsByDay(initechSpend(t, owner))

	loadSpend(t, owner, "day,campaign_id,campaign,currency,spend\n2026-03-01,17,Brand,USD,20\n2026-03-02,17,Brand,USD,21\n", iso, point)
	withIDs := initechSpend(t, owner)
	loadSpend(t, owner, "day,campaign,currency,spend\n2026-03-02,Brand,USD,31\n", iso, point)

	lines := spendLines(withIDs)
	assert.Equal(t, []string{"2026-03-02 Brand 21.00 USD", "2026-03-01 Brand 20.00 USD"}, lines)
	assert.Equal(t, siteapi.NewNilString("17"), withIDs[0].CampaignID)
	rows := initechSpend(t, owner)
	last := spendLines(rows)
	assert.Equal(t, []string{"2026-03-02 Brand 31.00 USD", "2026-03-01 Brand 20.00 USD"}, last)
	assert.Equal(t, siteapi.NewNilString("17"), rows[0].CampaignID, "a name of one campaign is that campaign")
	after := spendIDsByDay(rows)
	assert.Equal(t, before, after)
}

// A row by the name alone that is wrong elsewhere is still a row of the campaign held under that name.
func TestAFileOfAdSpendMatchesAWrongRowByNameWithTheRowsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	iso, point := siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, siteapi.ContactImportDecimalSeparatorPoint
	loadSpend(t, owner, "day,campaign_id,campaign,currency,spend\n2026-03-01,17,Brand,USD,1\n", iso, point)
	before := initechSpend(t, owner)
	file := "day,campaign_id,campaign,currency,spend\n2026-03-01,17,Renamed,USD,10\n2026-03-01,,Brand,USD,five\n"

	previewed, err := previewSpend(t, owner, file)
	require.NoError(t, err)
	loaded := loadSpend(t, owner, file+"2026-03-02,17,Brand,USD,2\n", iso, point)

	lines := lo.Map(previewed.Wrong, func(w siteapi.SiteAdSpendWrongRow, _ int) int32 { return w.Line })
	assert.Equal(t, []int32{2, 3}, lines)
	assert.Contains(t, previewed.Wrong[1].Reason, "spend: ")
	assert.Equal(t, previewed.Wrong, loaded.Wrong)
	rows := initechSpend(t, owner)
	kept := spendLines(rows)
	assert.Equal(t, []string{"2026-03-02 Brand 2.00 USD", "2026-03-01 Brand 1.00 USD"}, kept)
	assert.Equal(t, before[0], rows[1], "the row held is as it was, with its ID and its campaign's")
}

// Of two rows of one campaign and day neither is kept, also when one gives only the name or is wrong in
// another cell.
func TestAFileOfAdSpendKeepsNoRowOfARepeatedPair(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	for name, rows := range map[string]string{
		"with the ID and without": "2026-03-01,17,Brand,USD,10\n2026-03-01,,Brand,USD,5\n",
		"one with a wrong amount": "2026-03-01,17,Brand,USD,10\n2026-03-01,17,Brand,USD,five\n",
		"one of no such currency": "2026-03-01,,Brand,USD,10\n2026-03-01,,Brand,ZZZ,5\n",
	} {
		t.Run(name, func(t *testing.T) {
			previewed, err := previewSpend(t, owner, "day,campaign_id,campaign,currency,spend\n"+rows+"2026-03-02,17,Brand,USD,1\n")
			require.NoError(t, err)
			assert.Equal(t, int32(1), previewed.RightRows)
			lines := lo.Map(previewed.Wrong, func(w siteapi.SiteAdSpendWrongRow, _ int) int32 { return w.Line })
			assert.Equal(t, []int32{2, 3}, lines)
		})
	}
}

// The names that Google Ads and Meta Ads give the columns of their reports.
func TestAFileOfAdSpendIsReadByTheHeadersOfAnAdPlatform(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	total := func(currency, spend string) []siteapi.SiteAdSpendTotal {
		return []siteapi.SiteAdSpendTotal{{Currency: siteapi.CurrencyCode(currency), Spend: siteapi.MoneyAmount(spend)}}
	}
	for name, tc := range map[string]struct {
		file   string
		totals []siteapi.SiteAdSpendTotal
	}{
		"Google Ads":                          {"Day,Customer ID,Campaign,Campaign ID,Currency code,Cost,Impr.,Clicks\n2026-03-01,123-456-7890,Brand,17,EUR,10.50,1200,5\n", total("EUR", "10.50")},
		"Meta Ads":                            {"Day,Campaign name,Amount spent (USD),Impressions,Clicks (all)\n2026-03-01,Brand,10.50,1200,5\n", total("USD", "10.50")},
		"a column of the currency goes first": {"Day,Campaign name,Currency,Amount spent (USD)\n2026-03-01,Brand,EUR,10.50\n", total("EUR", "10.50")},
	} {
		t.Run(name, func(t *testing.T) {
			previewed, err := previewSpend(t, owner, tc.file)
			require.NoError(t, err)
			assert.Equal(t, tc.totals, previewed.Totals)
			assert.Empty(t, previewed.IgnoredColumns)
		})
	}
}

// "(All)" says that a figure is of every kind, and no currency.
func TestAHeaderOfAllIsNoAmountInLek(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	previewed, err := previewSpend(t, owner, "Day,Campaign,Currency,Cost,COST (ALL)\n2026-03-01,Brand,USD,10.50,12\n")

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteAdSpendTotal{{Currency: "USD", Spend: "10.50"}}, previewed.Totals)
	assert.Equal(t, []string{"COST (ALL)"}, previewed.IgnoredColumns)
}

// Reading a number takes the square of its length, so a cell of megabytes of digits would hold a
// processor for minutes: it is refused by its length.
func TestAnEndlessNumberInAFileOfAdSpendIsRefusedAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	amount, digits := "1."+strings.Repeat("0", 64), strings.Repeat("0", 5_000_000)+"1"

	previewed, err := previewSpend(t, owner, "day,campaign,currency,spend,clicks\n2026-03-01,Brand,USD,"+amount+",1\n2026-03-02,Brand,USD,1,"+digits+"\n2026-03-03,Brand,USD,1,1\n")

	require.NoError(t, err)
	assert.Equal(t, int32(1), previewed.RightRows)
	assert.Equal(t, int32(2), previewed.WrongRows)
}

// Spend held by another origin, or by the same one under another account or none, is told before
// more of it is kept. The rows a file would replace are not.
func TestAPreviewOfAdSpendSaysWhereElseTheCampaignHasIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	iso, point := siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, siteapi.ContactImportDecimalSeparatorPoint
	loadSpend(t, owner, "day,account_id,campaign_id,campaign,currency,spend\n2026-03-01,,17,Brand,USD,1\n2026-03-01,act_1,17,Brand,USD,1\n2026-03-01,act_1,18,Search,USD,1\n", iso, point)
	_, err := enterSpend(t, owner, spendEntry(t, "Brand", "2026-03-01", "2026-03-02", "10"))
	require.NoError(t, err)
	place := func(origin siteapi.AdSpendOrigin, account siteapi.NilString) siteapi.SiteAdSpendElsewhere {
		return siteapi.SiteAdSpendElsewhere{Origin: origin, AccountID: account, Campaigns: []string{"Brand"}}
	}
	noAccount, inAccount := siteapi.NilString{Null: true}, siteapi.NewNilString("act_1")

	file, err := previewSpend(t, owner, "day,account_id,campaign_id,campaign,currency,spend\n2026-03-01,act_1,17,Brand,USD,2\n2026-03-09,act_1,18,Search,USD,2\n")
	require.NoError(t, err)
	entry, err := owner.SiteAdSpendEntriesPreview(t.Context(), spendEntry(t, "Brand", "2026-03-01", "2026-03-01", "5"),
		siteapi.SiteAdSpendEntriesPreviewParams{WorkspaceID: idStr(fixtures.InitechID)})
	require.NoError(t, err)

	assert.Equal(t, []siteapi.SiteAdSpendElsewhere{place(siteapi.AdSpendOriginFile, noAccount), place(siteapi.AdSpendOriginManual, noAccount)}, file.Elsewhere)
	assert.Equal(t, []siteapi.SiteAdSpendElsewhere{place(siteapi.AdSpendOriginFile, noAccount), place(siteapi.AdSpendOriginFile, inAccount)}, entry.Elsewhere)
}

// Two entries of one campaign, one by its ID and one by its name, meet at once: the second waits for
// the first and is refused.
func TestTwoEntriesOfAdSpendAtOnceNeverShareADay(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	withID, nameOnly := spendEntry(t, "Brand", "2026-03-01", "2026-03-02", "10"), spendEntry(t, "Brand", "2026-03-02", "2026-03-03", "10")
	withID.CampaignID = "17"
	enter := func(in *siteapi.SiteAdSpendEntryInput) func() error {
		return func() error {
			_, err := enterSpend(t, owner, in)
			return err
		}
	}

	errs := env.QueueBehindKey(t, postgres.WorkspaceKey("ad-spend", fixtures.InitechID),
		testhelper.Writer{Name: "with the ID", Run: enter(withID)}, testhelper.Writer{Name: "by the name", Run: enter(nameOnly)})

	require.NoError(t, errs["with the ID"])
	testhelper.SiteRefusal(t, errs["by the name"], http.StatusConflict)
}

// A correction and a removal of one entry take it before its rows, so neither holds what the other
// waits for.
func TestAnEntryOfAdSpendIsRemovedWhileItIsCorrected(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	id, err := enterSpend(t, owner, spendEntry(t, "Brand", "2026-03-01", "2026-03-03", "30"))
	require.NoError(t, err)
	initech := idStr(fixtures.InitechID)
	entry := testhelper.Key(id)
	release := env.HoldOpen(t, env.DB.Scoped(fixtures.InitechID), func(ts *ent.Scoped) error {
		_, err := ts.AdSpendEntry().Query().Where(adspendentry.ID(entry)).ForUpdate().Only(t.Context())
		return err
	})

	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "correction", Run: func() error {
			// test writes: the correction that meets the removal is the operation under test
			return owner.SiteAdSpendEntriesUpdate(t.Context(), spendEntry(t, "Brand", "2026-03-02", "2026-03-04", "9"),
				siteapi.SiteAdSpendEntriesUpdateParams{WorkspaceID: initech, EntryID: id})
		}},
		testhelper.Writer{Name: "removal", Run: func() error {
			// test writes: the removal that meets the correction is the operation under test
			return owner.SiteAdSpendEntriesDelete(t.Context(), siteapi.SiteAdSpendEntriesDeleteParams{WorkspaceID: initech, EntryID: id})
		}},
	)

	require.NoError(t, errs["correction"])
	require.NoError(t, errs["removal"])
	left := initechSpend(t, owner)
	assert.Empty(t, left)
}

func TestTheAdSpendListIsNarrowed(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	listed := func(params siteapi.SiteAdSpendListParams) []siteapi.EntityID {
		t.Helper()
		params.WorkspaceID = idStr(fixtures.AcmeID)
		list, err := owner.SiteAdSpendList(t.Context(), params)
		require.NoError(t, err)
		return lo.Map(list.Items, func(r siteapi.SiteAdSpendResource, _ int) siteapi.EntityID { return r.ID })
	}

	ofFile := listed(siteapi.SiteAdSpendListParams{Origin: []siteapi.AdSpendOrigin{siteapi.AdSpendOriginFile}})
	assert.Equal(t, []siteapi.EntityID{idStr(fixtures.AdSpendOfAFileID)}, ofFile)
	byID := listed(siteapi.SiteAdSpendListParams{Search: siteapi.NewOptString("2385")})
	assert.Equal(t, []siteapi.EntityID{idStr(fixtures.AdSpendOfTheAPIID)}, byID)
	byName := listed(siteapi.SiteAdSpendListParams{Search: siteapi.NewOptString("brand")})
	assert.Equal(t, []siteapi.EntityID{idStr(fixtures.AdSpendOfAFileID)}, byName)
}

func TestSelectedAdSpendIsDeletedUnlessADayOfAnEntryIsAmongIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAdSpendDeleteManyParams{WorkspaceID: idStr(fixtures.AcmeID)}
	ofFile, ofAPI := idStr(fixtures.AdSpendOfAFileID), idStr(fixtures.AdSpendOfTheAPIID)
	// kept are the rows the test selects that are still there.
	kept := func() []int64 {
		t.Helper()
		ids, err := env.Unscoped.AdSpend.Query().
			Where(entadspend.IDIn(fixtures.AdSpendOfAFileID, fixtures.AdSpendOfTheAPIID, fixtures.AdSpendGlobexID)).
			Order(entadspend.ByID()).IDs(t.Context())
		require.NoError(t, err)
		return ids
	}

	err := owner.SiteAdSpendDeleteMany(t.Context(), &siteapi.SiteDeleteAdSpendInput{Ids: []siteapi.EntityID{ofFile, idStr(fixtures.AdSpendLaunchFirstDayID)}}, params)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	before := kept()
	assert.Equal(t, []int64{fixtures.AdSpendOfAFileID, fixtures.AdSpendOfTheAPIID, fixtures.AdSpendGlobexID}, before, "a refused delete deletes nothing")

	require.NoError(t, owner.SiteAdSpendDeleteMany(t.Context(), &siteapi.SiteDeleteAdSpendInput{Ids: []siteapi.EntityID{ofFile, ofAPI, idStr(fixtures.AdSpendGlobexID)}}, params))
	left := kept()
	assert.Equal(t, []int64{fixtures.AdSpendGlobexID}, left, "another Workspace's row stays")
	audited := auditDiffs(t, env.AuditEntries(t, fixtures.AcmeID, auditaction.AdSpendDelete))
	assert.Equal(t, []string{`{"deleted":2}`}, audited)
}

func TestAnEntryOfAdSpendOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme, id := idStr(fixtures.AcmeID), idStr(fixtures.AdSpendEntryGlobexID)

	_, err := owner.SiteAdSpendEntriesGet(t.Context(), siteapi.SiteAdSpendEntriesGetParams{WorkspaceID: acme, EntryID: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = owner.SiteAdSpendEntriesUpdate(t.Context(), spendEntry(t, "pwned", "2026-03-01", "2026-03-01", "1"), siteapi.SiteAdSpendEntriesUpdateParams{WorkspaceID: acme, EntryID: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = owner.SiteAdSpendEntriesDelete(t.Context(), siteapi.SiteAdSpendEntriesDeleteParams{WorkspaceID: acme, EntryID: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
