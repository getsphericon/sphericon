package site_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/adspendentry"
	"github.com/getsphericon/sphericon/ent/adspendreading"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/connectionsyncrun"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendoverlap"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// Each test starts from one reading of Adspend (fixtures/ad_spend_readings.yml) and asks for one thing, or runs the
// job of one page. Days are written as the fixtures have them: -5 is five days before they were loaded.

// readSpend runs the job of one page of the reading.
func (e *reachEnv) readSpend(ctx context.Context, readingID int64) jobrun.Outcome {
	ctx = providerexecutor.InWorkers(ctx, jobkind.QueueStreamReads, jobs.Queues()[jobkind.QueueStreamReads].MaxWorkers)
	// test writes: the job is the operation under test
	return testhelper.Module[*adspendreadings.Module](e.TestEnv).Read(ctx, scoped.New(e.DB, fixtures.AdspendID), readingID)
}

// day is the calendar day of the fixtures that far from the one they were loaded on, as the platform writes it.
func (e *reachEnv) day(offset int) string {
	return e.FixturesNow().UTC().AddDate(0, 0, offset).Format(time.DateOnly)
}

// spent is what the platform tells of a campaign, in US dollars.
func (e *reachEnv) spent(campaign string, offset int, amount string) *v1.AdSpendRow {
	return &v1.AdSpendRow{
		CampaignId: campaign, CampaignName: "Campaign " + campaign, Day: e.day(offset), Currency: "USD", Spend: amount,
		Clicks: new(int64(3)),
	}
}

// spentAs is what the platform tells of a campaign of that name two days before, 8 dollars.
func (e *reachEnv) spentAs(campaign, name string, offset int) *v1.AdSpendRow {
	row := e.spent(campaign, offset, "8")
	row.CampaignName = name
	return row
}

// spendReading is the stored reading.
func (e *reachEnv) spendReading(t *testing.T, id int64) *ent.AdSpendReading {
	t.Helper()
	row, err := e.Unscoped.AdSpendReading.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// spendRows are the stored rows of Adspend as "day name amount", the oldest first.
func (e *reachEnv) spendRows(t *testing.T, where ...predicate.AdSpend) []string {
	t.Helper()
	rows, err := scoped.New(e.DB, fixtures.AdspendID).AdSpend().Query().Where(where...).
		Order(ent.Asc(entadspend.FieldDay, entadspend.FieldCampaignName)).All(t.Context())
	require.NoError(t, err)
	today, err := time.Parse(time.DateOnly, e.day(0))
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.AdSpend, _ int) string {
		return fmt.Sprintf("%d %s %s", int(r.Day.Sub(today).Hours()/24), r.CampaignName, r.Spend.StringFixed(2))
	})
}

// broughtBy are the rows that the Connection's readings brought.
func (e *reachEnv) broughtBy(t *testing.T, connectionID int64) []string {
	t.Helper()
	return e.spendRows(t, entadspend.ConnectionID(connectionID))
}

// spendRuns are the reads recorded of the Connection as "state error", the oldest first.
func (e *reachEnv) spendRuns(t *testing.T, connectionID int64) []string {
	t.Helper()
	rows, err := e.Unscoped.ConnectionSyncRun.Query().
		Where(connectionsyncrun.ConnectionID(connectionID), connectionsyncrun.KindEQ(syncrun.AdSpend)).
		Order(ent.Asc(connectionsyncrun.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.ConnectionSyncRun, _ int) string {
		return string(r.RunState) + " " + string(lo.FromPtr(r.ErrorCode))
	})
}

// readsQueued are the readings that a page is queued for.
func (e *reachEnv) readsQueued(t *testing.T) []int64 {
	t.Helper()
	return lo.Map(e.JobRowsOf(t, adspendreadings.ReadArgs{}.Kind()), func(row *rivertype.JobRow, _ int) int64 {
		var args adspendreadings.ReadArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		return args.ReadingID
	})
}

func adspendReadingParams(connectionID int64) siteapi.SiteAdSpendReadingsGetParams {
	return siteapi.SiteAdSpendReadingsGetParams{WorkspaceID: eid(fixtures.AdspendID), ConnectionID: eid(connectionID)}
}

func TestSiteAdSpendReadingsGetOfAReadingThatIsOff(t *testing.T) {
	env := newReachEnv(t)
	mark := env.SiteActor(t, fixtures.AdspendMemberMarkEmail)
	params := adspendReadingParams(fixtures.ConnectionAdspendOffID)

	got, err := mark.SiteAdSpendReadingsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, got.Reading.Null, "it is off until a Member turns it on")
}

func TestSiteAdSpendReadingsGetTellsTheState(t *testing.T) {
	const history, following = siteapi.SiteAdSpendReadingStateHistory, siteapi.SiteAdSpendReadingStateFollowing
	none := siteapi.NilSyncRunErrorCode{Null: true}
	denied := siteapi.NewNilSyncRunErrorCode(siteapi.SyncRunErrorCodePermissionDenied)
	for name, tc := range map[string]struct {
		connection       int64
		state            siteapi.SiteAdSpendReadingState
		failure          siteapi.NilSyncRunErrorCode
		neverRead, holds bool
	}{
		"its history is being read":         {fixtures.ConnectionAdspendNewID, history, none, true, false},
		"its last days are read":            {fixtures.ConnectionAdspendRestingID, following, none, false, false},
		"its last read failed":              {fixtures.ConnectionAdspendDeniedID, following, denied, false, false},
		"its Connection is paused":          {fixtures.ConnectionAdspendPausedID, siteapi.SiteAdSpendReadingStatePaused, denied, false, true},
		"it waits for a choice of a Member": {fixtures.ConnectionAdspendWaitingID, siteapi.SiteAdSpendReadingStateOverlap, none, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
			params := adspendReadingParams(tc.connection)

			got, err := nina.SiteAdSpendReadingsGet(t.Context(), params)

			require.NoError(t, err)
			reading := got.Reading.Value
			assert.Equal(t, tc.state, reading.State)
			assert.Equal(t, tc.failure, reading.Error)
			assert.Equal(t, tc.neverRead, reading.LastReadAt.Null)
			assert.Equal(t, tc.holds, reading.NextReadAt.Null, "nothing is due of one that is held")
		})
	}
}

func TestSiteAdSpendReadingsGetNamesThePlacesThatWait(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := adspendReadingParams(fixtures.ConnectionAdspendWaitingID)

	got, err := nina.SiteAdSpendReadingsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteAdSpendElsewhere{
		{Origin: siteapi.AdSpendOriginFile, AccountID: siteapi.NewNilString("act-2"), Campaigns: []string{"Abroad"}},
		{Origin: siteapi.AdSpendOriginManual, AccountID: siteapi.NilString{Null: true}, Campaigns: []string{"Autumn"}},
	}, got.Reading.Value.Overlap)
}

func TestSiteAdSpendReadingsGetFindsNoConnectionOfAnotherWorkspace(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := adspendReadingParams(fixtures.ConnectionGlobexVonageID)

	_, err := nina.SiteAdSpendReadingsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteAdSpendReadingsTurnOnQueuesTheHistory(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteAdSpendReadingsTurnOnParams(adspendReadingParams(fixtures.ConnectionAdspendOffID))

	got, err := nina.SiteAdSpendReadingsTurnOn(t.Context(), params)

	require.NoError(t, err)
	reading := got.Reading.Value
	assert.Equal(t, siteapi.SiteAdSpendReadingStateHistory, reading.State)
	assert.WithinDuration(t, env.clock.Now(), time.Time(reading.NextReadAt.Value), time.Minute)
	stored, err := env.Unscoped.AdSpendReading.Query().Where(adspendreading.ConnectionID(fixtures.ConnectionAdspendOffID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.AdspendID), stored.WorkspaceID)
	assert.WithinDuration(t, env.clock.Now(), stored.NextReadAt, time.Minute)
	queued := env.readsQueued(t)
	assert.Equal(t, []int64{stored.ID}, queued)
}

func TestSiteAdSpendReadingsTurnOnIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		actor                 string
		workspace, connection int64
		status                int
		kept                  []int64
	}{
		"to who may not manage spend":          {fixtures.AdspendMemberMarkEmail, fixtures.AdspendID, fixtures.ConnectionAdspendOffID, http.StatusForbidden, []int64{}},
		"while it is on":                       {fixtures.AdspendOwnerNinaEmail, fixtures.AdspendID, fixtures.ConnectionAdspendRestingID, http.StatusConflict, []int64{fixtures.AdSpendReadingAdspendRestingID}},
		"of a Provider that tells no ad spend": {fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ConnectionAcmeShopifyID, http.StatusConflict, []int64{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteAdSpendReadingsTurnOnParams{WorkspaceID: eid(tc.workspace), ConnectionID: eid(tc.connection)}

			_, err := actor.SiteAdSpendReadingsTurnOn(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			stored, err := env.Unscoped.AdSpendReading.Query().Where(adspendreading.ConnectionID(tc.connection)).IDs(t.Context())
			require.NoError(t, err)
			assert.ElementsMatch(t, tc.kept, stored)
		})
	}
}

// The spend stays as it was last read, and the read under way ends short.
func TestSiteAdSpendReadingsTurnOffKeepsWhatWasRead(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteAdSpendReadingsTurnOffParams(adspendReadingParams(fixtures.ConnectionAdspendHalfwayID))

	got, err := nina.SiteAdSpendReadingsTurnOff(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, got.Reading.Null)
	_, err = env.Unscoped.AdSpendReading.Get(t.Context(), fixtures.AdSpendReadingAdspendHalfwayID)
	assert.True(t, ent.IsNotFound(err), "the reading is gone: %v", err)
	rows := env.broughtBy(t, fixtures.ConnectionAdspendHalfwayID)
	assert.Equal(t, []string{
		"-80 Campaign 400 9.00", "-5 Campaign 401 1.00", "-5 Campaign 402 2.00", "-5 Campaign 403 3.00", "-5 Campaign 404 4.00",
	}, rows)
	runs := env.spendRuns(t, fixtures.ConnectionAdspendHalfwayID)
	assert.Equal(t, []string{"stopped "}, runs)
}

func TestSiteAdSpendReadingsReadIsDueAtOnce(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteAdSpendReadingsReadParams(adspendReadingParams(fixtures.ConnectionAdspendDeniedID))

	got, err := nina.SiteAdSpendReadingsRead(t.Context(), params)

	require.NoError(t, err)
	assert.WithinDuration(t, env.clock.Now(), time.Time(got.Reading.Value.NextReadAt.Value), time.Minute)
	row := env.spendReading(t, fixtures.AdSpendReadingAdspendDeniedID)
	assert.WithinDuration(t, env.clock.Now(), row.NextReadAt, time.Minute)
	queued := env.readsQueued(t)
	assert.Equal(t, []int64{fixtures.AdSpendReadingAdspendDeniedID}, queued)
}

func TestSiteAdSpendReadingsReadIsRefused(t *testing.T) {
	for name, tc := range map[string]struct{ connection, reading int64 }{
		"while the Connection is paused": {fixtures.ConnectionAdspendPausedID, fixtures.AdSpendReadingAdspendPausedID},
		"before the choice it waits for": {fixtures.ConnectionAdspendWaitingID, fixtures.AdSpendReadingAdspendWaitingID},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
			params := siteapi.SiteAdSpendReadingsReadParams(adspendReadingParams(tc.connection))
			before := env.spendReading(t, tc.reading).String()

			_, err := nina.SiteAdSpendReadingsRead(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			stored := env.spendReading(t, tc.reading)
			assert.Equal(t, before, stored.String())
			queued := env.readsQueued(t)
			assert.Empty(t, queued)
		})
	}
}

// The places that the Waiting reading asks about. An earlier choice of its, for the spend a script gave, holds on.
func adspendPlaces() []siteapi.SiteAdSpendPlace {
	return []siteapi.SiteAdSpendPlace{
		{Origin: siteapi.AdSpendOriginManual, AccountID: siteapi.NilAdPlatformID{Null: true}},
		{Origin: siteapi.AdSpendOriginFile, AccountID: siteapi.NewNilAdPlatformID("act-2")},
	}
}

func TestSiteAdSpendReadingsSettleOverlapGoesOnWithTheRead(t *testing.T) {
	for choice, stored := range map[siteapi.SiteAdSpendOverlapChoice]adspendoverlap.Choice{
		siteapi.SiteAdSpendOverlapChoiceReplace: adspendoverlap.Replace,
		siteapi.SiteAdSpendOverlapChoiceAdd:     adspendoverlap.Add,
	} {
		t.Run(string(choice), func(t *testing.T) {
			env := newReachEnv(t)
			nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
			params := siteapi.SiteAdSpendReadingsSettleOverlapParams(adspendReadingParams(fixtures.ConnectionAdspendWaitingID))
			form := &siteapi.SiteSettleAdSpendOverlapInput{Places: adspendPlaces(), Choice: choice}

			got, err := nina.SiteAdSpendReadingsSettleOverlap(t.Context(), form, params)

			require.NoError(t, err)
			reading := got.Reading.Value
			assert.Equal(t, siteapi.SiteAdSpendReadingStateHistory, reading.State)
			assert.Empty(t, reading.Overlap)
			assert.WithinDuration(t, env.clock.Now(), time.Time(reading.NextReadAt.Value), time.Minute)
			row := env.spendReading(t, fixtures.AdSpendReadingAdspendWaitingID)
			assert.Equal(t, []adspendoverlap.Settled{
				{Origin: adspendorigin.API, Choice: adspendoverlap.Add},
				{Origin: adspendorigin.File, AccountID: "act-2", Choice: stored}, {Origin: adspendorigin.Manual, Choice: stored},
			}, row.OverlapChoices)
			queued := env.readsQueued(t)
			assert.Equal(t, []int64{fixtures.AdSpendReadingAdspendWaitingID}, queued)
		})
	}
}

// While a person looks at a place, another may settle it, and the read goes on to the next. The choice of the first is
// for what they saw, so it is refused, and says nothing of the place they did not see.
func TestSiteAdSpendReadingsSettleOverlapIsRefusedForPlacesThatDoNotWait(t *testing.T) {
	places := adspendPlaces()
	script := siteapi.SiteAdSpendPlace{Origin: siteapi.AdSpendOriginAPI, AccountID: siteapi.NilAdPlatformID{Null: true}}
	for name, tc := range map[string]struct {
		connection, reading int64
		places              []siteapi.SiteAdSpendPlace
	}{
		"when another one waits":    {fixtures.ConnectionAdspendWaitingID, fixtures.AdSpendReadingAdspendWaitingID, []siteapi.SiteAdSpendPlace{script}},
		"when more wait than shown": {fixtures.ConnectionAdspendWaitingID, fixtures.AdSpendReadingAdspendWaitingID, places[:1]},
		"when none waits":           {fixtures.ConnectionAdspendRestingID, fixtures.AdSpendReadingAdspendRestingID, places},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
			params := siteapi.SiteAdSpendReadingsSettleOverlapParams(adspendReadingParams(tc.connection))
			form := &siteapi.SiteSettleAdSpendOverlapInput{Places: tc.places, Choice: siteapi.SiteAdSpendOverlapChoiceReplace}
			before := env.spendReading(t, tc.reading).String()

			_, err := nina.SiteAdSpendReadingsSettleOverlap(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			stored := env.spendReading(t, tc.reading).String()
			assert.Equal(t, before, stored, "it stands as before")
		})
	}
}

func TestSiteAdSpendReadingsListSyncRunsNewestFirst(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteAdSpendReadingsListSyncRunsParams{WorkspaceID: eid(fixtures.AdspendID), ConnectionID: eid(fixtures.ConnectionAdspendRestingID)}

	runs, err := nina.SiteAdSpendReadingsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	shown := lo.Map(runs.Items, func(r siteapi.SyncRun, _ int) lo.Tuple2[siteapi.EntityID, siteapi.SyncRunState] {
		return lo.T2(r.ID, r.RunState)
	})
	assert.Equal(t, []lo.Tuple2[siteapi.EntityID, siteapi.SyncRunState]{
		lo.T2(eid(fixtures.SyncRunAdspendRestingLastID), siteapi.SyncRunStateSucceeded),
		lo.T2(eid(fixtures.SyncRunAdspendRestingFailedID), siteapi.SyncRunStateFailed),
		lo.T2(eid(fixtures.SyncRunAdspendRestingFirstID), siteapi.SyncRunStateSucceeded),
	}, shown)
	assert.Equal(t, siteapi.SyncRunErrorCodePermissionDenied, runs.Items[1].Error.Value.Code)
}

func TestSiteAdSpendReadingsListSyncRunsShowsAReadThatWaitsAsPaused(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteAdSpendReadingsListSyncRunsParams{WorkspaceID: eid(fixtures.AdspendID), ConnectionID: eid(fixtures.ConnectionAdspendWaitingID)}

	runs, err := nina.SiteAdSpendReadingsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	states := lo.Map(runs.Items, func(r siteapi.SyncRun, _ int) siteapi.SyncRunState { return r.RunState })
	assert.Equal(t, []siteapi.SyncRunState{siteapi.SyncRunStatePaused}, states)
}

// Needs attention tells at once of a reading that a person has to act on, and after three hours of one that may mend
// by itself, as the Shaky one may. A paused Connection reads nothing, so nothing is told of it.
func TestSiteAttentionTellsOfTheAdSpendReadingsToActOn(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.AdspendID)}

	attention, err := nina.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	told := lo.FilterMap(attention.Items, func(i siteapi.SiteAttentionItem, _ int) (string, bool) {
		return string(i.Kind) + ": " + i.Subject.Value.OneOf.SiteAttentionConnectionSubject.Name,
			i.Kind == siteapi.AttentionKindAdSpendReadingFailing || i.Kind == siteapi.AttentionKindAdSpendOverlap
	})
	assert.ElementsMatch(t, []string{"adSpendReadingFailing: Denied ads", "adSpendReadingFailing: Away ads", "adSpendOverlap: Waiting ads"}, told)
}

func TestSiteConnectionsGetTellsOfTroubleWithTheAdSpend(t *testing.T) {
	trouble := []siteapi.ConnectionTrouble{siteapi.ConnectionTroubleAdSpend}
	for name, tc := range map[string]struct {
		connection int64
		troubles   []siteapi.ConnectionTrouble
	}{
		"of an account without the right": {fixtures.ConnectionAdspendDeniedID, trouble},
		"that waits for a choice":         {fixtures.ConnectionAdspendWaitingID, trouble},
		"that may pass by itself":         {fixtures.ConnectionAdspendShakyID, []siteapi.ConnectionTrouble{}},
		"of which there is none":          {fixtures.ConnectionAdspendRestingID, []siteapi.ConnectionTrouble{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.AdspendID), ConnectionID: eid(tc.connection)}

			connection, err := nina.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.troubles, connection.Troubles)
		})
	}
}

func TestSiteConnectionsCheckNamesTheRightToReadAdSpend(t *testing.T) {
	env := newReachEnv(t)
	env.platform.RefuseSpend(adIssue(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED))
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.AdspendID), ConnectionID: eid(fixtures.ConnectionAdspendDeniedID)}

	report, err := nina.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.Equal(t, []siteapi.ConnectionPermissionCheck{{Permission: "adSpendRead", Availability: siteapi.ConnectionCheckStateUnavailable}}, report.Permissions)
}

func TestSiteConnectionsDeleteKeepsTheAdSpendRead(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(fixtures.AdspendID), ConnectionID: eid(fixtures.ConnectionAdspendFollowingID)}

	err := nina.SiteConnectionsDelete(t.Context(), params)

	require.NoError(t, err)
	deleted, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionAdspendFollowingID)
	require.NoError(t, err)
	assert.NotEmpty(t, deleted.DiscardedAt)
	rows := env.broughtBy(t, fixtures.ConnectionAdspendFollowingID)
	assert.Equal(t, []string{"-80 Campaign 101 5.00", "-10 Campaign 101 7.25"}, rows)
}

// An account authorized again has its reading go on at once, and not at the try of the next day.
func TestSiteConnectionsOAuthCompletionQueuesWhatStoppedToGoOn(t *testing.T) {
	env := newReachEnv(t)
	nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
	params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.AdspendID)}
	form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: "code=fixture-code&state=adspend-denied-state"}

	before, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionAdspendDeniedID)
	require.NoError(t, err)

	authorized, err := nina.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.ConnectionAdspendDeniedID), authorized.ID)
	stored, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionAdspendDeniedID)
	require.NoError(t, err)
	assert.NotEqual(t, before.AuthorizationEncrypted, stored.AuthorizationEncrypted, "the new grant is saved")
	queued := lo.Map(env.JobRowsOf(t, connections.AuthorizedArgs{}.Kind()), func(row *rivertype.JobRow, _ int) int64 {
		var args connections.AuthorizedArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		return args.ConnectionID
	})
	assert.Equal(t, []int64{fixtures.ConnectionAdspendDeniedID}, queued)
}

func TestAdSpendReadingGoesOnOnceItsConnectionIsAuthorized(t *testing.T) {
	env := newReachEnv(t)
	// test writes: the job of the new authorization is the operation under test
	env.EnqueueJob(t, connections.AuthorizedArgs{WorkspaceID: fixtures.AdspendID, ConnectionID: fixtures.ConnectionAdspendDeniedID})

	env.PerformEnqueuedJobs(t, connections.AuthorizedArgs{})

	row := env.spendReading(t, fixtures.AdSpendReadingAdspendDeniedID)
	assert.Empty(t, row.ErrorCode)
	assert.Empty(t, row.FailingSince)
	assert.Equal(t, 0, row.Failures)
	assert.WithinDuration(t, env.clock.Now(), row.NextReadAt, time.Minute)
	queued := env.readsQueued(t)
	assert.Equal(t, []int64{fixtures.AdSpendReadingAdspendDeniedID}, queued)
}

// The sweep queues what is due: not what rests, is paused or waits for a Member.
func TestAdSpendReadingsSweepQueuesWhatIsDue(t *testing.T) {
	env := newReachEnv(t)
	// test writes: the sweep is the operation under test
	env.EnqueueJob(t, jobs.SweepAdSpendReadingsArgs{})

	env.PerformEnqueuedJobs(t, jobs.SweepAdSpendReadingsArgs{})

	queued := env.readsQueued(t)
	assert.ElementsMatch(t, []int64{
		fixtures.AdSpendReadingAdspendNewID, fixtures.AdSpendReadingAdspendFollowingID, fixtures.AdSpendReadingAdspendHalfwayID,
		fixtures.AdSpendReadingAdspendShakyID, fixtures.AdSpendReadingAdspendAwayID, fixtures.AdSpendReadingAdspendPutOffID,
		fixtures.AdSpendReadingAdspendReplacesID, fixtures.AdSpendReadingAdspendAddsID, fixtures.AdSpendReadingAdspendMovedID,
		fixtures.AdSpendReadingAdspendAgainID, fixtures.AdSpendReadingAdspendMixedID,
	}, queued)
}

func TestAdSpendReadBringsTheHistory(t *testing.T) {
	env := newReachEnv(t)
	env.platform.SetSpend(env.spent("201", -80, "5"), env.spent("201", -10, "7.25"))

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendNewID)

	require.NoError(t, outcome.Err)
	assert.False(t, outcome.Yield)
	rows := env.broughtBy(t, fixtures.ConnectionAdspendNewID)
	assert.Equal(t, []string{"-80 Campaign 201 5.00", "-10 Campaign 201 7.25"}, rows)
	row := env.spendReading(t, fixtures.AdSpendReadingAdspendNewID)
	assert.WithinDuration(t, env.clock.Now(), *row.LastReadAt, time.Minute)
	assert.Empty(t, row.ReadStartedAt)
	runs := env.spendRuns(t, fixtures.ConnectionAdspendNewID)
	assert.Equal(t, []string{"succeeded "}, runs)
}

// Criterion: a figure the platform corrected within 30 days is corrected here after the next read. The history is not
// read again.
func TestAdSpendReadFollowsTheCorrectionsOfThePlatform(t *testing.T) {
	env := newReachEnv(t)
	env.platform.SetSpend(env.spent("101", -80, "50"), env.spent("101", -10, "6.5"))

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendFollowingID)

	require.NoError(t, outcome.Err)
	rows := env.broughtBy(t, fixtures.ConnectionAdspendFollowingID)
	assert.Equal(t, []string{"-80 Campaign 101 5.00", "-10 Campaign 101 6.50"}, rows)
}

// A period read half says nothing of the campaigns not on its pages, as of 101 here.
func TestAdSpendReadKeepsEachPageAsItComes(t *testing.T) {
	env := newReachEnv(t)
	env.platform.SetSpend(env.spent("201", -5, "1"), env.spent("202", -5, "2"), env.spent("203", -5, "3"), env.spent("204", -5, "4"))

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendFollowingID)

	require.NoError(t, outcome.Err)
	assert.True(t, outcome.Yield, "the period has another page")
	rows := env.broughtBy(t, fixtures.ConnectionAdspendFollowingID)
	assert.Equal(t, []string{
		"-80 Campaign 101 5.00", "-10 Campaign 101 7.25", "-5 Campaign 201 1.00", "-5 Campaign 202 2.00", "-5 Campaign 203 3.00",
	}, rows)
	row := env.spendReading(t, fixtures.AdSpendReadingAdspendFollowingID)
	assert.Equal(t, env.day(-5)+" 203", string(row.Checkpoint))
	assert.WithinDuration(t, env.FixturesNow().Add(-24*time.Hour), *row.LastReadAt, time.Minute, "the period is not read whole")
	runs := env.spendRuns(t, fixtures.ConnectionAdspendFollowingID)
	assert.Equal(t, []string{"running "}, runs)
}

// Criterion: a campaign and day the platform no longer reports becomes zero, once the whole period was read: 401 was
// on none of its pages, 402 and 403 were on the first, and 400 is of a day before it.
func TestAdSpendNoLongerReportedBecomesZeroAfterTheWholePeriod(t *testing.T) {
	env := newReachEnv(t)
	env.platform.SetSpend(env.spent("402", -5, "2"), env.spent("403", -5, "3"), env.spent("404", -5, "4"))

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendHalfwayID)

	require.NoError(t, outcome.Err)
	rows := env.broughtBy(t, fixtures.ConnectionAdspendHalfwayID)
	assert.Equal(t, []string{
		"-80 Campaign 400 9.00", "-5 Campaign 401 0.00", "-5 Campaign 402 2.00", "-5 Campaign 403 3.00", "-5 Campaign 404 4.00",
	}, rows)
	runs := env.spendRuns(t, fixtures.ConnectionAdspendHalfwayID)
	assert.Equal(t, []string{"succeeded "}, runs)
}

// The first read takes the history the platform declares, 90 days, and the later ones 30 days, with room at both ends
// for the ad account's own time zone. After days without a read the days its figures may have changed since are read
// too: the PutOff reading last read the days until four days before.
func TestAdSpendReadAsksForTheDays(t *testing.T) {
	for name, tc := range map[string]struct {
		reading     int64
		day         int
		first, last int
	}{
		"of the history first":         {fixtures.AdSpendReadingAdspendNewID, 1, -88, 1},
		"of the last month after that": {fixtures.AdSpendReadingAdspendFollowingID, 1, -29, 1},
		"since the last whole read":    {fixtures.AdSpendReadingAdspendPutOffID, 1, -33, 1},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			// Half past nine in the morning, when it is the same day in the eastmost time zone.
			at, err := time.Parse(time.DateOnly, env.day(tc.day))
			require.NoError(t, err)
			env.clock.Set(at.Add(9*time.Hour + 30*time.Minute))

			outcome := env.readSpend(t.Context(), tc.reading)

			require.NoError(t, outcome.Err)
			assert.Equal(t, []string{env.day(tc.first) + " " + env.day(tc.last)}, env.platform.periods)
		})
	}
}

// Each reading has the time of day it was turned on at, so the Workspaces do not all read at one hour. A late read
// moves no hour.
func TestAdSpendIsReadOnceADayAtTheReadingsOwnHour(t *testing.T) {
	env := newReachEnv(t)
	env.clock.Set(env.FixturesNow().Add(3 * time.Hour))

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendFollowingID)

	require.NoError(t, outcome.Err)
	row := env.spendReading(t, fixtures.AdSpendReadingAdspendFollowingID)
	assert.WithinDuration(t, env.FixturesNow().Add(24*time.Hour), row.NextReadAt, time.Minute)
}

func TestAdSpendReadMakesNoCall(t *testing.T) {
	for name, reading := range map[string]int64{
		"before one is due":                    fixtures.AdSpendReadingAdspendRestingID,
		"through a paused Connection":          fixtures.AdSpendReadingAdspendPausedID,
		"while it waits, nor does time choose": fixtures.AdSpendReadingAdspendWaitingID,
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			before := env.spendReading(t, reading).String()

			outcome := env.readSpend(t.Context(), reading)

			require.NoError(t, outcome.Err)
			assert.Empty(t, env.platform.periods)
			row := env.spendReading(t, reading).String()
			assert.Equal(t, before, row)
		})
	}
}

// Criterion: a failure is shown on the Connection, and what was loaded stays. A platform that is away is asked less
// and less often, and one that a person has to mend once a day.
func TestAdSpendReadThatFails(t *testing.T) {
	away, denied := adIssue(v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE), adIssue(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED)
	for name, tc := range map[string]struct {
		connection, reading int64
		refusal             *v1.Issue
		code                syncrun.ErrorCode
		failures            int
		since, wait         time.Duration
		rows                []string
	}{
		"for the first time": {fixtures.ConnectionAdspendNewID, fixtures.AdSpendReadingAdspendNewID, away, syncrun.ServiceUnavailable, 1, 90 * time.Minute, 5 * time.Minute, []string{}},
		"again":              {fixtures.ConnectionAdspendShakyID, fixtures.AdSpendReadingAdspendShakyID, away, syncrun.ServiceUnavailable, 2, -time.Hour, 10 * time.Minute, []string{}},
		"for the right it does not have": {
			fixtures.ConnectionAdspendFollowingID, fixtures.AdSpendReadingAdspendFollowingID, denied, syncrun.PermissionDenied, 1,
			90 * time.Minute, 24 * time.Hour, []string{"-80 Campaign 101 5.00", "-10 Campaign 101 7.25"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.platform.RefuseSpend(tc.refusal)

			outcome := env.readSpend(t.Context(), tc.reading)

			require.NoError(t, outcome.Err)
			row := env.spendReading(t, tc.reading)
			assert.Equal(t, &tc.code, row.ErrorCode)
			assert.Equal(t, tc.failures, row.Failures)
			assert.WithinDuration(t, env.FixturesNow().Add(tc.since), *row.FailingSince, time.Minute)
			assert.WithinDuration(t, env.clock.Now().Add(tc.wait), row.NextReadAt, time.Minute)
			rows := env.broughtBy(t, tc.connection)
			assert.Equal(t, tc.rows, rows)
			runs := env.spendRuns(t, tc.connection)
			assert.Equal(t, []string{"failed " + string(tc.code)}, runs)
		})
	}
}

func TestAdSpendReadThatSucceedsEndsTheFailures(t *testing.T) {
	env := newReachEnv(t)

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendShakyID)

	require.NoError(t, outcome.Err)
	row := env.spendReading(t, fixtures.AdSpendReadingAdspendShakyID)
	assert.Empty(t, row.ErrorCode)
	assert.Empty(t, row.FailingSince)
	assert.Equal(t, 0, row.Failures)
}

// The audiences of an account that may not read reports go on.
func TestAdAudienceSyncGoesOnWithoutTheRightToReadAdSpend(t *testing.T) {
	env := newReachEnv(t)
	env.holds(t, "Readers adreach ready")
	env.platform.RefuseSpend(adIssue(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED))

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachReadyID)

	require.NoError(t, err)
	assert.Equal(t, 1, env.platform.lists)
	row := env.audience(t, fixtures.AdAudienceAdreachReadyID)
	assert.Equal(t, adAudienceReady, row.PlatformState)
	assert.Empty(t, row.Issue)
}

// A page with a row in a currency the app does not know is not kept, not even in part.
func TestAPageOfAdSpendInAnUnknownCurrencyIsNotKept(t *testing.T) {
	env := newReachEnv(t)
	unknown := env.spent("202", -3, "2")
	unknown.Currency = "ZZZ"
	env.platform.SetSpend(env.spent("201", -3, "1"), unknown)

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendNewID)

	require.NoError(t, outcome.Err)
	row := env.spendReading(t, fixtures.AdSpendReadingAdspendNewID)
	assert.Equal(t, new(syncrun.RecordsRejected), row.ErrorCode)
	rows := env.broughtBy(t, fixtures.ConnectionAdspendNewID)
	assert.Empty(t, rows)
}

// The limit of a platform is no failure: it is left alone for as long as it asks. One that asks again and again is told
// of like one that is away, once no period was read whole for three days, and since the last that was.
func TestAdSpendReadWaitsAsLongAsThePlatformAsks(t *testing.T) {
	since := -4 * 24 * time.Hour
	for name, tc := range map[string]struct {
		connection, reading int64
		code                *syncrun.ErrorCode
		since               *time.Duration
		runs                []string
	}{
		"for a day":       {fixtures.ConnectionAdspendFollowingID, fixtures.AdSpendReadingAdspendFollowingID, nil, nil, []string{}},
		"for days on end": {fixtures.ConnectionAdspendPutOffID, fixtures.AdSpendReadingAdspendPutOffID, new(syncrun.ServiceUnavailable), &since, []string{"failed service_unavailable"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.platform.RefuseSpend(adThrottle(3 * time.Hour))

			outcome := env.readSpend(t.Context(), tc.reading)

			require.NoError(t, outcome.Err)
			row := env.spendReading(t, tc.reading)
			assert.Equal(t, tc.code, row.ErrorCode)
			assert.WithinDuration(t, env.clock.Now().Add(3*time.Hour), row.NextReadAt, time.Minute)
			failing := lo.TernaryF(row.FailingSince == nil, func() *time.Duration { return nil }, func() *time.Duration {
				return new(row.FailingSince.Sub(env.FixturesNow()).Round(time.Minute))
			})
			assert.Equal(t, tc.since, failing)
			runs := env.spendRuns(t, tc.connection)
			assert.Equal(t, tc.runs, runs)
		})
	}
}

// Criterion: the person is told before spend given by hand, by a file or by a script is counted twice. A file names its
// campaigns and no ids. A campaign that starts after an entry was made for it is met by a daily read, which asks as the
// first one does, and a choice for some places says nothing of another: a campaign of the same name in another account,
// which may be another platform's.
func TestAdSpendGivenBeforeWaitsForAChoice(t *testing.T) {
	const first, chosen = fixtures.AdSpendReadingAdspendNewID, fixtures.AdSpendReadingAdspendReplacesID
	for name, tc := range map[string]struct {
		connection, reading int64
		id, campaign        string
		day                 int
		place               adspendoverlap.Elsewhere
		given               string
	}{
		"by a script": {
			fixtures.ConnectionAdspendNewID, first, "301", "Spring", -2,
			adspendoverlap.Elsewhere{Origin: adspendorigin.API, Campaigns: []string{"Spring"}}, "-2 Spring 7.00",
		},
		"by a file": {
			fixtures.ConnectionAdspendNewID, first, "302", "Summer", -2,
			adspendoverlap.Elsewhere{Origin: adspendorigin.File, Campaigns: []string{"Summer"}}, "-2 Summer 6.00",
		},
		"by hand, for a day of a daily read": {
			fixtures.ConnectionAdspendShakyID, fixtures.AdSpendReadingAdspendShakyID, "303", "Autumn", -3,
			adspendoverlap.Elsewhere{Origin: adspendorigin.Manual, Campaigns: []string{"Autumn"}}, "-3 Autumn 5.00",
		},
		"in a place no choice was made for": {
			fixtures.ConnectionAdspendReplacesID, chosen, "304", "Abroad", -2,
			adspendoverlap.Elsewhere{Origin: adspendorigin.File, AccountID: "act-2", Campaigns: []string{"Abroad"}}, "-2 Abroad 6.00",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.platform.SetSpend(env.spentAs(tc.id, tc.campaign, tc.day), env.spent("201", -5, "2"))

			outcome := env.readSpend(t.Context(), tc.reading)

			require.NoError(t, outcome.Err)
			assert.False(t, outcome.Yield)
			row := env.spendReading(t, tc.reading)
			assert.Equal(t, []adspendoverlap.Elsewhere{tc.place}, row.Overlap)
			assert.WithinDuration(t, env.clock.Now(), *row.OverlapFoundAt, time.Minute)
			rows := env.broughtBy(t, tc.connection)
			assert.Empty(t, rows, "nothing is counted twice before the choice")
			given := env.spendRows(t, entadspend.CampaignName(tc.campaign), entadspend.Day(env.date(t, tc.day)))
			assert.Equal(t, []string{tc.given}, given)
		})
	}
}

// date is the day of the fixtures as it is stored.
func (e *reachEnv) date(t *testing.T, offset int) time.Time {
	t.Helper()
	day, err := time.Parse(time.DateOnly, e.day(offset))
	require.NoError(t, err)
	return day
}

// What was chosen for a place holds for every read from then on: the rows given there go, or are added up. What was
// given of a campaign that the account has not stays, as Winter and Own do.
func TestAdSpendReadGoesByTheChoice(t *testing.T) {
	for name, tc := range map[string]struct {
		connection, reading int64
		given               []string
	}{
		"to replace": {fixtures.ConnectionAdspendReplacesID, fixtures.AdSpendReadingAdspendReplacesID, []string{"-5 Own 5.00", "-2 Abroad 6.00", "-2 Winter 6.00"}},
		"to add": {fixtures.ConnectionAdspendAddsID, fixtures.AdSpendReadingAdspendAddsID, []string{
			"-5 Autumn 5.00", "-5 Own 5.00", "-4 Autumn 5.00", "-3 Autumn 5.00", "-2 Abroad 6.00", "-2 Spring 7.00", "-2 Summer 6.00", "-2 Winter 6.00",
		}},
		"each place by its own": {
			fixtures.ConnectionAdspendMixedID, fixtures.AdSpendReadingAdspendMixedID,
			[]string{"-5 Own 5.00", "-2 Abroad 6.00", "-2 Summer 6.00", "-2 Winter 6.00"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.platform.SetSpend(env.spentAs("301", "Spring", -2), env.spentAs("302", "Summer", -2), env.spentAs("303", "Autumn", -3))

			outcome := env.readSpend(t.Context(), tc.reading)

			require.NoError(t, outcome.Err)
			rows := env.broughtBy(t, tc.connection)
			assert.Equal(t, []string{"-3 Autumn 8.00", "-2 Spring 8.00", "-2 Summer 8.00"}, rows)
			given := env.spendRows(t, entadspend.OriginNEQ(adspendorigin.Connection))
			assert.Equal(t, tc.given, given)
		})
	}
}

func TestAdSpendReplacedIsRemovedFromAWarehouseToo(t *testing.T) {
	env := newReachEnv(t)
	env.platform.SetSpend(env.spentAs("302", "Summer", -2))
	replaced, err := scoped.New(env.DB, fixtures.AdspendID).AdSpend().Query().Where(entadspend.CampaignName("Summer")).OnlyID(t.Context())
	require.NoError(t, err)

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendReplacesID)

	require.NoError(t, outcome.Err)
	removed, err := env.Unscoped.AnalyticsRemoval.Query().Where(analyticsremoval.WorkspaceID(fixtures.AdspendID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "ad_spend", string(removed.Kind))
	assert.Equal(t, &replaced, removed.SubjectID)
}

// An entry by hand goes whole with its first day that is replaced, so a reading turned off halfway leaves no entry
// that tells of days it has not.
func TestAdSpendReplacedHalfwayLeavesNoPartOfAnEntry(t *testing.T) {
	env := newReachEnv(t)
	// Two pages: the three campaigns of the first day, and then the rest.
	env.platform.SetSpend(env.spentAs("303", "Autumn", -5), env.spent("901", -5, "2"), env.spent("902", -5, "3"), env.spentAs("303", "Autumn", -4))

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendReplacesID)

	require.NoError(t, outcome.Err)
	assert.True(t, outcome.Yield)
	given := env.spendRows(t, entadspend.OriginEQ(adspendorigin.Manual))
	assert.Equal(t, []string{"-5 Own 5.00"}, given)
	entries, err := env.Unscoped.AdSpendEntry.Query().Where(adspendentry.WorkspaceID(fixtures.AdspendID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.AdSpendEntryAdspendOwnID}, entries)
}

// What a person does while a page is on its way decides: the page is dropped, and what was read before stays.
func TestAPageOfAdSpendIsDroppedByWhatHappenedMeanwhile(t *testing.T) {
	connection := siteapi.SiteConnectionsPauseParams{WorkspaceID: eid(fixtures.AdspendID), ConnectionID: eid(fixtures.ConnectionAdspendFollowingID)}
	for name, tc := range map[string]struct {
		meanwhile func(ctx context.Context, env *reachEnv, nina *siteapi.Client) error
		kept      string
	}{
		"paused": {func(ctx context.Context, _ *reachEnv, nina *siteapi.Client) error {
			_, err := nina.SiteConnectionsPause(ctx, connection)
			return err
		}, "-10 Campaign 101 7.25"},
		"deleted": {func(ctx context.Context, _ *reachEnv, nina *siteapi.Client) error {
			return nina.SiteConnectionsDelete(ctx, siteapi.SiteConnectionsDeleteParams(connection))
		}, "-10 Campaign 101 7.25"},
		"turned off": {func(ctx context.Context, _ *reachEnv, nina *siteapi.Client) error {
			_, err := nina.SiteAdSpendReadingsTurnOff(ctx, siteapi.SiteAdSpendReadingsTurnOffParams(connection))
			return err
		}, "-10 Campaign 101 7.25"},
		// The other one brought the figure of its moment, and this one must not write its own over it.
		"read by another worker": {func(ctx context.Context, env *reachEnv, _ *siteapi.Client) error {
			env.platform.SetSpend(env.spent("101", -10, "3"))
			return env.readSpend(ctx, fixtures.AdSpendReadingAdspendFollowingID).Err
		}, "-10 Campaign 101 3.00"},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			nina := env.SiteActor(t, fixtures.AdspendOwnerNinaEmail)
			env.platform.SetSpend(env.spent("101", -10, "2"))
			var changed error
			// test writes: the change is made during the call, which is the rule under test
			env.platform.duringRead = func() { changed = tc.meanwhile(t.Context(), env, nina) }

			outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendFollowingID)

			require.NoError(t, outcome.Err)
			require.NoError(t, changed)
			rows := env.broughtBy(t, fixtures.ConnectionAdspendFollowingID)
			assert.Equal(t, []string{"-80 Campaign 101 5.00", tc.kept}, rows)
		})
	}
}

// A new Connection to the same ad account goes on with the rows of the one that was deleted, and adds nothing to them.
func TestAdSpendOfAnAccountConnectedAgainIsNotCountedTwice(t *testing.T) {
	env := newReachEnv(t)
	env.platform.SetSpend(env.spent("501", -3, "4"))

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendAgainID)

	require.NoError(t, outcome.Err)
	rows := env.spendRows(t, entadspend.AccountID("adspend-again"))
	assert.Equal(t, []string{"-3 Campaign 501 4.00"}, rows)
}

// Credentials of another ad account end what was read of the first: its rows stay, and the history of the new one is
// read from its start, as of a new reading. What was chosen for the first holds no longer.
func TestAdSpendOfAnotherAccountIsReadFromItsStart(t *testing.T) {
	env := newReachEnv(t)

	outcome := env.readSpend(t.Context(), fixtures.AdSpendReadingAdspendMovedID)

	require.NoError(t, outcome.Err)
	assert.True(t, outcome.Yield)
	assert.Empty(t, env.platform.periods)
	row := env.spendReading(t, fixtures.AdSpendReadingAdspendMovedID)
	assert.Empty(t, row.AccountID)
	assert.Empty(t, row.ReadUntil)
	assert.Empty(t, row.LastReadAt)
	assert.Empty(t, row.OverlapChoices)
	assert.WithinDuration(t, env.clock.Now(), row.NextReadAt, time.Minute)
	rows := env.broughtBy(t, fixtures.ConnectionAdspendMovedID)
	assert.Equal(t, []string{"-80 Campaign 900 9.00"}, rows)
}

// walkAdSpendReading drives every audited change of the reading of ad spend of Acme, over the platform that
// walkAdAudience connected.
func walkAdSpendReading(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client, spend *integrationstest.AdPlatform) {
	t.Helper()
	ctx, acme := t.Context(), eid(fixtures.AcmeID)
	list, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceID: acme})
	require.NoError(t, err)
	platform, found := lo.Find(list, func(c siteapi.ConnectionResource) bool { return c.ProviderID == integrationstest.AdPlatformID })
	require.True(t, found, "walkAdAudience connected the platform")
	params := siteapi.SiteAdSpendReadingsGetParams{WorkspaceID: acme, ConnectionID: platform.ID}
	day := time.Now().UTC().AddDate(0, 0, -5).Format(time.DateOnly)
	// test writes: the audit test walks every audited operation
	_, err = owner.SiteAdSpendEntriesCreate(ctx, spendEntry(t, "Campaign 1", day, day, "10"), siteapi.SiteAdSpendEntriesCreateParams{WorkspaceID: acme})
	require.NoError(t, err)
	spend.SetSpend(&v1.AdSpendRow{CampaignId: "1", CampaignName: "Campaign 1", Day: day, Currency: "USD", Spend: "8"})
	// test writes: the audit test walks every audited operation
	_, err = owner.SiteAdSpendReadingsTurnOn(ctx, siteapi.SiteAdSpendReadingsTurnOnParams(params))
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, adspendreadings.ReadArgs{})
	form := &siteapi.SiteSettleAdSpendOverlapInput{
		Places: []siteapi.SiteAdSpendPlace{{Origin: siteapi.AdSpendOriginManual, AccountID: siteapi.NilAdPlatformID{Null: true}}},
		Choice: siteapi.SiteAdSpendOverlapChoiceAdd,
	}
	// test writes: the audit test walks every audited operation
	_, err = owner.SiteAdSpendReadingsSettleOverlap(ctx, form, siteapi.SiteAdSpendReadingsSettleOverlapParams(params))
	require.NoError(t, err)
	// test writes: the audit test walks every audited operation
	_, err = owner.SiteAdSpendReadingsTurnOff(ctx, siteapi.SiteAdSpendReadingsTurnOffParams(params))
	require.NoError(t, err)
}
