package site_test

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
)

// Each test runs the job of one Ad audience of Adreach once, from the state its fixture row has, against a platform
// that holds the list 1 when the row names it (fixtures/ad_audiences.yml).

const (
	adAudiencePending    = adaudiencestate.StatePending
	adAudienceProcessing = adaudiencestate.StateProcessing
	adAudienceReady      = adaudiencestate.StateReady
	adAudienceTooSmall   = adaudiencestate.StateTooSmall
	adAudienceFailed     = adaudiencestate.StateFailed
	adAudienceMissing    = adaudiencestate.StateMissing
)

// sync runs the job of the Ad audience.
func (e *reachEnv) sync(ctx context.Context, workspaceID, audienceID int64) error {
	ctx = providerexecutor.InWorkers(ctx, jobkind.QueueAdAudiences, jobs.Queues()[jobkind.QueueAdAudiences].MaxWorkers)
	// test writes: the job is the operation under test
	return testhelper.Module[*adaudiences.Module](e.TestEnv).Sync(ctx, scoped.New(e.DB, workspaceID), audienceID)
}

// holds gives the platform the list 1 under the name of the Ad audience, with two people who are in no fixture.
func (e *reachEnv) holds(t *testing.T, name string) {
	t.Helper()
	response, err := e.platform.AdPlatform.ReplaceAdAudience(t.Context(), &v1.AdAudienceTarget{
		Name: name, Account: &v1.Account{Access: &v1.Account_Oauth{Oauth: &v1.OAuthAccess{AccessToken: "fixture-ad-access"}}},
	}, integrations.AdAudienceList(func(yield func(*v1.AdAudienceMember, error) bool) {
		_ = yield(&v1.AdAudienceMember{Email: "first@before.test"}, nil) && yield(&v1.AdAudienceMember{Email: "second@before.test"}, nil)
	}))
	require.NoError(t, err)
	require.Equal(t, "1", response.GetExternalId())
}

// dueIn fails unless the next call of the row is due that long after now.
func (e *reachEnv) dueIn(t *testing.T, wait time.Duration, next *time.Time) {
	t.Helper()
	require.NotNil(t, next, "a call is due")
	assert.WithinDuration(t, e.clock.Now().Add(wait), *next, time.Minute)
}

func adIssue(kind v1.IssueKind) *v1.Issue { return &v1.Issue{Kind: kind} }

func adThrottle(wait time.Duration) *v1.Issue {
	return &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(wait)}
}

// Sue is suppressed and Una left everything, so neither is passed on. An Unsubscribe of one source, as Tom's of the
// Broadcasts, says nothing of ads.
func TestAdAudienceSyncSendsTheFirstList(t *testing.T) {
	env := newReachEnv(t)

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachPendingID)

	require.NoError(t, err)
	assert.Equal(t, []string{"Readers adreach pending: ivy@adreach.test nora@adreach.test omar@adreach.test tom@adreach.test"}, env.platform.taken)
	row := env.audience(t, fixtures.AdAudienceAdreachPendingID)
	assert.Equal(t, adAudienceReady, row.PlatformState)
	assert.Equal(t, adaudiencestate.CallAnswered, row.CallState)
	assert.Equal(t, "1", row.ExternalID)
	assert.Equal(t, int64(4), row.PeopleSent)
	assert.WithinDuration(t, env.clock.Now(), *row.LastListAt, time.Minute)
	assert.Empty(t, row.Issue)
	env.dueIn(t, 22*time.Hour, row.NextSyncAt)
}

// The list is of the pinned version, everyone, although the Segment has a newer one, and takes the place of the list
// that stands.
func TestAdAudienceSyncReplacesTheListByThePinnedVersion(t *testing.T) {
	env := newReachEnv(t)
	env.holds(t, "Readers adreach ready")

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachReadyID)

	require.NoError(t, err)
	assert.Equal(t, []string{"Readers adreach ready: ivy@adreach.test nora@adreach.test omar@adreach.test tom@adreach.test"}, env.platform.taken)
	standing := env.platform.Audiences()
	assert.Equal(t, []string{"1"}, lo.Keys(standing), "the list is replaced, not made anew")
	row := env.audience(t, fixtures.AdAudienceAdreachReadyID)
	assert.WithinDuration(t, env.clock.Now(), *row.LastListAt, time.Minute)
	env.dueIn(t, 22*time.Hour, row.NextSyncAt)
}

func TestAdAudienceSyncSendsTheListOfAnArchivedSegment(t *testing.T) {
	env := newReachEnv(t)
	env.holds(t, "Readers adreach ofarchived")

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachOfArchivedID)

	require.NoError(t, err)
	assert.Equal(t, []string{"Readers adreach ofarchived: ivy@adreach.test nora@adreach.test omar@adreach.test tom@adreach.test"}, env.platform.taken)
}

// A list the platform could not process is sent again, and dated when it was sent.
func TestAdAudienceSyncSendsAFailedListAgain(t *testing.T) {
	env := newReachEnv(t)
	env.holds(t, "Readers adreach failed")

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachFailedID)

	require.NoError(t, err)
	row := env.audience(t, fixtures.AdAudienceAdreachFailedID)
	assert.Equal(t, adAudienceReady, row.PlatformState)
	assert.WithinDuration(t, env.clock.Now(), *row.LastListAt, time.Minute)
	assert.Equal(t, []string{"Readers adreach failed: ivy@adreach.test nora@adreach.test omar@adreach.test tom@adreach.test"}, env.platform.taken)
}

func TestAdAudienceSyncMakesNoCallBeforeOneIsDue(t *testing.T) {
	env := newReachEnv(t)

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachRestingID)

	require.NoError(t, err)
	assert.Equal(t, 0, env.platform.lists)
	row := env.audience(t, fixtures.AdAudienceAdreachRestingID)
	assert.WithinDuration(t, env.FixturesNow().Add(20*time.Hour), *row.NextSyncAt, time.Minute)
}

// Too few people: the platform keeps no list, unless it says beside the state that one stays.
func TestAdAudienceSyncOfTooFewPeople(t *testing.T) {
	for name, tc := range map[string]struct {
		beside *v1.Issue
		call   adaudiencestate.Call
		issue  *adaudiencestate.Issue
		wait   time.Duration
	}{
		"and no list stays":           {nil, adaudiencestate.CallAnswered, nil, 22 * time.Hour},
		"and the list before it does": {adIssue(v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE), adaudiencestate.CallUnanswered, new(adaudiencestate.IssueUnavailable), time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.holds(t, "Readers adreach small")
			env.clock.Set(env.FixturesNow().Add(21 * time.Hour))
			env.platform.beside = tc.beside

			err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachSmallID)

			require.NoError(t, err)
			row := env.audience(t, fixtures.AdAudienceAdreachSmallID)
			assert.Equal(t, adAudienceTooSmall, row.PlatformState)
			assert.Empty(t, row.LastListAt)
			assert.Equal(t, int64(0), row.PeopleSent)
			assert.Equal(t, tc.call, row.CallState)
			assert.Equal(t, tc.issue, row.Issue)
			env.dueIn(t, tc.wait, row.NextSyncAt)
		})
	}
}

// A refused list is tried again in an hour, and a refused deletion daily. A throttle the platform answers is a failure
// as any other, not a call put off: that would read and send the whole list again every half minute. It is waited for
// as long as the platform asks.
func TestAdAudienceSyncKeepsWhatThePlatformRefuses(t *testing.T) {
	const list, deletion = fixtures.AdAudienceAdreachReadyID, fixtures.AdAudienceAdreachRemovedID
	for name, tc := range map[string]struct {
		audience int64
		refusal  *v1.Issue
		issue    adaudiencestate.Issue
		wait     time.Duration
	}{
		"a list without permission":      {list, adIssue(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED), adaudiencestate.IssuePermissionDenied, time.Hour},
		"a list it cannot take":          {list, adIssue(v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED), adaudiencestate.IssueRequestRefused, time.Hour},
		"a throttled list":               {list, adIssue(v1.IssueKind_ISSUE_KIND_THROTTLED), adaudiencestate.IssueUnavailable, time.Hour},
		"a list throttled for longer":    {list, adThrottle(3 * time.Hour), adaudiencestate.IssueUnavailable, 3 * time.Hour},
		"a deletion without permission":  {deletion, adIssue(v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED), adaudiencestate.IssuePermissionDenied, 24 * time.Hour},
		"a throttled deletion of a list": {deletion, adIssue(v1.IssueKind_ISSUE_KIND_THROTTLED), adaudiencestate.IssueUnavailable, 24 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			before := env.audience(t, tc.audience)
			env.holds(t, before.Name)
			env.platform.Refuse(tc.refusal)

			err := env.sync(t.Context(), fixtures.AdreachID, tc.audience)

			require.NoError(t, err)
			row := env.audience(t, tc.audience)
			assert.Equal(t, &tc.issue, row.Issue)
			env.dueIn(t, tc.wait, row.NextSyncAt)
			assert.Equal(t, before.WantedState, row.WantedState)
			assert.Equal(t, before.PlatformState, row.PlatformState)
			assert.Equal(t, before.LastListAt, row.LastListAt)
			assert.Equal(t, "1", row.ExternalID)
		})
	}
}

// The date and the count shown are of the last list the platform processed: one it is processing leaves the people of
// the one before.
func TestAdAudienceSyncOfAListThePlatformProcesses(t *testing.T) {
	for name, tc := range map[string]struct {
		beside *v1.Issue
		issue  *adaudiencestate.Issue
		wait   time.Duration
	}{
		"is read in an hour":              {nil, nil, time.Hour},
		"is read when a throttle is over": {adThrottle(3 * time.Hour), new(adaudiencestate.IssueUnavailable), 3 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.holds(t, "Readers adreach ready")
			env.platform.processing, env.platform.beside = true, tc.beside
			before := env.audience(t, fixtures.AdAudienceAdreachReadyID)

			err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachReadyID)

			require.NoError(t, err)
			row := env.audience(t, fixtures.AdAudienceAdreachReadyID)
			assert.Equal(t, adAudienceProcessing, row.PlatformState)
			assert.Equal(t, before.LastListAt, row.LastListAt)
			assert.Equal(t, before.PeopleSent, row.PeopleSent)
			assert.WithinDuration(t, env.clock.Now(), *row.SentAt, time.Minute)
			assert.Equal(t, new(int64(4)), row.SentPeople)
			assert.Equal(t, tc.issue, row.Issue)
			env.dueIn(t, tc.wait, row.NextSyncAt)
		})
	}
}

// A list the platform took may hold people before it says that it processed it, so its id is kept.
func TestAdAudienceSyncOfAFirstListThePlatformProcesses(t *testing.T) {
	env := newReachEnv(t)
	env.platform.processing, env.platform.progress = true, "taking in"

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachPendingID)

	require.NoError(t, err)
	row := env.audience(t, fixtures.AdAudienceAdreachPendingID)
	assert.Equal(t, adAudienceProcessing, row.PlatformState)
	assert.Equal(t, "1", row.ExternalID)
	assert.Equal(t, "taking in", row.Progress)
	assert.Empty(t, row.LastListAt)
	env.dueIn(t, time.Hour, row.NextSyncAt)
}

// While the platform processes a list its state is read, and no other list is sent. The row's list was sent when the
// fixtures were loaded, to two people, and the last one processed a day before, to four. A list processed is dated when
// it was sent, and the next is due 22 hours after that. A platform that cannot delete the list before says so beside
// the state, which is taken all the same.
func TestAdAudienceSyncReadsAListBeingProcessed(t *testing.T) {
	setup := adIssue(v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED)
	for name, tc := range map[string]struct {
		says   v1.AdAudienceState
		beside *v1.Issue
		state  adaudiencestate.State
		issue  *adaudiencestate.Issue
		people int64
		listed time.Duration
		wait   time.Duration
	}{
		"that is ready":                       {v1.AdAudienceState_AD_AUDIENCE_STATE_READY, nil, adAudienceReady, nil, 2, 0, 20*time.Hour + 30*time.Minute},
		"that is ready beside the one before": {v1.AdAudienceState_AD_AUDIENCE_STATE_READY, setup, adAudienceReady, new(adaudiencestate.IssueSetupRequired), 2, 0, 20*time.Hour + 30*time.Minute},
		"that failed":                         {v1.AdAudienceState_AD_AUDIENCE_STATE_FAILED, nil, adAudienceFailed, nil, 4, -24 * time.Hour, time.Hour},
		"that is not over":                    {v1.AdAudienceState_AD_AUDIENCE_STATE_PROCESSING, nil, adAudienceProcessing, nil, 4, -24 * time.Hour, time.Hour},
		"that is not over beside the one before": {
			v1.AdAudienceState_AD_AUDIENCE_STATE_PROCESSING, setup, adAudienceProcessing, new(adaudiencestate.IssueSetupRequired), 4, -24 * time.Hour, time.Hour,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.holds(t, "Readers adreach processing")
			env.platform.SetState("1", tc.says)
			env.platform.beside = tc.beside

			err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachProcessingID)

			require.NoError(t, err)
			assert.Equal(t, 0, env.platform.lists, "a reading is no reason to send the list again")
			row := env.audience(t, fixtures.AdAudienceAdreachProcessingID)
			assert.Equal(t, tc.state, row.PlatformState)
			assert.Equal(t, tc.issue, row.Issue)
			assert.Equal(t, tc.people, row.PeopleSent)
			assert.WithinDuration(t, env.FixturesNow().Add(tc.listed), *row.LastListAt, time.Minute)
			env.dueIn(t, tc.wait, row.NextSyncAt)
		})
	}
}

// A platform that replaces a list in steps is given what it has under way until it is done, and gets no other list
// before that, although the row's was sent more than a day ago. A step made means that the next may be due soon, and a
// reading the platform refuses says nothing of what is under way.
func TestAdAudienceSyncReadsAListReplacedInSteps(t *testing.T) {
	const processing, ready = v1.AdAudienceState_AD_AUDIENCE_STATE_PROCESSING, v1.AdAudienceState_AD_AUDIENCE_STATE_READY
	for name, tc := range map[string]struct {
		says     v1.AdAudienceState
		progress string
		refusal  *v1.Issue
		state    adaudiencestate.State
		kept     string
		wait     time.Duration
	}{
		"at the same step":      {processing, "taking in", nil, adAudienceProcessing, "taking in", time.Hour},
		"at the next step":      {processing, "removing", nil, adAudienceProcessing, "removing", 10 * time.Minute},
		"that it does not tell": {processing, "removing", adIssue(v1.IssueKind_ISSUE_KIND_THROTTLED), adAudienceProcessing, "taking in", time.Hour},
		"that is done, so the list that waited is due at once": {ready, "", nil, adAudienceReady, "", 0},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.holds(t, "Readers adreach underway")
			env.platform.SetState("1", tc.says)
			env.platform.progress = tc.progress
			env.platform.Refuse(tc.refusal)

			err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachUnderwayID)

			require.NoError(t, err)
			assert.Equal(t, []string{"taking in"}, env.platform.passed)
			assert.Equal(t, 0, env.platform.lists)
			row := env.audience(t, fixtures.AdAudienceAdreachUnderwayID)
			assert.Equal(t, tc.state, row.PlatformState)
			assert.Equal(t, tc.kept, row.Progress)
			env.dueIn(t, tc.wait, row.NextSyncAt)
		})
	}
}

// An audience deleted at the platform stops, until a Member turns it on again.
func TestAdAudienceSyncOfAnAudienceDeletedAtThePlatform(t *testing.T) {
	env := newReachEnv(t)

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachReadyID)

	require.NoError(t, err)
	row := env.audience(t, fixtures.AdAudienceAdreachReadyID)
	assert.Equal(t, adAudienceMissing, row.PlatformState)
	assert.Equal(t, adaudiencestate.CallAnswered, row.CallState)
	assert.Empty(t, row.ExternalID)
	assert.Empty(t, row.LastListAt)
	assert.Empty(t, row.NextSyncAt)
	assert.Empty(t, row.Issue)
}

// A list the platform kept when its audience went may stand there, so the calls look for it by its name.
func TestAdAudienceSyncOfAnAudienceGoneWithoutItsList(t *testing.T) {
	for name, tc := range map[string]struct {
		beside v1.IssueKind
		issue  adaudiencestate.Issue
		wait   time.Duration
	}{
		"that the platform cannot delete":     {v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, adaudiencestate.IssueSetupRequired, 24 * time.Hour},
		"that the platform cannot delete now": {v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE, adaudiencestate.IssueUnavailable, time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.platform.beside = adIssue(tc.beside)

			err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachReadyID)

			require.NoError(t, err)
			row := env.audience(t, fixtures.AdAudienceAdreachReadyID)
			assert.Equal(t, adAudienceMissing, row.PlatformState)
			assert.Equal(t, adaudiencestate.CallUnanswered, row.CallState, "a list may stand")
			assert.Equal(t, &tc.issue, row.Issue)
			env.dueIn(t, tc.wait, row.NextSyncAt)
		})
	}
}

// The list is looked for while the audience is wanted and once it is turned off, and none is sent.
func TestAdAudienceSyncLooksForAListThatStaysAgain(t *testing.T) {
	for name, audienceID := range map[string]int64{
		"of an audience that is wanted": fixtures.AdAudienceAdreachLeftoverID,
		"of one that is turned off":     fixtures.AdAudienceAdreachUnfoundID,
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.platform.beside = adIssue(v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED)
			before := env.audience(t, audienceID)

			err := env.sync(t.Context(), fixtures.AdreachID, audienceID)

			require.NoError(t, err)
			row := env.audience(t, audienceID)
			assert.Equal(t, before.PlatformState, row.PlatformState)
			assert.Equal(t, before.WantedState, row.WantedState)
			assert.Equal(t, adaudiencestate.CallUnanswered, row.CallState)
			assert.Equal(t, new(adaudiencestate.IssueSetupRequired), row.Issue)
			env.dueIn(t, 24*time.Hour, row.NextSyncAt)
			standing := env.platform.Audiences()
			assert.Empty(t, standing)
		})
	}
}

func TestAdAudienceSyncEndsTheSearchForAListThatIsGone(t *testing.T) {
	env := newReachEnv(t)

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachLeftoverID)

	require.NoError(t, err)
	row := env.audience(t, fixtures.AdAudienceAdreachLeftoverID)
	assert.Equal(t, adAudienceMissing, row.PlatformState)
	assert.Equal(t, adaudiencestate.CallAnswered, row.CallState)
	assert.Empty(t, row.Issue)
	assert.Empty(t, row.NextSyncAt, "a Member turns it on again")
}

func TestAdAudienceSyncDeletesTheListOfATurnedOffAudience(t *testing.T) {
	env := newReachEnv(t)
	env.holds(t, "Readers adreach removed")

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachRemovedID)

	require.NoError(t, err)
	standing := env.platform.Audiences()
	assert.Empty(t, standing)
	stored := env.audiencesOf(t, fixtures.ConnectionAdreachRemovedID)
	assert.Empty(t, stored)
}

// A list whose making was never answered is found by its name, and the deletion follows at once.
func TestAdAudienceSyncFindsTheListOfALostAnswer(t *testing.T) {
	env := newReachEnv(t)
	env.holds(t, "Readers adreach unfound")

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachUnfoundID)

	require.NoError(t, err)
	stored := env.audiencesOf(t, fixtures.ConnectionAdreachUnfoundID)
	assert.Empty(t, stored, "the stub keeps no list of nobody, so the find deleted it")
	standing := env.platform.Audiences()
	assert.Empty(t, standing)
}

// A list handed over and never answered may stand at the platform under a name alone.
func TestAdAudienceSyncStoppedWhileItsListIsSent(t *testing.T) {
	env := newReachEnv(t)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	env.platform.during = stop

	err := env.sync(ctx, fixtures.AdreachID, fixtures.AdAudienceAdreachPendingID)

	require.ErrorIs(t, err, context.Canceled)
	standing := env.platform.Audiences()
	assert.Equal(t, []string{"1"}, lo.Keys(standing))
	row := env.audience(t, fixtures.AdAudienceAdreachPendingID)
	assert.Equal(t, adaudiencestate.CallUnanswered, row.CallState)
	assert.Empty(t, row.ExternalID)
	assert.Empty(t, row.LeaseEndsAt)
}

// A worker stopped by a deploy says nothing of the platform. The lease is let go, so the next job deletes the list at
// once.
func TestAdAudienceSyncStoppedWhileItsListIsDeleted(t *testing.T) {
	env := newReachEnv(t)
	env.holds(t, "Readers adreach removed")
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	env.platform.duringDelete = stop
	before := env.audience(t, fixtures.AdAudienceAdreachRemovedID)

	err := env.sync(ctx, fixtures.AdreachID, fixtures.AdAudienceAdreachRemovedID)

	require.ErrorIs(t, err, context.Canceled)
	row := env.audience(t, fixtures.AdAudienceAdreachRemovedID)
	assert.Empty(t, row.Issue)
	assert.Equal(t, before.NextSyncAt, row.NextSyncAt)
	assert.Empty(t, row.LeaseEndsAt)
}

// A call that reached no executor is put off, and shows once it is an hour overdue.
func TestAdAudienceSyncNotHandedOver(t *testing.T) {
	for name, tc := range map[string]struct {
		overdue time.Duration
		issue   *adaudiencestate.Issue
	}{
		"half an hour late": {30 * time.Minute, nil},
		"an hour late":      {time.Hour, new(adaudiencestate.IssueUnavailable)},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			before := env.audience(t, fixtures.AdAudienceAdreachReadyID)
			env.clock.Set(before.NextSyncAt.Add(tc.overdue))
			free := env.OccupyProvider(t, integrationstest.AdPlatformID, adaudiences.SyncArgs{})
			defer free()

			err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachReadyID)

			_, held := providerexecutor.Postponed(err)
			assert.True(t, held)
			row := env.audience(t, fixtures.AdAudienceAdreachReadyID)
			assert.Equal(t, tc.issue, row.Issue)
			assert.Equal(t, before.NextSyncAt, row.NextSyncAt)
			assert.Equal(t, 0, env.platform.lists)
		})
	}
}

// A list that no grant could open was never handed over, so nothing stands at the platform.
func TestAdAudienceSyncOfAConnectionWhoseGrantEnded(t *testing.T) {
	env := newReachEnv(t)

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachExpiredID)

	require.NoError(t, err)
	row := env.audience(t, fixtures.AdAudienceAdreachExpiredID)
	assert.Equal(t, new(adaudiencestate.IssueConnectionUnavailable), row.Issue)
	assert.Equal(t, adaudiencestate.CallAnswered, row.CallState)
	assert.Empty(t, row.ExternalID)
	env.dueIn(t, time.Hour, row.NextSyncAt)
}

// A Connection that takes no calls holds every one, a suspended Workspace holds its lists, and a deleted one its
// deletions too: its audience keeps the row.
func TestAdAudienceSyncIsHeld(t *testing.T) {
	for name, tc := range map[string]struct{ workspace, audience int64 }{
		"by a paused Connection":                      {fixtures.AdreachID, fixtures.AdAudienceAdreachPausedID},
		"by a Connection of stopped settings":         {fixtures.AdreachID, fixtures.AdAudienceAdreachStoppedID},
		"by a Connection of refused credentials":      {fixtures.AdreachID, fixtures.AdAudienceAdreachRefusedID},
		"by a suspended Workspace":                    {fixtures.AdbarredID, fixtures.AdAudienceAdbarredWantedID},
		"by a deleted Workspace":                      {fixtures.AdgoneID, fixtures.AdAudienceAdgoneWantedID},
		"by a deleted Workspace, of a turned-off one": {fixtures.AdgoneID, fixtures.AdAudienceAdgoneRemovedID},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			before := env.audience(t, tc.audience)
			env.holds(t, before.Name)

			err := env.sync(t.Context(), tc.workspace, tc.audience)

			require.NoError(t, err)
			assert.Equal(t, 0, env.platform.lists)
			standing := env.platform.Audiences()
			assert.Equal(t, []string{"1"}, lo.Keys(standing))
			row := env.audience(t, tc.audience)
			assert.Equal(t, before.String(), row.String())
		})
	}
}

// A suspended Workspace sends no list and still has a turned-off one deleted.
func TestAdAudienceSyncDeletesATurnedOffListOfASuspendedWorkspace(t *testing.T) {
	env := newReachEnv(t)
	env.holds(t, "Readers adbarred removed")

	err := env.sync(t.Context(), fixtures.AdbarredID, fixtures.AdAudienceAdbarredRemovedID)

	require.NoError(t, err)
	standing := env.platform.Audiences()
	assert.Empty(t, standing)
}

// The sweep queues what is due and nothing holds, as TestAdAudienceSyncIsHeld has it.
func TestAdAudiencesDue(t *testing.T) {
	env := newReachEnv(t)

	due, err := testhelper.Module[*adaudiences.Module](env.TestEnv).Due(t.Context(), env.Unscoped)

	require.NoError(t, err)
	ids := lo.FilterMap(due, func(d adaudiences.Due, _ int) (int64, bool) {
		return d.AdAudienceID, d.WorkspaceID == fixtures.AdreachID || d.WorkspaceID == fixtures.AdbarredID || d.WorkspaceID == fixtures.AdgoneID
	})
	assert.ElementsMatch(t, []int64{
		fixtures.AdAudienceAdreachPendingID, fixtures.AdAudienceAdreachReadyID, fixtures.AdAudienceAdreachProcessingID,
		fixtures.AdAudienceAdreachUnderwayID, fixtures.AdAudienceAdreachFailedID, fixtures.AdAudienceAdreachLeftoverID,
		fixtures.AdAudienceAdreachRemovedID, fixtures.AdAudienceAdreachUnfoundID, fixtures.AdAudienceAdreachExpiredID,
		fixtures.AdAudienceAdreachOfArchivedID, fixtures.AdAudienceAdreachTaggedID, fixtures.AdAudienceAdbarredRemovedID,
	}, ids)
}

func TestAdAudienceSyncRunsOneJobAtATime(t *testing.T) {
	env := newReachEnv(t)
	var beside error
	env.platform.during = func() { beside = env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachPendingID) }

	err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachPendingID)

	require.NoError(t, err)
	require.NoError(t, beside)
	assert.Equal(t, []string{"Readers adreach pending: ivy@adreach.test nora@adreach.test omar@adreach.test tom@adreach.test"}, env.platform.taken)
}

// What a Member asks for while a list is sent is kept, and called at once.
func TestAdAudienceSyncKeepsWhatAMemberChangedMeanwhile(t *testing.T) {
	const (
		workspace = siteapi.EntityID("4200500")
		segment   = siteapi.EntityID("4200500")
	)
	audience := eid(fixtures.AdAudienceAdreachReadyID)
	for name, tc := range map[string]struct {
		meanwhile func(ctx context.Context, rose *siteapi.Client) error
		wanted    adaudiencestate.Wanted
		state     adaudiencestate.State
		version   int64
	}{
		"a list asked for now": {func(ctx context.Context, rose *siteapi.Client) error {
			_, err := rose.SiteAdAudiencesSync(ctx, siteapi.SiteAdAudiencesSyncParams{WorkspaceID: workspace, SegmentID: segment, AdAudienceID: audience})
			return err
		}, adaudiencestate.WantedOn, adAudiencePending, fixtures.SegmentVersionAdreachReadersFirstID},
		"a newer version": {func(ctx context.Context, rose *siteapi.Client) error {
			_, err := rose.SiteAdAudiencesTakeVersion(ctx, &siteapi.SiteAdAudienceStatement{SegmentVersion: 2, StatementAccepted: true},
				siteapi.SiteAdAudiencesTakeVersionParams{WorkspaceID: workspace, SegmentID: segment, AdAudienceID: audience})
			return err
		}, adaudiencestate.WantedOn, adAudiencePending, fixtures.SegmentVersionAdreachReadersSecondID},
		"the audience turned off": {func(ctx context.Context, rose *siteapi.Client) error {
			return rose.SiteAdAudiencesTurnOff(ctx, siteapi.SiteAdAudiencesTurnOffParams{WorkspaceID: workspace, SegmentID: segment, AdAudienceID: audience})
		}, adaudiencestate.WantedRemoved, adAudienceReady, fixtures.SegmentVersionAdreachReadersFirstID},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			env.holds(t, "Readers adreach ready")
			rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
			var changed error
			// test writes: the Member's change is made during the call, which is the rule under test
			env.platform.during = func() { changed = tc.meanwhile(t.Context(), rose) }

			err := env.sync(t.Context(), fixtures.AdreachID, fixtures.AdAudienceAdreachReadyID)

			require.NoError(t, err)
			require.NoError(t, changed)
			row := env.audience(t, fixtures.AdAudienceAdreachReadyID)
			assert.Equal(t, tc.wanted, row.WantedState)
			assert.Equal(t, tc.state, row.PlatformState)
			assert.Equal(t, tc.version, row.SegmentVersionID)
			assert.WithinDuration(t, env.clock.Now(), *row.LastListAt, time.Minute, "the list sent is one the app knows")
			env.dueIn(t, 0, row.NextSyncAt)
		})
	}
}
