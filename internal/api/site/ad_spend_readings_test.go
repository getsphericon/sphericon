package site_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/adspendreading"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/predicate"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
)

// spendDriver reads the spend of the AdPlatform into Acme.
type spendDriver struct {
	*adDriver

	connection siteapi.EntityID
}

func newSpendDriver(t *testing.T) *spendDriver {
	t.Helper()
	return newSpendDriverAt(t, time.Now())
}

// newSpendDriverAt connects the platform at now, since its authorization lasts from then.
func newSpendDriverAt(t *testing.T, now time.Time) *spendDriver {
	t.Helper()
	d := newAdDriver(t)
	d.clock.Set(now)
	return &spendDriver{adDriver: d, connection: d.connect()}
}

// ago is the calendar day that many days before now, as the platform writes it.
func (d *spendDriver) ago(days int) string {
	return d.clock.Now().UTC().AddDate(0, 0, -days).Format(time.DateOnly)
}

// spent is a row of the platform in US dollars.
func spent(campaign, day, amount string) *v1.AdSpendRow {
	return &v1.AdSpendRow{
		CampaignId: campaign, CampaignName: "Campaign " + campaign, Day: day, Currency: "USD", Spend: amount,
		Clicks: new(int64(3)),
	}
}

func (d *spendDriver) params() siteapi.SiteAdSpendReadingsGetParams {
	return siteapi.SiteAdSpendReadingsGetParams{WorkspaceID: d.acme, ConnectionID: d.connection}
}

func (d *spendDriver) turnReadingOn() {
	d.t.Helper()
	// test writes: turning on is the operation under test
	_, err := d.owner.SiteAdSpendReadingsTurnOn(d.t.Context(), siteapi.SiteAdSpendReadingsTurnOnParams(d.params()))
	require.NoError(d.t, err)
}

func (d *spendDriver) turnReadingOff() {
	d.t.Helper()
	// test writes: turning off is the operation under test
	_, err := d.owner.SiteAdSpendReadingsTurnOff(d.t.Context(), siteapi.SiteAdSpendReadingsTurnOffParams(d.params()))
	require.NoError(d.t, err)
}

// settle chooses for the places that wait.
func (d *spendDriver) settle(choice siteapi.SiteAdSpendOverlapChoice) {
	d.t.Helper()
	require.NoError(d.t, d.choose(choice, d.shown()))
}

// shown are the places that a person who opens the page now is asked about.
func (d *spendDriver) shown() []siteapi.SiteAdSpendPlace {
	d.t.Helper()
	return lo.Map(d.reading().Overlap, func(e siteapi.SiteAdSpendElsewhere, _ int) siteapi.SiteAdSpendPlace {
		return siteapi.SiteAdSpendPlace{Origin: e.Origin, AccountID: siteapi.NilAdPlatformID{Value: siteapi.AdPlatformID(e.AccountID.Value), Null: e.AccountID.Null}}
	})
}

func (d *spendDriver) choose(choice siteapi.SiteAdSpendOverlapChoice, places []siteapi.SiteAdSpendPlace) error {
	d.t.Helper()
	// test writes: the choice is the operation under test
	_, err := d.owner.SiteAdSpendReadingsSettleOverlap(d.t.Context(), &siteapi.SiteSettleAdSpendOverlapInput{Places: places, Choice: choice},
		siteapi.SiteAdSpendReadingsSettleOverlapParams(d.params()))
	return err
}

// reading is the reading that is turned on.
func (d *spendDriver) reading() siteapi.SiteAdSpendReadingSettings {
	d.t.Helper()
	got, err := d.owner.SiteAdSpendReadingsGet(d.t.Context(), d.params())
	require.NoError(d.t, err)
	require.False(d.t, got.Reading.Null, "the reading is turned on")
	return got.Reading.Value
}

// read runs the pages queued, to the end of the period.
func (d *spendDriver) read() { d.env.PerformEnqueuedJobs(d.t, adspendreadings.ReadArgs{}) }

// after lets the time pass, and runs the sweep and the reads it queues.
func (d *spendDriver) after(wait time.Duration) {
	d.t.Helper()
	d.clock.Advance(wait)
	d.env.EnqueueJob(d.t, jobs.SweepAdSpendReadingsArgs{})
	d.env.PerformEnqueuedJobs(d.t, jobs.SweepAdSpendReadingsArgs{}, adspendreadings.ReadArgs{})
}

// own is the reading of the Connection, beside the fixtures' ones.
func (d *spendDriver) own() predicate.AdSpendReading {
	return adspendreading.ConnectionID(resources.EntityKey(d.connection))
}

// page reads one page as its job does, outside the test's job transaction, which would hold the queued job's row
// against a change made during the call.
func (d *spendDriver) page(ctx context.Context) error {
	d.t.Helper()
	scoped := d.env.DB.Scoped(fixtures.AcmeID)
	row, err := scoped.AdSpendReading().Query().Where(d.own()).Only(ctx)
	require.NoError(d.t, err)
	ctx = providerexecutor.InWorkers(ctx, jobkind.QueueStreamReads, jobs.Queues()[jobkind.QueueStreamReads].MaxWorkers)
	// test writes: the job is the operation under test
	return testhelper.Module[*adspendreadings.Module](d.env).Read(ctx, scoped, row.ID).Err
}

// kept are the rows of the origins as "day campaign amount", the latest day first.
func (d *spendDriver) kept(origins ...siteapi.AdSpendOrigin) []string {
	d.t.Helper()
	list, err := d.owner.SiteAdSpendList(d.t.Context(), siteapi.SiteAdSpendListParams{WorkspaceID: d.acme, Origin: origins, PageSize: siteapi.NewOptInt32(100)})
	require.NoError(d.t, err)
	return lo.Map(list.Items, func(r siteapi.SiteAdSpendResource, _ int) string {
		return fmt.Sprintf("%s %s %s", r.Day.Format(time.DateOnly), r.CampaignName.Or("-"), r.Spend)
	})
}

func (d *spendDriver) brought() []string { return d.kept(siteapi.AdSpendOriginConnection) }

// enter gives spend of the campaign by hand, for one day.
func (d *spendDriver) enter(campaign, first, last string) {
	d.t.Helper()
	entry := spendEntry(d.t, "Campaign "+campaign, first, last, "10")
	entry.CampaignID = siteapi.AdPlatformID(campaign)
	// test writes: an entry of the days of now, which no fixture row can have
	_, err := d.owner.SiteAdSpendEntriesCreate(d.t.Context(), entry, siteapi.SiteAdSpendEntriesCreateParams{WorkspaceID: d.acme})
	require.NoError(d.t, err)
}

// send gives spend of the campaign through the external API, for no ad account, as a script does.
func (d *spendDriver) send(campaign, on string) {
	d.t.Helper()
	at, err := time.Parse(time.DateOnly, on)
	require.NoError(d.t, err)
	// test writes: rows of the days of now, which no fixture row can have
	got, err := testhelper.Module[*adspend.Module](d.env).UpsertBatch(d.t.Context(), d.env.DB.Scoped(fixtures.AcmeID), []adspend.Row{
		{CampaignID: campaign, CampaignName: "Campaign " + campaign, Day: at, Currency: "USD", Spend: "7"},
	})
	require.NoError(d.t, err)
	require.NoError(d.t, got.Items[0].Err)
}

// load gives spend of the campaign by a file, which names it alone, for the ad account, empty for none.
func (d *spendDriver) load(account, campaign, on string) {
	d.t.Helper()
	file := "day,account_id,campaign,currency,spend\n" + strings.Join([]string{on, account, "Campaign " + campaign, "USD", "6"}, ",") + "\n"
	// test writes: rows of the days of now, which no fixture row can have
	got, err := d.owner.SiteAdSpendLoadFile(d.t.Context(), siteapi.SiteAdSpendLoadFileReq{Data: strings.NewReader(file)}, siteapi.SiteAdSpendLoadFileParams{
		WorkspaceID: d.acme, DateFormat: siteapi.ContactImportDateFormatYyyyMinusMmMinusDd,
		DecimalSeparator: siteapi.ContactImportDecimalSeparatorPoint,
	})
	require.NoError(d.t, err)
	require.Empty(d.t, got.Wrong)
}

// since are the rows of the origin from the day on, without those of the fixtures.
func (d *spendDriver) since(day string, origin siteapi.AdSpendOrigin) []string {
	d.t.Helper()
	return lo.Filter(d.kept(origin), func(line string, _ int) bool { return line >= day })
}

// waitsFor are the places the reading asks about, as "origin account", and none while it asks about nothing.
func (d *spendDriver) waitsFor() []string {
	d.t.Helper()
	return lo.Map(d.reading().Overlap, func(e siteapi.SiteAdSpendElsewhere, _ int) string {
		return string(e.Origin) + " " + e.AccountID.Or("-")
	})
}

// attention are the kinds that Needs attention tells of the Connection.
func (d *spendDriver) attention() []siteapi.AttentionKind {
	d.t.Helper()
	items := lo.Filter(attentionOf(d.t, d.owner, d.acme), func(i siteapi.SiteAttentionItem, _ int) bool {
		return i.Kind == siteapi.AttentionKindAdSpendReadingFailing || i.Kind == siteapi.AttentionKindAdSpendOverlap
	})
	return lo.Map(items, func(i siteapi.SiteAttentionItem, _ int) siteapi.AttentionKind { return i.Kind })
}

func (d *spendDriver) troubles() []siteapi.ConnectionTrouble {
	d.t.Helper()
	got, err := d.owner.SiteConnectionsGet(d.t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: d.acme, ConnectionID: d.connection})
	require.NoError(d.t, err)
	return got.Troubles
}

// walkAdSpendReading drives every audited change of the reading of ad spend of Acme.
func walkAdSpendReading(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client, spend *integrationstest.AdPlatform) {
	t.Helper()
	d := &spendDriver{adDriver: &adDriver{t: t, env: env, clock: testhelper.NewClock(time.Now()), owner: owner, acme: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}}
	list, err := owner.SiteConnectionsList(t.Context(), siteapi.SiteConnectionsListParams{WorkspaceID: d.acme})
	require.NoError(t, err)
	platform, found := lo.Find(list, func(c siteapi.ConnectionResource) bool { return c.ProviderID == integrationstest.AdPlatformID })
	require.True(t, found, "walkAdAudience connected the platform")
	d.connection = platform.ID
	d.enter("1", d.ago(5), d.ago(5))
	spend.SetSpend(spent("1", d.ago(5), "8"))
	d.turnReadingOn()
	d.read()
	d.settle(siteapi.SiteAdSpendOverlapChoiceAdd)
	d.turnReadingOff()
}

// Criterion: a figure the platform corrected within 30 days is corrected here after the next read.
func TestAdSpendOfAConnectionFollowsTheCorrectionsOfThePlatform(t *testing.T) {
	d := newSpendDriver(t)
	old, recent := d.ago(80), d.ago(10)
	d.platform.SetSpend(spent("1", old, "5"), spent("1", recent, "7.25"))
	d.turnReadingOn()
	d.read()
	require.Equal(t, []string{recent + " Campaign 1 7.25", old + " Campaign 1 5.00"}, d.brought())
	assert.Equal(t, siteapi.SiteAdSpendReadingStateFollowing, d.reading().State)

	d.platform.SetSpend(spent("1", old, "50"), spent("1", recent, "6.5"))
	d.after(25 * time.Hour)

	assert.Equal(t, []string{recent + " Campaign 1 6.50", old + " Campaign 1 5.00"}, d.brought(),
		"the last 30 days are read anew, and the history is not")
}

// Criterion: a campaign and day the platform no longer reports becomes zero, once the whole period was read.
func TestAdSpendNoLongerReportedBecomesZeroAfterTheWholePeriod(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(5)
	// Two pages: 1, 2, 3 and then 4, 5.
	d.platform.SetSpend(spent("1", day, "1"), spent("2", day, "2"), spent("3", day, "3"), spent("4", day, "4"), spent("5", day, "5"))
	d.turnReadingOn()
	d.read()
	whole := d.brought()
	require.ElementsMatch(t, []string{
		day + " Campaign 1 1.00", day + " Campaign 2 2.00", day + " Campaign 3 3.00", day + " Campaign 4 4.00", day + " Campaign 5 5.00",
	}, whole)

	d.platform.SetSpend(spent("2", day, "2"), spent("3", day, "3"), spent("4", day, "4"), spent("5", day, "5"))
	d.clock.Advance(25 * time.Hour)
	require.NoError(t, d.page(t.Context()))
	assert.ElementsMatch(t, whole, d.brought(), "a period read half says nothing of the campaigns not on its pages")

	require.NoError(t, d.page(t.Context()))
	assert.ElementsMatch(t, []string{
		day + " Campaign 1 0.00", day + " Campaign 2 2.00", day + " Campaign 3 3.00", day + " Campaign 4 4.00", day + " Campaign 5 5.00",
	}, d.brought())
}

// The first read takes the history the platform declares, and the later ones 30 days, with room at both ends for the
// ad account's own time zone. After days without a read the days its figures may have changed since are read too.
func TestAdSpendReadsTheHistoryThenTheLastDays(t *testing.T) {
	d := newSpendDriverAt(t, time.Date(2027, time.March, 10, 9, 30, 0, 0, time.UTC))
	d.turnReadingOn()
	d.read()
	d.after(24 * time.Hour)
	d.after(10 * 24 * time.Hour)

	assert.Equal(t, []string{"2026-12-11 2027-03-10", "2027-02-09 2027-03-11", "2027-02-10 2027-03-21"}, d.platform.periods)
}

// Each reading has the time of day it was turned on at, so the Workspaces do not all read at one hour.
func TestAdSpendIsReadOnceADayAtTheReadingsOwnHour(t *testing.T) {
	d := newSpendDriver(t)
	d.turnReadingOn()
	turnedOn := d.clock.Now()
	d.read()
	history := slices.Clone(d.platform.periods)
	assert.WithinDuration(t, turnedOn.Add(24*time.Hour), time.Time(d.reading().NextReadAt.Value), time.Minute)

	d.after(12 * time.Hour)
	assert.Equal(t, history, d.platform.periods, "nothing is due before")

	d.after(15 * time.Hour)
	assert.WithinDuration(t, turnedOn.Add(48*time.Hour), time.Time(d.reading().NextReadAt.Value), time.Minute, "a late read moves no hour")
}

// Criterion: a failure is shown on the Connection and in Needs attention, and what was loaded stays. The audiences of
// the Connection go on, and the check names the right its account lacks.
func TestAnAccountThatMayNotReadReportsKeepsItsAudiences(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(3)
	d.platform.SetSpend(spent("1", day, "1"))
	_, err := d.turnOn(int64(fixtures.SegmentActiveID), d.connection)
	require.NoError(t, err)
	d.work()
	d.turnReadingOn()
	d.read()
	require.Empty(t, d.attention())

	d.platform.RefuseSpend(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED})
	d.after(25 * time.Hour)

	assert.Equal(t, siteapi.NewNilSyncRunErrorCode(siteapi.SyncRunErrorCodePermissionDenied), d.reading().Error)
	assert.Equal(t, []siteapi.AttentionKind{siteapi.AttentionKindAdSpendReadingFailing}, d.attention(), "a person has to act, so it is told at once")
	assert.Equal(t, []siteapi.ConnectionTrouble{siteapi.ConnectionTroubleAdSpend}, d.troubles())
	assert.Equal(t, []string{day + " Campaign 1 1.00"}, d.brought())
	runs, err := d.owner.SiteAdSpendReadingsListSyncRuns(t.Context(), siteapi.SiteAdSpendReadingsListSyncRunsParams{WorkspaceID: d.acme, ConnectionID: d.connection})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.SyncRunState{siteapi.SyncRunStateFailed, siteapi.SyncRunStateSucceeded},
		lo.Map(runs.Items, func(r siteapi.SyncRun, _ int) siteapi.SyncRunState { return r.RunState }))

	assert.Equal(t, siteapi.SiteAdAudienceStateReady, d.only(int64(fixtures.SegmentActiveID)).State)
	sent := slices.Clone(d.platform.taken)
	require.NotEmpty(t, sent)
	d.sweep(time.Hour)
	assert.Equal(t, slices.Concat(sent, sent), d.platform.taken, "the same list is sent again when due")
	catalog, err := d.owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: d.acme})
	require.NoError(t, err)
	entry, _ := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool { return e.ProviderID == integrationstest.AdPlatformID })
	assert.Equal(t, integrationstest.AdPlatformSpendPermission, entry.AdSpend.Value.Permission)
	// test writes: the check of the account is the operation under test
	report, err := d.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: d.acme, ConnectionID: d.connection})
	require.NoError(t, err)
	assert.Contains(t, report.Permissions, siteapi.ConnectionPermissionCheck{Permission: "adSpendRead", Availability: siteapi.ConnectionCheckStateUnavailable})

	// A platform that lets it read again ends all of that.
	d.platform.RefuseSpend(nil)
	d.after(25 * time.Hour)
	assert.True(t, d.reading().Error.Null)
	assert.Empty(t, d.attention())
	assert.Empty(t, d.troubles())
}

// A platform that is away is asked less and less often, and told of after three hours.
func TestAdSpendOfAPlatformThatIsAwayIsTriedLessAndLessOften(t *testing.T) {
	d := newSpendDriver(t)
	d.platform.RefuseSpend(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE})
	d.turnReadingOn()
	d.read()
	assert.WithinDuration(t, d.clock.Now().Add(5*time.Minute), time.Time(d.reading().NextReadAt.Value), time.Minute)
	assert.Empty(t, d.attention(), "it may pass by itself")

	d.after(6 * time.Minute)
	assert.WithinDuration(t, d.clock.Now().Add(10*time.Minute), time.Time(d.reading().NextReadAt.Value), time.Minute)

	d.after(4 * time.Hour)
	assert.Equal(t, []siteapi.AttentionKind{siteapi.AttentionKindAdSpendReadingFailing}, d.attention())
}

// A page with a row in a currency the app does not know is not kept, not even in part.
func TestAPageOfAdSpendInAnUnknownCurrencyIsNotKept(t *testing.T) {
	d := newSpendDriver(t)
	unknown := spent("2", d.ago(3), "2")
	unknown.Currency = "ZZZ"
	d.platform.SetSpend(spent("1", d.ago(3), "1"), unknown)
	d.turnReadingOn()
	d.read()

	assert.Equal(t, siteapi.NewNilSyncRunErrorCode(siteapi.SyncRunErrorCodeRecordsRejected), d.reading().Error)
	assert.Empty(t, d.brought())
}

// The limit of a platform is no failure: it is left alone for as long as it asks.
func TestAdSpendWaitsAsLongAsThePlatformAsks(t *testing.T) {
	d := newSpendDriver(t)
	d.platform.RefuseSpend(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(3 * time.Hour)})
	d.turnReadingOn()
	d.read()

	reading := d.reading()
	assert.True(t, reading.Error.Null)
	assert.WithinDuration(t, d.clock.Now().Add(3*time.Hour), time.Time(reading.NextReadAt.Value), time.Minute)
}

// A platform that asks to wait again and again is told of like one that is away, once no period was read whole for
// three days.
func TestAdSpendPutOffForDaysIsTold(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(3)
	d.platform.SetSpend(spent("1", day, "1"))
	d.turnReadingOn()
	d.read()
	d.platform.RefuseSpend(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(3 * time.Hour)})

	d.after(2 * 24 * time.Hour)
	require.True(t, d.reading().Error.Null, "a limit counted by the day is no failure")
	require.Empty(t, d.attention())

	d.after(25 * time.Hour)
	reading := d.reading()
	assert.Equal(t, siteapi.NewNilSyncRunErrorCode(siteapi.SyncRunErrorCodeServiceUnavailable), reading.Error)
	assert.WithinDuration(t, d.clock.Now().Add(3*time.Hour), time.Time(reading.NextReadAt.Value), time.Minute, "it is still left alone for as long as it asks")
	assert.Equal(t, []siteapi.AttentionKind{siteapi.AttentionKindAdSpendReadingFailing}, d.attention())
	assert.Equal(t, []siteapi.ConnectionTrouble{siteapi.ConnectionTroubleAdSpend}, d.troubles())
	assert.Equal(t, []string{day + " Campaign 1 1.00"}, d.brought())

	d.platform.RefuseSpend(nil)
	d.after(4 * time.Hour)
	assert.True(t, d.reading().Error.Null)
	assert.Empty(t, d.attention())
}

// Criterion: the same as below, of spend given by a file, which names its campaigns and no ids.
func TestAdSpendGivenByAFileWaitsForAChoice(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(5)
	d.load("", "1", day)
	d.load("", "9", day)
	d.platform.SetSpend(spent("1", day, "8"))
	d.turnReadingOn()
	d.read()
	require.Equal(t, []string{"file -"}, d.waitsFor())
	require.Empty(t, d.brought())
	require.Equal(t, []siteapi.AttentionKind{siteapi.AttentionKindAdSpendOverlap}, d.attention())
	replaced := d.env.Unscoped.AdSpend.Query().Where(entadspend.CampaignName("Campaign 1")).OnlyIDX(t.Context())

	d.settle(siteapi.SiteAdSpendOverlapChoiceReplace)
	d.read()

	assert.Equal(t, []string{day + " Campaign 1 8.00"}, d.brought())
	removed := d.env.Unscoped.AnalyticsRemoval.Query().Where(analyticsremoval.KindEQ(analyticsremovalkind.AdSpend)).OnlyX(t.Context())
	assert.Equal(t, replaced, *removed.SubjectID, "a Warehouse feed takes the row away")
	assert.Equal(t, []string{day + " Campaign 9 6.00"}, d.since(day, siteapi.AdSpendOriginFile), "only the campaign that the account has is replaced")
}

// A script that sends its rows each day is asked about once: what was chosen for its place holds for the daily reads.
func TestAChoiceAboutAdSpendHoldsForWhatIsGivenThereLater(t *testing.T) {
	for choice, sent := range map[siteapi.SiteAdSpendOverlapChoice]func(first, second string) []string{
		siteapi.SiteAdSpendOverlapChoiceReplace: func(string, string) []string { return []string{} },
		siteapi.SiteAdSpendOverlapChoiceAdd: func(first, second string) []string {
			return []string{second + " Campaign 1 7.00", first + " Campaign 1 7.00"}
		},
	} {
		t.Run(string(choice), func(t *testing.T) {
			d := newSpendDriver(t)
			first := d.ago(2)
			d.send("1", first)
			d.platform.SetSpend(spent("1", first, "8"))
			d.turnReadingOn()
			d.read()
			require.Equal(t, []string{"api -"}, d.waitsFor())
			d.settle(choice)
			d.read()

			second := d.ago(0)
			d.send("1", second)
			d.platform.SetSpend(spent("1", first, "8"), spent("1", second, "9"))
			d.after(25 * time.Hour)

			assert.Equal(t, siteapi.SiteAdSpendReadingStateFollowing, d.reading().State)
			assert.Equal(t, []string{second + " Campaign 1 9.00", first + " Campaign 1 8.00"}, d.brought())
			assert.Equal(t, sent(first, second), d.since(first, siteapi.AdSpendOriginAPI))
		})
	}
}

// A campaign that starts after an entry was made for it is met by a daily read, which asks as the first one does.
func TestADailyReadThatMeetsAnEntryWaitsForAChoice(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(0)
	d.turnReadingOn()
	d.read()
	d.enter("1", day, day)
	d.platform.SetSpend(spent("1", day, "8"))

	d.after(25 * time.Hour)

	require.Equal(t, []string{"manual -"}, d.waitsFor())
	assert.Empty(t, d.brought(), "nothing is counted twice before the choice")
	assert.Equal(t, []siteapi.AttentionKind{siteapi.AttentionKindAdSpendOverlap}, d.attention())
	d.settle(siteapi.SiteAdSpendOverlapChoiceReplace)
	d.read()
	assert.Equal(t, []string{day + " Campaign 1 8.00"}, d.brought())
	assert.Empty(t, d.since(day, siteapi.AdSpendOriginManual))
}

// A choice says nothing of a place the person was not shown: a campaign of the same name in another account, which may
// be another platform's, is asked about first, and is not deleted by what was chosen before.
func TestAdSpendOfAnotherPlaceIsNotReplacedUnseen(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(2)
	d.load("", "1", day)
	d.platform.SetSpend(spent("1", day, "8"))
	d.turnReadingOn()
	d.read()
	d.settle(siteapi.SiteAdSpendOverlapChoiceReplace)
	d.read()
	require.Empty(t, d.since(day, siteapi.AdSpendOriginFile))

	d.load("act-2", "1", day)
	d.after(25 * time.Hour)

	require.Equal(t, []string{"file act-2"}, d.waitsFor())
	of2 := []string{day + " Campaign 1 6.00"}
	assert.Equal(t, of2, d.since(day, siteapi.AdSpendOriginFile))
	d.settle(siteapi.SiteAdSpendOverlapChoiceAdd)
	d.read()
	d.load("", "1", day)
	d.after(25 * time.Hour)
	assert.Empty(t, d.waitsFor())
	assert.Equal(t, of2, d.since(day, siteapi.AdSpendOriginFile), "each place goes by its own choice")
}

// While a person looks at a place, another may settle it, and the read goes on to the next. The choice of the first is
// for what they saw, so it is refused, and deletes nothing of the place they did not see.
func TestAChoiceForPlacesThatNoLongerWaitIsRefused(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(5)
	d.send("1", day)
	d.load("", "4", day)
	// Two pages: 1, 2, 3 and then 4.
	d.platform.SetSpend(spent("1", day, "1"), spent("2", day, "2"), spent("3", day, "3"), spent("4", day, "4"))
	d.turnReadingOn()
	d.read()
	shown := d.shown()
	require.Equal(t, []string{"api -"}, d.waitsFor())
	d.settle(siteapi.SiteAdSpendOverlapChoiceAdd)
	d.read()
	require.Equal(t, []string{"file -"}, d.waitsFor())

	testhelper.SiteRefusal(t, d.choose(siteapi.SiteAdSpendOverlapChoiceReplace, shown), http.StatusConflict)
	d.read()

	assert.Equal(t, []string{"file -"}, d.waitsFor(), "it waits as before")
	assert.Equal(t, []string{day + " Campaign 4 6.00"}, d.since(day, siteapi.AdSpendOriginFile))
	assert.Equal(t, []string{day + " Campaign 1 7.00"}, d.since(day, siteapi.AdSpendOriginAPI))
}

// Criterion: the person is told before spend given by hand is counted twice, and can remove the older rows.
func TestAdSpendGivenBeforeWaitsForAChoice(t *testing.T) {
	for _, tc := range []struct {
		choice siteapi.SiteAdSpendOverlapChoice
		manual func(d *spendDriver) []string
	}{
		{siteapi.SiteAdSpendOverlapChoiceReplace, func(*spendDriver) []string { return []string{} }},
		{siteapi.SiteAdSpendOverlapChoiceAdd, func(d *spendDriver) []string {
			return []string{d.ago(4) + " Campaign 1 5.00", d.ago(5) + " Campaign 1 5.00"}
		}},
	} {
		t.Run(string(tc.choice), func(t *testing.T) {
			d := newSpendDriver(t)
			d.enter("1", d.ago(5), d.ago(4))
			d.enter("9", d.ago(5), d.ago(5))
			d.platform.SetSpend(spent("1", d.ago(5), "8"), spent("2", d.ago(5), "2"))
			other := d.ago(5) + " Campaign 9 10.00"
			recent := func() []string {
				return lo.Filter(d.kept(siteapi.AdSpendOriginManual), func(line string, _ int) bool { return line >= d.ago(60) && line != other })
			}
			d.turnReadingOn()
			d.read()

			reading := d.reading()
			assert.Equal(t, siteapi.SiteAdSpendReadingStateOverlap, reading.State)
			assert.Equal(t, []siteapi.SiteAdSpendElsewhere{{
				Origin: siteapi.AdSpendOriginManual, AccountID: siteapi.NilString{Null: true}, Campaigns: []string{"Campaign 1"},
			}}, reading.Overlap)
			assert.Empty(t, d.brought(), "nothing is counted twice before the choice")
			assert.Equal(t, []siteapi.AttentionKind{siteapi.AttentionKindAdSpendOverlap}, d.attention())
			d.after(25 * time.Hour)
			require.Empty(t, d.brought(), "nor does time choose")
			d.clock.Advance(-25 * time.Hour)

			d.settle(tc.choice)
			d.read()

			assert.ElementsMatch(t, []string{d.ago(5) + " Campaign 1 8.00", d.ago(5) + " Campaign 2 2.00"}, d.brought())
			assert.ElementsMatch(t, tc.manual(d), recent())
			assert.Contains(t, d.kept(siteapi.AdSpendOriginManual), other, "an entry of another campaign stays")
			assert.Empty(t, d.attention())
		})
	}
}

// An entry by hand goes whole with its first day that is replaced, so a reading turned off halfway leaves no entry
// that tells of days it has not.
func TestAdSpendReplacedHalfwayLeavesNoPartOfAnEntry(t *testing.T) {
	d := newSpendDriver(t)
	d.enter("1", d.ago(5), d.ago(3))
	own := func() []string {
		return lo.Filter(d.kept(siteapi.AdSpendOriginManual), func(line string, _ int) bool { return line >= d.ago(5) })
	}
	require.NotEmpty(t, own())
	// Two pages: the three campaigns of the first day, and then the rest.
	d.platform.SetSpend(spent("1", d.ago(5), "1"), spent("2", d.ago(5), "2"), spent("3", d.ago(5), "3"), spent("1", d.ago(4), "4"))
	d.turnReadingOn()
	require.NoError(t, d.page(t.Context()))
	d.settle(siteapi.SiteAdSpendOverlapChoiceReplace)

	require.NoError(t, d.page(t.Context()))
	d.turnReadingOff()

	assert.Empty(t, own())
}

// An account authorized again has its reading go on at once, and not at the try of the next day.
func TestAdSpendGoesOnOnceTheConnectionIsAuthorizedAgain(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(3)
	d.platform.SetSpend(spent("1", day, "1"))
	d.platform.RefuseSpend(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED})
	d.turnReadingOn()
	d.read()
	require.Equal(t, siteapi.NewNilSyncRunErrorCode(siteapi.SyncRunErrorCodePermissionDenied), d.reading().Error)
	d.platform.RefuseSpend(nil)

	_, err := d.authorize(d.owner, d.acme, "fixture-code", siteapi.NewOptEntityID(d.connection))
	require.NoError(t, err)
	d.env.PerformEnqueuedJobs(t, connections.AuthorizedArgs{}, adspendreadings.ReadArgs{})

	assert.True(t, d.reading().Error.Null)
	assert.Equal(t, []string{day + " Campaign 1 1.00"}, d.brought())
}

// What a person does while a page is on its way decides: the page is dropped, and what was read before stays.
func TestAPageOfAdSpendIsDroppedByWhatHappenedMeanwhile(t *testing.T) {
	path := func(d *spendDriver) siteapi.SiteConnectionsPauseParams {
		return siteapi.SiteConnectionsPauseParams{WorkspaceID: d.acme, ConnectionID: d.connection}
	}
	for name, meanwhile := range map[string]func(d *spendDriver){
		"paused": func(d *spendDriver) {
			_, err := d.owner.SiteConnectionsPause(d.t.Context(), path(d))
			require.NoError(d.t, err)
		},
		"deleted": func(d *spendDriver) {
			require.NoError(d.t, d.owner.SiteConnectionsDelete(d.t.Context(), siteapi.SiteConnectionsDeleteParams(path(d))))
		},
		"turned off": func(d *spendDriver) { d.turnReadingOff() },
		"read by another worker": func(d *spendDriver) {
			require.NoError(d.t, d.page(d.t.Context()))
			// The other one brought the figure of its moment, and this one must not write its own over it.
			d.platform.SetSpend()
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newSpendDriver(t)
			day := d.ago(3)
			d.platform.SetSpend(spent("1", day, "1"))
			d.turnReadingOn()
			d.read()
			d.clock.Advance(25 * time.Hour)
			want := []string{day + " Campaign 1 1.00"}
			d.platform.SetSpend(spent("1", day, "2"))
			d.platform.duringRead = func() {
				if name == "read by another worker" {
					d.platform.SetSpend(spent("1", day, "3"))
					want = []string{day + " Campaign 1 3.00"}
				}
				meanwhile(d)
			}

			require.NoError(t, d.page(t.Context()))

			assert.Equal(t, want, d.brought())
		})
	}
}

// A new Connection to the same ad account goes on with the rows of the one that was deleted, and adds nothing to them.
func TestAdSpendOfAnAccountConnectedAgainIsNotCountedTwice(t *testing.T) {
	d := newSpendDriver(t)
	day := d.ago(3)
	d.platform.SetSpend(spent("1", day, "1"))
	d.turnReadingOn()
	d.read()
	require.NoError(t, d.owner.SiteConnectionsDelete(t.Context(), siteapi.SiteConnectionsDeleteParams{WorkspaceID: d.acme, ConnectionID: d.connection}))
	require.Equal(t, []string{day + " Campaign 1 1.00"}, d.brought())

	d.connection = d.connect()
	d.platform.SetSpend(spent("1", day, "4"))
	d.turnReadingOn()
	d.read()

	assert.Equal(t, []string{day + " Campaign 1 4.00"}, d.brought())
}

// Credentials of another ad account end what was read of the first: its rows stay, and the history of the new one is
// read from its start.
func TestAdSpendOfAnotherAccountIsReadFromItsStart(t *testing.T) {
	d := newSpendDriver(t)
	d.turnReadingOn()
	d.read()
	// test writes: no Provider of the harness both tells spend and lets its account be changed, so the row says that
	// the history read was of another one
	require.NoError(t, d.env.DB.Scoped(fixtures.AcmeID).AdSpendReading().Update().Where(d.own()).SetAccountID("another-advertiser").Exec(t.Context()))
	old := d.ago(80)
	d.platform.SetSpend(spent("1", old, "5"))

	d.after(25 * time.Hour)

	assert.Equal(t, []string{old + " Campaign 1 5.00"}, d.brought())
}

func TestAdSpendReadingIsTurnedOnOnceAndByWhoMayManageSpend(t *testing.T) {
	d := newSpendDriver(t)
	ctx := t.Context()
	member := d.env.SiteActor(t, fixtures.MemberMaryEmail)
	got, err := member.SiteAdSpendReadingsGet(ctx, d.params())
	require.NoError(t, err)
	assert.True(t, got.Reading.Null, "it is off until a Member turns it on")
	_, err = member.SiteAdSpendReadingsTurnOn(ctx, siteapi.SiteAdSpendReadingsTurnOnParams(d.params()))
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	d.turnReadingOn()
	_, err = d.owner.SiteAdSpendReadingsTurnOn(ctx, siteapi.SiteAdSpendReadingsTurnOnParams(d.params()))
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	_, err = d.owner.SiteAdSpendReadingsSettleOverlap(ctx, &siteapi.SiteSettleAdSpendOverlapInput{
		Places: []siteapi.SiteAdSpendPlace{{Origin: siteapi.AdSpendOriginManual, AccountID: siteapi.NilAdPlatformID{Null: true}}}, Choice: siteapi.SiteAdSpendOverlapChoiceReplace,
	},
		siteapi.SiteAdSpendReadingsSettleOverlapParams(d.params()))
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// A Provider that tells no ad spend has none to read.
	shop := siteapi.SiteAdSpendReadingsTurnOnParams{WorkspaceID: d.acme, ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeShopifyID)}
	_, err = d.owner.SiteAdSpendReadingsTurnOn(ctx, shop)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	// Another Workspace's Connection is not found.
	foreign := siteapi.SiteAdSpendReadingsGetParams{WorkspaceID: d.acme, ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionGlobexVonageID)}
	_, err = d.owner.SiteAdSpendReadingsGet(ctx, foreign)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
