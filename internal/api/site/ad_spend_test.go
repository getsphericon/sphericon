package site_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Writing ad spend takes the Permission ad_spend:manage (ADR 0427). The tests that count the rows of a Workspace work
// in Adbook, Adfiles, Adnames and Adplaces, which Adam owns, or in Initech, whose fixtures hold no ad spend.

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

func loadSpend(t *testing.T, c *siteapi.Client, file string, dates siteapi.ContactImportDateFormat, separator siteapi.ContactImportDecimalSeparator) *siteapi.SiteAdSpendFile {
	t.Helper()
	// test writes: the callers check the rows the file gives
	loaded, err := c.SiteAdSpendLoadFile(t.Context(), siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}, siteapi.SiteAdSpendLoadFileParams{
		WorkspaceID: idStr(fixtures.InitechID), DateFormat: dates, DecimalSeparator: separator,
	})
	require.NoError(t, err)
	return loaded
}

// auditDiffs are what the entries say was done.
func auditDiffs(entries []*events.AuditEntry) []map[string]any {
	return lo.Map(entries, func(e *events.AuditEntry, _ int) map[string]any { return e.Diff })
}

// adSpendOf are the stored rows of the Workspace, the first day first.
func adSpendOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []*ent.AdSpend {
	t.Helper()
	rows, err := env.Unscoped.AdSpend.Query().Where(entadspend.WorkspaceID(workspaceID)).
		Order(entadspend.ByDay(), entadspend.ByID()).All(t.Context())
	require.NoError(t, err)
	return rows
}

// adSpendLines are the rows as "day id/campaign amount currency".
func adSpendLines(rows []*ent.AdSpend) []string {
	return lo.Map(rows, func(r *ent.AdSpend, _ int) string {
		return fmt.Sprintf("%s %s/%s %s %s", r.Day.Format(time.DateOnly), r.CampaignID, r.CampaignName, r.Spend, r.Currency)
	})
}

func adSpendIDs(rows []*ent.AdSpend) []int64 {
	return lo.Map(rows, func(r *ent.AdSpend, _ int) int64 { return r.ID })
}

func TestSiteAdSpendEntriesCreateSpreadsTheAmountOverItsDays(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteAdSpendEntriesCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := fakeAdSpendEntryForm(gofakeit.New(1))
	form.CampaignName = " Spring sale "
	form.FirstDay, form.LastDay = adDay(2026, time.February, 27), adDay(2026, time.March, 1)
	form.Spend = "100"

	entry, err := olga.SiteAdSpendEntriesCreate(t.Context(), form, params)

	require.NoError(t, err)
	rows := adSpendOf(t, env, fixtures.InitechID)
	lines := adSpendLines(rows)
	assert.Equal(t, []string{"2026-02-27 /Spring sale 33.34 USD", "2026-02-28 /Spring sale 33.33 USD", "2026-03-01 /Spring sale 33.33 USD"}, lines)
	entryID := testhelper.Key(entry.ID)
	stored, err := env.Unscoped.AdSpendEntry.Get(t.Context(), entryID)
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.InitechID), stored.WorkspaceID)
	assert.Equal(t, "Spring sale", stored.CampaignName)
	assert.Equal(t, string(form.CampaignID), stored.CampaignID)
	assert.Equal(t, "2026-02-27", stored.FirstDay.Format(time.DateOnly))
	assert.Equal(t, "2026-03-01", stored.LastDay.Format(time.DateOnly))
	assert.Equal(t, "USD", stored.Currency)
	assert.Equal(t, "100", stored.Spend.String())
	for _, row := range rows {
		assert.Equal(t, adspendorigin.Manual, row.Origin)
		assert.Equal(t, &entryID, row.AdSpendEntryID)
		assert.Empty(t, row.Clicks, "an entry says nothing of the clicks")
	}
	audited := auditTargetIDs(env.AuditEntries(t, fixtures.InitechID, "ad_spend_entry.create"))
	assert.Equal(t, []string{string(entry.ID)}, audited)
}

func TestSiteAdSpendEntriesCreateTakesADayOfAnotherCampaign(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := siteapi.SiteAdSpendEntriesCreateParams{WorkspaceID: eid(fixtures.AdbookID)}
	form := fakeAdSpendEntryForm(gofakeit.New(1))
	form.CampaignName = "Summer sale"
	form.FirstDay, form.LastDay = adDay(2026, time.March, 3), adDay(2026, time.March, 3)
	form.Spend = "9"

	entry, err := adam.SiteAdSpendEntriesCreate(t.Context(), form, params)

	require.NoError(t, err)
	entryID := testhelper.Key(entry.ID)
	rows := lo.Filter(adSpendOf(t, env, fixtures.AdbookID), func(r *ent.AdSpend, _ int) bool { return lo.FromPtr(r.AdSpendEntryID) == entryID })
	lines := adSpendLines(rows)
	assert.Equal(t, []string{"2026-03-03 /Summer sale 9 USD"}, lines)
}

// adbookDays are the rows of Adbook's entries as the fixtures hold them.
var adbookDays = []string{
	"2026-03-01 /Spring sale 33.34 USD", "2026-03-02 /Spring sale 33.33 USD", "2026-03-03 /Spring sale 33.33 USD",
	"2026-03-03 /Brand 7 USD", "2026-03-04 /Spring sale 10 USD", "2026-03-05 /Spring sale 10 USD",
}

// Two entries of a campaign never share a day: the day would be counted twice.
func TestSiteAdSpendEntriesCreateRefusesADayAnotherEntryHas(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := siteapi.SiteAdSpendEntriesCreateParams{WorkspaceID: eid(fixtures.AdbookID)}
	for name, campaignID := range map[string]siteapi.AdPlatformID{
		"by the same name":           "",
		"by an ID and the same name": "17",
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeAdSpendEntryForm(gofakeit.New(1))
			form.CampaignName, form.CampaignID = "Spring sale", campaignID
			form.FirstDay, form.LastDay = adDay(2026, time.March, 3), adDay(2026, time.March, 10)

			_, err := adam.SiteAdSpendEntriesCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			lines := adSpendLines(adSpendOf(t, env, fixtures.AdbookID))
			assert.Equal(t, adbookDays, lines, "a refused entry changes nothing")
		})
	}
}

func TestSiteAdSpendEntriesCreateRefusesAnAmountItCannotSpread(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteAdSpendEntriesCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	for name, tc := range map[string]struct {
		change func(*siteapi.SiteAdSpendEntryInput)
		field  string
	}{
		"a reversed period":       {func(form *siteapi.SiteAdSpendEntryInput) { form.LastDay = adDay(2026, time.February, 28) }, "lastDay"},
		"a period over a year":    {func(form *siteapi.SiteAdSpendEntryInput) { form.LastDay = adDay(2027, time.March, 2) }, "lastDay"},
		"an unknown currency":     {func(form *siteapi.SiteAdSpendEntryInput) { form.Currency = "ZZZ" }, "currency"},
		"cents of a whole amount": {func(form *siteapi.SiteAdSpendEntryInput) { form.Currency, form.Spend = "JPY", "10.5" }, "spend"},
		// A person reads the name in the list, so the ID does not stand for it.
		"a blank name beside an ID": {func(form *siteapi.SiteAdSpendEntryInput) { form.CampaignName, form.CampaignID = "  ", "17" }, "campaignName"},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeAdSpendEntryForm(gofakeit.New(1))
			tc.change(form)

			_, err := olga.SiteAdSpendEntriesCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refused.Fields, tc.field)
			rows := adSpendOf(t, env, fixtures.InitechID)
			assert.Empty(t, rows)
		})
	}
}

func TestSiteAdSpendEntriesGet(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAdSpendEntriesGetParams{WorkspaceID: eid(fixtures.AcmeID), EntryID: eid(fixtures.AdSpendEntryLaunchID)}

	entry, err := john.SiteAdSpendEntriesGet(t.Context(), params)

	require.NoError(t, err)
	want := siteapi.SiteAdSpendEntryResource{
		ID: eid(fixtures.AdSpendEntryLaunchID), CampaignName: "Spring launch",
		FirstDay: adDay(2026, time.March, 1), LastDay: adDay(2026, time.March, 3), Currency: "USD", Spend: "100.00",
	}
	assert.Equal(t, want, *entry)
}

// A day that stays in the period keeps its row, the others go and come.
func TestSiteAdSpendEntriesUpdateMovesThePeriod(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := siteapi.SiteAdSpendEntriesUpdateParams{WorkspaceID: eid(fixtures.AdbookID), EntryID: eid(fixtures.AdSpendEntryAdbookSpringID)}
	form := fakeAdSpendEntryForm(gofakeit.New(1))
	form.CampaignName, form.CampaignID = "Spring sale 2026", "17000000001"
	form.FirstDay, form.LastDay = adDay(2026, time.March, 2), adDay(2026, time.March, 4)
	form.Spend = "50.01"

	err := adam.SiteAdSpendEntriesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entry, err := env.Unscoped.AdSpendEntry.Get(t.Context(), fixtures.AdSpendEntryAdbookSpringID)
	require.NoError(t, err)
	assert.Equal(t, "Spring sale 2026", entry.CampaignName)
	assert.Equal(t, "17000000001", entry.CampaignID)
	assert.Equal(t, "2026-03-02", entry.FirstDay.Format(time.DateOnly))
	assert.Equal(t, "2026-03-04", entry.LastDay.Format(time.DateOnly))
	assert.Equal(t, "USD", entry.Currency)
	assert.Equal(t, "50.01", entry.Spend.String())
	rows := lo.Filter(adSpendOf(t, env, fixtures.AdbookID), func(r *ent.AdSpend, _ int) bool {
		return lo.FromPtr(r.AdSpendEntryID) == fixtures.AdSpendEntryAdbookSpringID
	})
	lines := adSpendLines(rows)
	assert.Equal(t, []string{
		"2026-03-02 17000000001/Spring sale 2026 16.67 USD", "2026-03-03 17000000001/Spring sale 2026 16.67 USD", "2026-03-04 17000000001/Spring sale 2026 16.67 USD",
	}, lines)
	kept := adSpendIDs(rows)[:2]
	assert.Equal(t, []int64{fixtures.AdSpendAdbookSpringSecondID, fixtures.AdSpendAdbookSpringThirdID}, kept)
	audited := auditTargetIDs(env.AuditEntries(t, fixtures.AdbookID, "ad_spend_entry.update"))
	assert.Equal(t, []string{string(params.EntryID)}, audited)
}

func TestSiteAdSpendEntriesUpdateRefusesADayAnotherEntryHas(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := siteapi.SiteAdSpendEntriesUpdateParams{WorkspaceID: eid(fixtures.AdbookID), EntryID: eid(fixtures.AdSpendEntryAdbookSpringLaterID)}
	form := fakeAdSpendEntryForm(gofakeit.New(1))
	form.CampaignName = "Spring sale"
	form.FirstDay, form.LastDay = adDay(2026, time.March, 3), adDay(2026, time.March, 5)
	form.Spend = "60"

	err := adam.SiteAdSpendEntriesUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	entry, err := env.Unscoped.AdSpendEntry.Get(t.Context(), fixtures.AdSpendEntryAdbookSpringLaterID)
	require.NoError(t, err)
	assert.Equal(t, "Spring sale", entry.CampaignName)
	assert.Empty(t, entry.CampaignID)
	assert.Equal(t, "2026-03-04", entry.FirstDay.Format(time.DateOnly))
	assert.Equal(t, "2026-03-05", entry.LastDay.Format(time.DateOnly))
	assert.Equal(t, "USD", entry.Currency)
	assert.Equal(t, "20", entry.Spend.String())
	lines := adSpendLines(adSpendOf(t, env, fixtures.AdbookID))
	assert.Equal(t, adbookDays, lines, "a refused entry changes nothing")
}

func TestSiteAdSpendEntriesDeleteTakesEveryDayOfTheEntry(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := siteapi.SiteAdSpendEntriesDeleteParams{WorkspaceID: eid(fixtures.AdbookID), EntryID: eid(fixtures.AdSpendEntryAdbookSpringID)}

	err := adam.SiteAdSpendEntriesDelete(t.Context(), params)

	require.NoError(t, err)
	left := adSpendIDs(adSpendOf(t, env, fixtures.AdbookID))
	assert.Equal(t, []int64{fixtures.AdSpendAdbookBrandID, fixtures.AdSpendAdbookLaterFirstID, fixtures.AdSpendAdbookLaterSecondID}, left)
	_, err = env.Unscoped.AdSpendEntry.Get(t.Context(), fixtures.AdSpendEntryAdbookSpringID)
	assert.True(t, ent.IsNotFound(err), "the entry goes with its days: %v", err)
	audited := auditTargetIDs(env.AuditEntries(t, fixtures.AdbookID, "ad_spend_entry.delete"))
	assert.Equal(t, []string{string(params.EntryID)}, audited)
}

func TestSiteAdSpendEntriesGetFindsNoEntryOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAdSpendEntriesGetParams{WorkspaceID: eid(fixtures.AcmeID), EntryID: eid(fixtures.AdSpendEntryGlobexID)}

	_, err := john.SiteAdSpendEntriesGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// assertGlobexEntryStays fails unless Globex' entry is as its fixture row has it.
func assertGlobexEntryStays(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	entry, err := env.Unscoped.AdSpendEntry.Get(t.Context(), fixtures.AdSpendEntryGlobexID)
	require.NoError(t, err)
	assert.Equal(t, "Globex only campaign", entry.CampaignName)
	assert.Equal(t, "2026-03-01", entry.FirstDay.Format(time.DateOnly))
	assert.Equal(t, "2026-03-01", entry.LastDay.Format(time.DateOnly))
	assert.Equal(t, "10", entry.Spend.String())
	assert.Equal(t, "USD", entry.Currency)
	assert.Empty(t, entry.CampaignID)
}

func TestSiteAdSpendEntriesUpdateFindsNoEntryOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAdSpendEntriesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), EntryID: eid(fixtures.AdSpendEntryGlobexID)}
	form := fakeAdSpendEntryForm(gofakeit.New(1))

	err := john.SiteAdSpendEntriesUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	assertGlobexEntryStays(t, env)
}

func TestSiteAdSpendEntriesDeleteFindsNoEntryOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAdSpendEntriesDeleteParams{WorkspaceID: eid(fixtures.AcmeID), EntryID: eid(fixtures.AdSpendEntryGlobexID)}

	err := john.SiteAdSpendEntriesDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	assertGlobexEntryStays(t, env)
}

// adSpendMixedFile has two right rows, the first and the last, and six wrong ones.
var adSpendMixedFile = adSpendFile(
	"Day,Campaign ID,Campaign,Currency,Cost,Clicks,CTR",
	"2026-03-01,17,Brand,usd,10.50,5,1%",
	"01/03/2026,17,Brand,USD,10.50,5,1%",
	"2026-03-02,17,Brand,USD,ten,1.5,1%",
	"2026-03-03,17,Brand,USD,1,1,1%",
	"2026-03-03,17,Brand again,USD,2,1,1%",
	"2026-03-04,17,Brand,USD,1",
	"2026-03-05,,,USD,1,1,1%",
	`2026-03-06,,Search,JPY,"1,200",,1%`,
)

// adSpendMixedAnswer names every wrong cell of a row, and takes neither of two rows with one name.
var adSpendMixedAnswer = siteapi.SiteAdSpendFile{
	RightRows: 2,
	WrongRows: 6,
	Wrong: []siteapi.SiteAdSpendWrongRow{
		{Line: 3, Reason: "Day: not a date in the chosen format"},
		{Line: 4, Reason: "Cost: not a number written with the chosen decimal separator; Clicks: must be a whole number"},
		{Line: 5, Reason: "another row has the same account, campaign and day: add up what they spent in one row"},
		{Line: 6, Reason: "another row has the same account, campaign and day: add up what they spent in one row"},
		{Line: 7, Reason: "the row has another number of cells than the header"},
		{Line: 8, Reason: "Campaign: name the campaign, or give its ID"},
	},
	FirstDay:       siteapi.NewNilDate(adDay(2026, time.March, 1)),
	LastDay:        siteapi.NewNilDate(adDay(2026, time.March, 6)),
	Totals:         []siteapi.SiteAdSpendTotal{{Currency: "JPY", Spend: "1200"}, {Currency: "USD", Spend: "10.50"}},
	IgnoredColumns: []string{"CTR"},
	Elsewhere:      []siteapi.SiteAdSpendElsewhere{},
}

func TestSiteAdSpendPreviewFileNamesTheWrongRowsAndKeepsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := adSpendPreviewParams(eid(fixtures.InitechID))
	form := siteapi.SiteAdSpendPreviewFileReq{Data: strings.NewReader(adSpendMixedFile)}

	preview, err := olga.SiteAdSpendPreviewFile(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, adSpendMixedAnswer, *preview)
	rows := adSpendOf(t, env, fixtures.InitechID)
	assert.Empty(t, rows)
}

func TestSiteAdSpendLoadFileKeepsTheRightRowsBesideTheWrong(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := adSpendLoadParams(eid(fixtures.InitechID))
	form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(adSpendMixedFile)}

	loaded, err := olga.SiteAdSpendLoadFile(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, adSpendMixedAnswer, *loaded)
	rows := adSpendOf(t, env, fixtures.InitechID)
	lines := adSpendLines(rows)
	assert.Equal(t, []string{"2026-03-01 17/Brand 10.5 USD", "2026-03-06 /Search 1200 JPY"}, lines)
	assert.Equal(t, new(int64(5)), rows[0].Clicks)
	assert.Empty(t, rows[1].Clicks, "an empty cell is unknown, not zero")
	audited := auditDiffs(env.AuditEntries(t, fixtures.InitechID, auditaction.AdSpendImport))
	assert.Equal(t, []map[string]any{{adspend.DiffFailed: 6.0, adspend.DiffOrigin: string(adspendorigin.File), adspend.DiffSaved: 2.0}}, audited)
}

// A file given again replaces the rows of the one before, in place.
func TestSiteAdSpendLoadFileReplacesTheRowOfTheFileBefore(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := adSpendLoadParams(eid(fixtures.AdfilesID))
	file := adSpendFile("day,campaign_id,campaign,currency,spend", "2026-03-02,17,Brand renamed,EUR,12.25")
	form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}

	_, err := adam.SiteAdSpendLoadFile(t.Context(), form, params)

	require.NoError(t, err)
	rows := adSpendOf(t, env, fixtures.AdfilesID)
	lines := adSpendLines(rows)
	assert.Equal(t, []string{"2026-03-01 17/Brand 10 USD", "2026-03-02 17/Brand renamed 12.25 EUR"}, lines)
	ids := adSpendIDs(rows)
	assert.Equal(t, []int64{fixtures.AdSpendAdfilesFirstID, fixtures.AdSpendAdfilesSecondID}, ids)
	assert.Empty(t, rows[1].Clicks, "a value the new row does not know is unknown")
}

func TestSiteAdSpendLoadFileReadsTheFormatsOfTheFile(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteAdSpendLoadFileParams{
		WorkspaceID: eid(fixtures.InitechID), DateFormat: siteapi.ContactImportDateFormatDdDotMmDotYyyy,
		DecimalSeparator: siteapi.ContactImportDecimalSeparatorComma,
	}
	file := adSpendFile("\xEF\xBB\xBFDate;Campaign name;Currency code;Spend;Impressions", "03.04.2026;Marke;EUR;1.234,56;12.000")
	form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}

	_, err := olga.SiteAdSpendLoadFile(t.Context(), form, params)

	require.NoError(t, err)
	rows := adSpendOf(t, env, fixtures.InitechID)
	lines := adSpendLines(rows)
	assert.Equal(t, []string{"2026-04-03 /Marke 1234.56 EUR"}, lines)
	assert.Equal(t, new(int64(12000)), rows[0].Impressions)
}

func TestSiteAdSpendPreviewFileRefusesAFileItCannotRead(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := adSpendPreviewParams(eid(fixtures.InitechID))
	for name, tc := range map[string]struct{ file, message string }{
		"no amount": {
			adSpendFile("day,campaign,currency", "2026-03-01,Brand,USD"),
			"the file has no Spend column: name its columns in the first row",
		},
		"no campaign": {
			adSpendFile("day,currency,spend", "2026-03-01,USD,1"),
			"the file has no Campaign column: name its columns in the first row",
		},
		"two amounts": {
			adSpendFile("day,campaign,currency,spend,cost", "2026-03-01,Brand,USD,1,2"),
			"two columns of the file hold the same value: spend and cost. Rename or remove one",
		},
		"too many rows": {
			"day,campaign,currency,spend\n" + strings.Repeat("2026-03-01,Brand,USD,1\n", 50_001),
			"the file has more than 50000 rows: split it into smaller ones",
		},
	} {
		t.Run(name, func(t *testing.T) {
			form := siteapi.SiteAdSpendPreviewFileReq{Data: strings.NewReader(tc.file)}

			_, err := olga.SiteAdSpendPreviewFile(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			message := testhelper.SiteMessage(refused)
			assert.Equal(t, tc.message, message)
		})
	}
}

// A row with an ID and one with only the same name are one campaign, also between two files: the row takes the ID and
// keeps its place.
func TestSiteAdSpendLoadFileWithIDsReplacesTheRowsWithNames(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := adSpendLoadParams(eid(fixtures.AdnamesID))
	file := adSpendFile("day,campaign_id,campaign,currency,spend", "2026-03-01,17,Brand,USD,20", "2026-03-02,17,Brand,USD,21")
	form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}

	_, err := adam.SiteAdSpendLoadFile(t.Context(), form, params)

	require.NoError(t, err)
	rows := adSpendOf(t, env, fixtures.AdnamesID)
	lines := adSpendLines(rows)
	assert.Equal(t, []string{"2026-03-01 17/Brand 20 USD", "2026-03-02 17/Brand 21 USD"}, lines)
	ids := adSpendIDs(rows)
	assert.Equal(t, []int64{fixtures.AdSpendAdnamesFirstID, fixtures.AdSpendAdnamesSecondID}, ids)
}

func TestSiteAdSpendLoadFileWithANameReplacesTheRowWithTheID(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := adSpendLoadParams(eid(fixtures.AdfilesID))
	file := adSpendFile("day,campaign,currency,spend", "2026-03-02,Brand,USD,31")
	form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}

	_, err := adam.SiteAdSpendLoadFile(t.Context(), form, params)

	require.NoError(t, err)
	rows := adSpendOf(t, env, fixtures.AdfilesID)
	lines := adSpendLines(rows)
	assert.Equal(t, []string{"2026-03-01 17/Brand 10 USD", "2026-03-02 17/Brand 31 USD"}, lines, "a name of one campaign is that campaign")
	ids := adSpendIDs(rows)
	assert.Equal(t, []int64{fixtures.AdSpendAdfilesFirstID, fixtures.AdSpendAdfilesSecondID}, ids)
}

// A row by the name alone that is wrong elsewhere is still a row of the campaign held under that name.
func TestSiteAdSpendLoadFileMatchesAWrongRowByNameWithTheRowsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := adSpendLoadParams(eid(fixtures.AdfilesID))
	file := adSpendFile("day,campaign_id,campaign,currency,spend",
		"2026-03-01,17,Renamed,USD,20", "2026-03-01,,Brand,USD,five", "2026-03-03,17,Brand,USD,2")
	form := siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}

	loaded, err := adam.SiteAdSpendLoadFile(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteAdSpendWrongRow{
		{Line: 2, Reason: "another row has the same account, campaign and day: add up what they spent in one row"},
		{Line: 3, Reason: "spend: not a number written with the chosen decimal separator"},
	}, loaded.Wrong)
	rows := adSpendOf(t, env, fixtures.AdfilesID)
	lines := adSpendLines(rows)
	assert.Equal(t, []string{"2026-03-01 17/Brand 10 USD", "2026-03-02 17/Brand 11 USD", "2026-03-03 17/Brand 2 USD"}, lines)
	assert.Equal(t, new(int64(5)), rows[0].Clicks, "the row held is as it was")
}

// Of two rows of one campaign and day neither is kept, also when one gives only the name or is wrong in another cell.
func TestSiteAdSpendPreviewFileTakesNoRowOfARepeatedPair(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := adSpendPreviewParams(eid(fixtures.InitechID))
	for name, pair := range map[string][2]string{
		"with the ID and without": {"2026-03-01,17,Brand,USD,10", "2026-03-01,,Brand,USD,5"},
		"one with a wrong amount": {"2026-03-01,17,Brand,USD,10", "2026-03-01,17,Brand,USD,five"},
		"one of no such currency": {"2026-03-01,,Brand,USD,10", "2026-03-01,,Brand,ZZZ,5"},
	} {
		t.Run(name, func(t *testing.T) {
			file := adSpendFile("day,campaign_id,campaign,currency,spend", pair[0], pair[1], "2026-03-02,17,Brand,USD,1")
			form := siteapi.SiteAdSpendPreviewFileReq{Data: strings.NewReader(file)}

			preview, err := olga.SiteAdSpendPreviewFile(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), preview.RightRows)
			lines := lo.Map(preview.Wrong, func(w siteapi.SiteAdSpendWrongRow, _ int) int32 { return w.Line })
			assert.Equal(t, []int32{2, 3}, lines)
		})
	}
}

// The names that Google Ads and Meta Ads give the columns of their reports. "(All)" says that a figure is of every
// kind, and no currency: ALL is also the code of the Albanian lek.
func TestSiteAdSpendPreviewFileReadsTheHeadersOfAnAdPlatform(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := adSpendPreviewParams(eid(fixtures.InitechID))
	for name, tc := range map[string]struct {
		header, row string
		total       siteapi.SiteAdSpendTotal
		ignored     []string
	}{
		"Google Ads": {
			"Day,Customer ID,Campaign,Campaign ID,Currency code,Cost,Impr.,Clicks", "2026-03-01,123-456-7890,Brand,17,EUR,10.50,1200,5",
			siteapi.SiteAdSpendTotal{Currency: "EUR", Spend: "10.50"}, []string{},
		},
		"Meta Ads": {
			"Day,Campaign name,Amount spent (USD),Impressions,Clicks (all)", "2026-03-01,Brand,10.50,1200,5",
			siteapi.SiteAdSpendTotal{Currency: "USD", Spend: "10.50"}, []string{},
		},
		"a column of the currency goes first": {
			"Day,Campaign name,Currency,Amount spent (USD)", "2026-03-01,Brand,EUR,10.50",
			siteapi.SiteAdSpendTotal{Currency: "EUR", Spend: "10.50"}, []string{},
		},
		"a header of all": {
			"Day,Campaign,Currency,Cost,COST (ALL)", "2026-03-01,Brand,USD,10.50,12",
			siteapi.SiteAdSpendTotal{Currency: "USD", Spend: "10.50"}, []string{"COST (ALL)"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			form := siteapi.SiteAdSpendPreviewFileReq{Data: strings.NewReader(adSpendFile(tc.header, tc.row))}

			preview, err := olga.SiteAdSpendPreviewFile(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.SiteAdSpendTotal{tc.total}, preview.Totals)
			assert.Equal(t, tc.ignored, preview.IgnoredColumns)
		})
	}
}

// Reading a number takes the square of its length, so a cell of megabytes of digits would hold a processor for
// minutes: it is refused by its length.
func TestSiteAdSpendPreviewFileRefusesAnEndlessNumberAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := adSpendPreviewParams(eid(fixtures.InitechID))
	amount, digits := "1."+strings.Repeat("0", 64), strings.Repeat("0", 5_000_000)+"1"
	file := adSpendFile("day,campaign,currency,spend,clicks", "2026-03-01,Brand,USD,"+amount+",1", "2026-03-02,Brand,USD,1,"+digits, "2026-03-03,Brand,USD,1,1")
	form := siteapi.SiteAdSpendPreviewFileReq{Data: strings.NewReader(file)}

	preview, err := olga.SiteAdSpendPreviewFile(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), preview.RightRows)
	assert.Equal(t, int32(2), preview.WrongRows)
}

// brandHeldIn is a place that holds spend of the campaign Brand.
func brandHeldIn(origin siteapi.AdSpendOrigin, account siteapi.NilString) siteapi.SiteAdSpendElsewhere {
	return siteapi.SiteAdSpendElsewhere{Origin: origin, AccountID: account, Campaigns: []string{"Brand"}}
}

// Spend held by another origin, or by the same one under another account or none, is told before more of it is kept.
// The rows a file would replace are not.
func TestSiteAdSpendPreviewFileSaysWhereElseTheCampaignHasSpend(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := adSpendPreviewParams(eid(fixtures.AdplacesID))
	file := adSpendFile("day,account_id,campaign_id,campaign,currency,spend", "2026-03-01,act_1,17,Brand,USD,2", "2026-03-09,act_1,18,Search,USD,2")
	form := siteapi.SiteAdSpendPreviewFileReq{Data: strings.NewReader(file)}

	preview, err := adam.SiteAdSpendPreviewFile(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteAdSpendElsewhere{
		brandHeldIn(siteapi.AdSpendOriginFile, siteapi.NilString{Null: true}), brandHeldIn(siteapi.AdSpendOriginManual, siteapi.NilString{Null: true}),
	}, preview.Elsewhere)
}

func TestSiteAdSpendEntriesPreviewSaysWhereElseTheCampaignHasSpend(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.AdbookOwnerAdamEmail)
	params := siteapi.SiteAdSpendEntriesPreviewParams{WorkspaceID: eid(fixtures.AdplacesID)}
	form := fakeAdSpendEntryForm(gofakeit.New(1))
	form.CampaignName = "Brand"
	form.FirstDay, form.LastDay = adDay(2026, time.March, 1), adDay(2026, time.March, 1)

	preview, err := adam.SiteAdSpendEntriesPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteAdSpendElsewhere{
		brandHeldIn(siteapi.AdSpendOriginFile, siteapi.NilString{Null: true}), brandHeldIn(siteapi.AdSpendOriginFile, siteapi.NewNilString("act_1")),
	}, preview.Elsewhere)
}

func TestSiteAdSpendListIsNarrowed(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for name, tc := range map[string]struct {
		params siteapi.SiteAdSpendListParams
		want   int64
	}{
		"to an origin":       {siteapi.SiteAdSpendListParams{Origin: []siteapi.AdSpendOrigin{siteapi.AdSpendOriginFile}}, fixtures.AdSpendOfAFileID},
		"to a campaign ID":   {siteapi.SiteAdSpendListParams{Search: siteapi.NewOptString("2385")}, fixtures.AdSpendOfTheAPIID},
		"to a campaign name": {siteapi.SiteAdSpendListParams{Search: siteapi.NewOptString("brand")}, fixtures.AdSpendOfAFileID},
	} {
		t.Run(name, func(t *testing.T) {
			params := tc.params
			params.WorkspaceID = eid(fixtures.AcmeID)

			list, err := john.SiteAdSpendList(t.Context(), params)

			require.NoError(t, err)
			listed := lo.Map(list.Items, func(r siteapi.SiteAdSpendResource, _ int) siteapi.EntityID { return r.ID })
			assert.Equal(t, []siteapi.EntityID{eid(tc.want)}, listed)
		})
	}
}

func TestSiteAdSpendDeleteManyTakesTheRowsOfItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAdSpendDeleteManyParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteDeleteAdSpendInput{Ids: []siteapi.EntityID{
		eid(fixtures.AdSpendOfAFileID), eid(fixtures.AdSpendOfTheAPIID), eid(fixtures.AdSpendGlobexID),
	}}

	err := john.SiteAdSpendDeleteMany(t.Context(), form, params)

	require.NoError(t, err)
	left, err := env.Unscoped.AdSpend.Query().
		Where(entadspend.IDIn(fixtures.AdSpendOfAFileID, fixtures.AdSpendOfTheAPIID, fixtures.AdSpendGlobexID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.AdSpendGlobexID}, left, "another Workspace's row stays")
	audited := auditDiffs(env.AuditEntries(t, fixtures.AcmeID, auditaction.AdSpendDelete))
	assert.Equal(t, []map[string]any{{adspend.DiffDeleted: 2.0}}, audited)
}

func TestSiteAdSpendDeleteManyRefusesADayOfAnEntry(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAdSpendDeleteManyParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteDeleteAdSpendInput{Ids: []siteapi.EntityID{eid(fixtures.AdSpendOfAFileID), eid(fixtures.AdSpendLaunchFirstDayID)}}

	err := john.SiteAdSpendDeleteMany(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	left, err := env.Unscoped.AdSpend.Query().
		Where(entadspend.IDIn(fixtures.AdSpendOfAFileID, fixtures.AdSpendLaunchFirstDayID)).Order(entadspend.ByID()).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.AdSpendLaunchFirstDayID, fixtures.AdSpendOfAFileID}, left, "a refused delete deletes nothing")
}
