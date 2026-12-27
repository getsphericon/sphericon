package site_test

import (
	"context"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// job runs the call of Acme's one Ad audience as its job does, outside the test's job transaction,
// which would hold the queued job's row against a change made during the call.
func (d *adDriver) job(ctx context.Context) error {
	d.t.Helper()
	scoped := d.env.DB.Scoped(fixtures.AcmeID)
	row, err := scoped.AdAudience().Query().Where(adaudience.SegmentID(fixtures.SegmentActiveID)).Only(ctx)
	require.NoError(d.t, err)
	ctx = providerexecutor.InWorkers(ctx, jobkind.QueueAdAudiences, jobs.Queues()[jobkind.QueueAdAudiences].MaxWorkers)
	// test writes: the job is the operation under test
	return testhelper.Module[*adaudiences.Module](d.env).Sync(ctx, scoped, row.ID)
}

// listed is an audience of the active Segment whose list the platform has.
func listed(t *testing.T) (*adDriver, *siteapi.SiteAdAudienceResource) {
	t.Helper()
	d := newAdDriver(t)
	turned, err := d.turnOn(int64(fixtures.SegmentActiveID), d.connect())
	require.NoError(t, err)
	d.work()
	return d, turned
}

func (d *adDriver) turnOff(id siteapi.EntityID) {
	d.t.Helper()
	workspace, segmentID, audienceID := key(d, int64(fixtures.SegmentActiveID), id)
	// test writes: turning off is the operation under test
	require.NoError(d.t, d.owner.SiteAdAudiencesTurnOff(d.t.Context(),
		siteapi.SiteAdAudiencesTurnOffParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: audienceID}))
}

func (d *adDriver) syncNow(id siteapi.EntityID) {
	d.t.Helper()
	workspace, segmentID, audienceID := key(d, int64(fixtures.SegmentActiveID), id)
	// test writes: syncing now is the operation under test
	_, err := d.owner.SiteAdAudiencesSync(d.t.Context(),
		siteapi.SiteAdAudiencesSyncParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: audienceID})
	require.NoError(d.t, err)
}

func (d *adDriver) dueIn(wait time.Duration) {
	d.t.Helper()
	next := d.only(int64(fixtures.SegmentActiveID)).NextSyncAt
	require.False(d.t, next.Null)
	assert.WithinDuration(d.t, d.clock.Now().Add(wait), time.Time(next.Value), time.Minute)
}

// A throttle the platform answers is a failure of the list, tried again as any other is, not a call
// put off: that would read and send the whole list again every half minute.
func TestSiteAdAudienceThrottledByThePlatform(t *testing.T) {
	d, turned := listed(t)
	d.platform.Refuse(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED})
	d.clock.Advance(23 * time.Hour)

	require.NoError(t, d.job(t.Context()))
	row := d.only(int64(fixtures.SegmentActiveID))
	assert.Equal(t, siteapi.SiteAdAudienceIssueTemporarilyUnavailable, row.Issue.Value)
	d.dueIn(time.Hour)

	d.turnOff(turned.ID)
	require.NoError(t, d.job(t.Context()))
	row = d.only(int64(fixtures.SegmentActiveID))
	assert.Equal(t, siteapi.SiteAdAudienceIssueTemporarilyUnavailable, row.Issue.Value)
	d.dueIn(24 * time.Hour)
}

func TestSiteAdAudienceWaitsAsLongAsThePlatformAsks(t *testing.T) {
	d, _ := listed(t)
	d.platform.Refuse(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(3 * time.Hour)})
	d.clock.Advance(23 * time.Hour)

	require.NoError(t, d.job(t.Context()))

	d.dueIn(3 * time.Hour)
}

func TestSiteAdAudienceWaitsForAThrottleBesideItsState(t *testing.T) {
	d, _ := listed(t)
	d.platform.processing = true
	d.platform.beside = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(3 * time.Hour)}
	d.clock.Advance(23 * time.Hour)

	require.NoError(t, d.job(t.Context()))

	assert.Equal(t, siteapi.SiteAdAudienceStateProcessing, d.only(int64(fixtures.SegmentActiveID)).State)
	d.dueIn(3 * time.Hour)
}

func TestSiteAdAudienceNamesARefusedRequest(t *testing.T) {
	d, _ := listed(t)
	d.platform.Refuse(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED})
	d.clock.Advance(23 * time.Hour)

	require.NoError(t, d.job(t.Context()))

	assert.Equal(t, siteapi.SiteAdAudienceIssueRequestRefused, d.only(int64(fixtures.SegmentActiveID)).Issue.Value)
}

// A call that reached no executor is put off, and shows once it is an hour overdue.
func TestSiteAdAudienceCallNotHandedOver(t *testing.T) {
	d, _ := listed(t)
	segment := int64(fixtures.SegmentActiveID)
	d.clock.Advance(22*time.Hour + time.Minute)
	free := d.env.OccupyProvider(t, integrationstest.AdPlatformID, adaudiences.SyncArgs{})
	due := d.only(segment).NextSyncAt

	_, held := providerexecutor.Postponed(d.job(t.Context()))
	require.True(t, held)
	row := d.only(segment)
	assert.True(t, row.Issue.Null)
	assert.Equal(t, due, row.NextSyncAt)

	d.clock.Advance(time.Hour)
	_, held = providerexecutor.Postponed(d.job(t.Context()))
	require.True(t, held)
	row = d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceIssueTemporarilyUnavailable, row.Issue.Value)
	assert.Equal(t, due, row.NextSyncAt)

	free()
	require.NoError(t, d.job(t.Context()))
	assert.True(t, d.only(segment).Issue.Null)
}

// The date and the count shown are of the last list the platform processed: one it is processing, or
// could not process, leaves the people of the one before.
func TestSiteAdAudienceListThePlatformCannotProcess(t *testing.T) {
	d, _ := listed(t)
	segment := int64(fixtures.SegmentActiveID)
	good := d.only(segment)

	d.platform.processing = true
	d.clock.Advance(23 * time.Hour)
	require.NoError(t, d.job(t.Context()))
	row := d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateProcessing, row.State)
	assert.Equal(t, good.LastListAt, row.LastListAt)

	for id := range d.platform.Audiences() {
		d.platform.SetState(id, v1.AdAudienceState_AD_AUDIENCE_STATE_FAILED)
	}
	d.clock.Advance(61 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	row = d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateFailed, row.State)
	assert.Equal(t, good.LastListAt, row.LastListAt)
	assert.Equal(t, good.PeopleSent, row.PeopleSent)

	// Sent again and processed, it is dated when it was sent.
	d.clock.Advance(61 * time.Minute)
	sent := d.clock.Now()
	require.NoError(t, d.job(t.Context()))
	for id := range d.platform.Audiences() {
		d.platform.SetState(id, v1.AdAudienceState_AD_AUDIENCE_STATE_READY)
	}
	d.clock.Advance(61 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	row = d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateReady, row.State)
	require.False(t, row.LastListAt.Null)
	assert.WithinDuration(t, sent, time.Time(row.LastListAt.Value), time.Minute)
}

// A platform that replaces a list in steps is given what it has under way until it is done, and gets no
// other list before that.
func TestSiteAdAudienceReplacedInSteps(t *testing.T) {
	d := newAdDriver(t)
	segment := int64(fixtures.SegmentActiveID)
	_, err := d.turnOn(segment, d.connect())
	require.NoError(t, err)
	d.platform.processing, d.platform.progress = true, "taking in"
	require.NoError(t, d.job(t.Context()))
	d.dueIn(time.Hour)

	// A step was made, so the next may be due soon.
	d.platform.progress = "removing"
	d.clock.Advance(61 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	d.dueIn(10 * time.Minute)
	d.clock.Advance(11 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	d.dueIn(time.Hour)

	// A reading the platform refuses says nothing of what is under way.
	d.platform.Refuse(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED})
	d.clock.Advance(61 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	d.platform.Refuse(nil)
	d.clock.Advance(23 * time.Hour)
	require.NoError(t, d.job(t.Context()))
	assert.Equal(t, []string{"taking in", "removing", "removing", "removing"}, d.platform.passed)
	assert.Equal(t, 1, d.platform.lists)

	for id := range d.platform.Audiences() {
		d.platform.SetState(id, v1.AdAudienceState_AD_AUDIENCE_STATE_READY)
	}
	d.clock.Advance(61 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	assert.Equal(t, siteapi.SiteAdAudienceStateReady, d.only(segment).State)
	// The next list waited for this one, and is due at once.
	d.dueIn(0)
	require.NoError(t, d.job(t.Context()))
	assert.Equal(t, 2, d.platform.lists)
}

func TestSiteAdAudienceOfADeletedWorkspace(t *testing.T) {
	d := newAdDriver(t)
	_, err := d.turnOn(int64(fixtures.SegmentActiveID), d.connect())
	require.NoError(t, err)
	// test writes: deleting the Workspace is the case under test
	_, err = d.owner.SiteWorkspacesDelete(t.Context(), siteapi.SiteWorkspacesDeleteParams{WorkspaceID: d.acme})
	require.NoError(t, err)

	require.NoError(t, d.job(t.Context()))
	assert.Empty(t, d.standing())
}

// A turned-off audience of a deleted Workspace keeps its row: no call is made for it.
func TestSiteAdAudienceTurnedOffOfADeletedWorkspace(t *testing.T) {
	d, turned := listed(t)
	d.turnOff(turned.ID)
	// test writes: deleting the Workspace is the case under test
	_, err := d.owner.SiteWorkspacesDelete(t.Context(), siteapi.SiteWorkspacesDeleteParams{WorkspaceID: d.acme})
	require.NoError(t, err)

	require.NoError(t, d.job(t.Context()))
	standing := d.standing()
	assert.Equal(t, []string{"1"}, standing)
}

// A worker stopped by a deploy says nothing of the platform.
func TestSiteAdAudienceWorkerStoppedMidCall(t *testing.T) {
	d, turned := listed(t)
	d.turnOff(turned.ID)
	due := d.only(int64(fixtures.SegmentActiveID)).NextSyncAt
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	d.platform.duringDelete = stop

	require.ErrorIs(t, d.job(ctx), context.Canceled)
	row := d.only(int64(fixtures.SegmentActiveID))
	assert.True(t, row.Issue.Null)
	assert.Equal(t, due, row.NextSyncAt)

	// The lease is let go, so the next job deletes it at once.
	require.NoError(t, d.job(t.Context()))
	assert.Empty(t, d.list(int64(fixtures.SegmentActiveID)).Items)
}

// A list whose making was never answered is found by its name and deleted.
func TestSiteAdAudienceTurnedOffAfterALostAnswer(t *testing.T) {
	d := newAdDriver(t)
	segment := int64(fixtures.SegmentActiveID)
	turned, err := d.turnOn(segment, d.connect())
	require.NoError(t, err)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	d.platform.during = stop
	require.ErrorIs(t, d.job(ctx), context.Canceled)
	standing := d.standing()
	require.Equal(t, []string{"1"}, standing)

	d.turnOff(turned.ID)
	assert.Equal(t, siteapi.SiteAdAudienceWantedRemoved, d.only(segment).Wanted)
	// The find names the list, and the deletion follows.
	require.NoError(t, d.job(t.Context()))
	d.sweep(time.Minute)
	assert.Empty(t, d.standing())
	assert.Empty(t, d.list(segment).Items)
}

// A list never handed over leaves nothing at the platform, so turning off removes the audience at once.
func TestSiteAdAudienceTurnedOffBeforeItsConnectionCouldBeOpened(t *testing.T) {
	d := newAdDriver(t)
	segment := int64(fixtures.SegmentActiveID)
	account := d.connect()
	// The grant of the test platform ends in the meantime.
	d.clock.Advance(31 * 24 * time.Hour)
	d.owner = d.env.SiteActor(t, fixtures.OwnerJohnEmail)
	turned, err := d.turnOn(segment, account)
	require.NoError(t, err)
	require.NoError(t, d.job(t.Context()))
	row := d.only(segment)
	require.Equal(t, siteapi.SiteAdAudienceIssueConnectionUnavailable, row.Issue.Value)
	assert.False(t, row.ListMayStand)

	d.turnOff(turned.ID)
	assert.Empty(t, d.list(segment).Items)
}

// A list the platform took may hold people before it says that it processed it.
func TestSiteAdAudienceFirstListMayStandBeforeItIsProcessed(t *testing.T) {
	d := newAdDriver(t)
	segment := int64(fixtures.SegmentActiveID)
	d.platform.processing = true
	_, err := d.turnOn(segment, d.connect())
	require.NoError(t, err)
	assert.False(t, d.only(segment).ListMayStand)

	require.NoError(t, d.job(t.Context()))
	row := d.only(segment)
	assert.True(t, row.LastListAt.Null)
	assert.True(t, row.ListMayStand)
}

func TestSiteAdAudienceOneJobAtATime(t *testing.T) {
	d := newAdDriver(t)
	_, err := d.turnOn(int64(fixtures.SegmentActiveID), d.connect())
	require.NoError(t, err)
	d.platform.during = func() { assert.NoError(t, d.job(t.Context())) }

	require.NoError(t, d.job(t.Context()))
	assert.Equal(t, 1, d.platform.lists)
}

// What a Member asks for while a list is sent is kept, and called at once.
func TestSiteAdAudienceSyncedNowWhileItsListIsSent(t *testing.T) {
	d, turned := listed(t)
	segment := int64(fixtures.SegmentActiveID)
	d.clock.Advance(23 * time.Hour)
	d.platform.during = func() { d.syncNow(turned.ID) }

	require.NoError(t, d.job(t.Context()))
	assert.Equal(t, siteapi.SiteAdAudienceStatePending, d.only(segment).State)
	d.dueIn(0)
}

func TestSiteAdAudienceVersionTakenWhileItsListIsSent(t *testing.T) {
	d, turned := listed(t)
	segment := int64(fixtures.SegmentActiveID)
	workspace, segmentID, id := key(d, segment, turned.ID)
	// test writes: a newer version is what is taken
	_, err := d.owner.SiteSegmentsUpdate(t.Context(), &siteapi.SiteUpdateSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(
		testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`),
	)}, siteapi.SiteSegmentsUpdateParams{WorkspaceID: workspace, SegmentID: segmentID})
	require.NoError(t, err)
	d.clock.Advance(23 * time.Hour)
	version := d.version(segment)
	d.platform.during = func() {
		// test writes: taking the version is the operation under test
		_, err := d.owner.SiteAdAudiencesTakeVersion(t.Context(), &siteapi.SiteAdAudienceStatement{SegmentVersion: version, StatementAccepted: true},
			siteapi.SiteAdAudiencesTakeVersionParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id})
		assert.NoError(t, err)
	}

	require.NoError(t, d.job(t.Context()))
	row := d.only(segment)
	assert.Equal(t, version, row.SegmentVersion)
	assert.Equal(t, siteapi.SiteAdAudienceStatePending, row.State)
	d.dueIn(0)
}

func TestSiteAdAudienceHolds(t *testing.T) {
	stopped := func(set func(*ent.ConnectionProviderStateScopedUpdate)) func(*adDriver) {
		return func(d *adDriver) {
			scoped := d.env.DB.Scoped(fixtures.AcmeID)
			account, err := scoped.Connection().Query().Where(connection.ProviderID(integrationstest.AdPlatformID)).OnlyID(d.t.Context())
			require.NoError(d.t, err)
			// test writes: no fixture holds an Ad platform Connection in this state
			update := scoped.ConnectionProviderState().Update().Where(connectionproviderstate.ConnectionID(account))
			set(update)
			n, err := update.Save(d.t.Context())
			require.NoError(d.t, err)
			require.Equal(d.t, 1, n)
		}
	}
	holds := map[string]func(*adDriver){
		"a paused Connection": func(d *adDriver) {
			// test writes: no fixture holds a paused Ad platform Connection
			n, err := d.env.DB.Scoped(fixtures.AcmeID).Connection().Update().
				Where(connection.ProviderID(integrationstest.AdPlatformID)).SetPaused(true).Save(d.t.Context())
			require.NoError(d.t, err)
			require.Equal(d.t, 1, n)
		},
		"stopped settings":    stopped(func(u *ent.ConnectionProviderStateScopedUpdate) { u.SetSettingsStoppedAt(time.Now()) }),
		"refused credentials": stopped(func(u *ent.ConnectionProviderStateScopedUpdate) { u.SetProviderRefusedAt(time.Now()) }),
		"a suspended Workspace": func(d *adDriver) {
			// test writes: suspending the Workspace is the case under test
			_, err := testhelper.Module[*suspension.Suspender](d.env).Suspend(d.t.Context(), fixtures.AcmeID,
				suspension.SuspendInput{By: suspension.System, Reason: "complaint rate"})
			require.NoError(d.t, err)
		},
	}
	for name, hold := range holds {
		t.Run(name, func(t *testing.T) {
			d, _ := listed(t)
			hold(d)
			d.clock.Advance(23 * time.Hour)

			require.NoError(t, d.job(t.Context()))
			d.sweep(time.Minute)
			assert.Equal(t, 1, d.platform.lists)
		})
	}
}

// A suspended Workspace sends no list and still has a turned-off one deleted.
func TestSiteAdAudienceTurnedOffOfASuspendedWorkspace(t *testing.T) {
	d, turned := listed(t)
	d.turnOff(turned.ID)
	// test writes: suspending the Workspace is the case under test
	_, err := testhelper.Module[*suspension.Suspender](d.env).Suspend(t.Context(), fixtures.AcmeID,
		suspension.SuspendInput{By: suspension.System, Reason: "complaint rate"})
	require.NoError(t, err)

	d.sweep(time.Minute)
	assert.Empty(t, d.standing())
}

// A Connection deleted between the reads of its audiences and of itself takes its audiences out of
// the answer.
func TestSiteAdAudienceConnectionGoneBetweenReads(t *testing.T) {
	d, _ := listed(t)
	d.env.Unscoped.Connection.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) { return []*ent.Connection{}, nil })
	}))

	listing := d.list(int64(fixtures.SegmentActiveID))
	assert.Empty(t, listing.Items)
}

// A platform that cannot delete the list before says so beside the state, which is taken all the same.
func TestSiteAdAudienceWhoseListBeforeStays(t *testing.T) {
	d, _ := listed(t)
	segment := int64(fixtures.SegmentActiveID)
	d.platform.processing = true
	d.clock.Advance(23 * time.Hour)
	require.NoError(t, d.job(t.Context()))

	d.platform.beside = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}
	d.clock.Advance(61 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	row := d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateProcessing, row.State)
	assert.Equal(t, siteapi.SiteAdAudienceIssueSetupRequired, row.Issue.Value)
	d.dueIn(time.Hour)

	for id := range d.platform.Audiences() {
		d.platform.SetState(id, v1.AdAudienceState_AD_AUDIENCE_STATE_READY)
	}
	before := row.LastListAt
	d.clock.Advance(61 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	row = d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateReady, row.State)
	assert.Equal(t, siteapi.SiteAdAudienceIssueSetupRequired, row.Issue.Value)
	assert.NotEqual(t, before, row.LastListAt)
	assert.Equal(t, 2, d.platform.lists, "a reading is no reason to send the list again")
}

// A list the platform kept when its audience went is looked for by its name until it is deleted.
func TestSiteAdAudienceGoneWithoutItsList(t *testing.T) {
	d, turned := listed(t)
	segment := int64(fixtures.SegmentActiveID)
	for id := range d.platform.Audiences() {
		d.platform.Drop(id)
	}
	d.platform.beside = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}
	d.clock.Advance(23 * time.Hour)
	require.NoError(t, d.job(t.Context()))
	row := d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateMissing, row.State)
	assert.True(t, row.ListMayStand)
	d.dueIn(24 * time.Hour)

	// It is looked for while the audience is wanted too, and no list is sent.
	d.clock.Advance(25 * time.Hour)
	require.NoError(t, d.job(t.Context()))
	row = d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateMissing, row.State)
	assert.Equal(t, siteapi.SiteAdAudienceIssueSetupRequired, row.Issue.Value)
	assert.Empty(t, d.standing())

	d.turnOff(turned.ID)
	require.NoError(t, d.job(t.Context()))
	row = d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceWantedRemoved, row.Wanted)
	assert.Equal(t, siteapi.SiteAdAudienceIssueSetupRequired, row.Issue.Value)
	d.dueIn(24 * time.Hour)

	d.platform.beside = nil
	d.clock.Advance(25 * time.Hour)
	require.NoError(t, d.job(t.Context()))
	assert.Empty(t, d.list(segment).Items)
}

func TestSiteAdAudienceGoneWhoseListIsDeletedLater(t *testing.T) {
	d, _ := listed(t)
	segment := int64(fixtures.SegmentActiveID)
	for id := range d.platform.Audiences() {
		d.platform.Drop(id)
	}
	d.platform.beside = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}
	d.clock.Advance(23 * time.Hour)
	require.NoError(t, d.job(t.Context()))
	d.dueIn(time.Hour)

	d.platform.beside = nil
	d.clock.Advance(61 * time.Minute)
	require.NoError(t, d.job(t.Context()))
	row := d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateMissing, row.State)
	assert.True(t, row.Issue.Null)
	assert.False(t, row.ListMayStand)
	assert.True(t, row.NextSyncAt.Null, "a Member turns it on again")
}

func TestSiteAdAudienceTooSmallWhoseListStays(t *testing.T) {
	d := newAdDriver(t)
	d.platform.beside = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}
	_, err := d.turnOn(103, d.connect())
	require.NoError(t, err)
	d.work()
	row := d.only(103)
	assert.Equal(t, siteapi.SiteAdAudienceStateTooSmall, row.State)
	assert.True(t, row.ListMayStand)
	require.False(t, row.NextSyncAt.Null)
	assert.WithinDuration(t, d.clock.Now().Add(time.Hour), time.Time(row.NextSyncAt.Value), time.Minute)
}
