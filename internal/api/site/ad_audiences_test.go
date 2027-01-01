package site_test

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/connection"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// processingPlatform is the AdPlatform that takes a list and is still processing it when it answers.
type processingPlatform struct {
	*integrationstest.AdPlatform

	processing bool
	// beside is an issue answered beside the state of an audience.
	beside *v1.Issue
	// progress is what is under way beside a list being processed, and passed what the readings were given.
	progress string
	passed   []string
	// during and duringDelete run once while the platform is taking a list, or a deletion. A call whose
	// context they end gets no answer, as of a worker stopped mid-call: the platform has done it all the
	// same.
	during, duringDelete func()
	lists                int
	// taken are the lists it was sent, each as the name of its audience and the addresses of its people.
	taken []string
	// duringRead runs once while the platform is reading its spend, as during, and periods are the days each
	// read asked for.
	duringRead func()
	periods    []string
}

func (p *processingPlatform) Provider() integrations.Provider {
	provider := p.AdPlatform.Provider()
	provider.AdAudiences, provider.AdSpend, provider.OAuth, provider.Connection = p, p, p, p
	return provider
}

// known is the account under the one id that the AdPlatform knows, so that each Connection of the fixtures has an
// account of its own.
func known(account *v1.Account) *v1.Account {
	own := proto.CloneOf(account)
	if own != nil {
		own.Id = integrationstest.AdPlatformAccount
	}
	return own
}

func (p *processingPlatform) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	own := proto.CloneOf(req)
	own.Account = known(req.GetAccount())
	return p.AdPlatform.OAuth(ctx, own)
}

func (p *processingPlatform) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	own := proto.CloneOf(req)
	own.Account = known(req.GetAccount())
	response, err := p.AdPlatform.CheckConnection(ctx, own)
	if response.GetAccountId() != "" {
		response.AccountId = req.GetAccount().GetId()
	}
	return response, err
}

func (p *processingPlatform) ReadAdSpend(ctx context.Context, req *v1.ReadAdSpendRequest) (*v1.ReadAdSpendResponse, error) {
	p.periods = append(p.periods, req.GetFirstDay()+" "+req.GetLastDay())
	own := proto.CloneOf(req)
	own.Account = known(req.GetAccount())
	response, err := p.AdPlatform.ReadAdSpend(ctx, own)
	run(&p.duringRead)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return response, err
}

func (p *processingPlatform) ReplaceAdAudience(ctx context.Context, target *v1.AdAudienceTarget, members integrations.AdAudienceList) (*v1.ReplaceAdAudienceResponse, error) {
	p.lists++
	var emails []string
	response, err := p.AdPlatform.ReplaceAdAudience(ctx, target, func(yield func(*v1.AdAudienceMember, error) bool) {
		for member, err := range members {
			emails = append(emails, member.GetEmail())
			if !yield(member, err) {
				return
			}
		}
	})
	slices.Sort(emails)
	p.taken = append(p.taken, target.GetName()+": "+strings.Join(emails, " "))
	run(&p.during)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if p.processing && err == nil && response.GetExternalId() != "" && response.GetIssue().GetKind() == v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		response.State, response.Progress = v1.AdAudienceState_AD_AUDIENCE_STATE_PROCESSING, p.progress
		p.SetState(response.GetExternalId(), v1.AdAudienceState_AD_AUDIENCE_STATE_PROCESSING)
	}
	if err == nil && response.GetState() != v1.AdAudienceState_AD_AUDIENCE_STATE_UNSPECIFIED {
		response.Issue = p.beside
	}
	return response, err
}

func (p *processingPlatform) ReadAdAudience(ctx context.Context, req *v1.ReadAdAudienceRequest) (*v1.ReadAdAudienceResponse, error) {
	p.passed = append(p.passed, req.GetProgress())
	response, err := p.AdPlatform.ReadAdAudience(ctx, req)
	if err == nil && response.GetState() != v1.AdAudienceState_AD_AUDIENCE_STATE_UNSPECIFIED {
		response.Issue = p.beside
	}
	if response.GetState() == v1.AdAudienceState_AD_AUDIENCE_STATE_PROCESSING {
		response.Progress = p.progress
	}
	return response, err
}

func (p *processingPlatform) DeleteAdAudience(ctx context.Context, req *v1.DeleteAdAudienceRequest) (*v1.DeleteAdAudienceResponse, error) {
	response, err := p.AdPlatform.DeleteAdAudience(ctx, req)
	run(&p.duringDelete)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return response, err
}

// run calls the hook, once.
func run(hook *func()) {
	if once := *hook; once != nil {
		*hook = nil
		once()
	}
}

// adPlatformApps is the Instance's OAuth app of the AdPlatform.
func adPlatformApps() config.ProviderOAuthApps {
	return config.ProviderOAuthApps{providers.ID(integrationstest.AdPlatformID): {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
}

// reachEnv is an Instance over the Ad platform of a test, whose clock is an hour and a half after the fixtures were
// loaded: what the Ad audiences of Adreach have due is due then for half an hour.
type reachEnv struct {
	*testhelper.TestEnv

	clock    *testhelper.Clock
	platform *processingPlatform
}

func newReachEnv(t *testing.T) *reachEnv {
	t.Helper()
	platform := &processingPlatform{AdPlatform: &integrationstest.AdPlatform{}}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithEmbeddedProvider(platform.Provider()),
		testhelper.WithConfig(func(cfg *config.Config) { cfg.ProviderOAuthApps = adPlatformApps() }))
	clock.Set(env.FixturesNow().Add(90 * time.Minute))
	return &reachEnv{TestEnv: env, clock: clock, platform: platform}
}

// audience is the stored Ad audience.
func (e *reachEnv) audience(t *testing.T, id int64) *ent.AdAudience {
	t.Helper()
	row, err := e.Unscoped.AdAudience.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// audiencesOf are the ids of the stored Ad audiences of the Connection.
func (e *reachEnv) audiencesOf(t *testing.T, connectionID int64) []int64 {
	t.Helper()
	ids, err := e.Unscoped.AdAudience.Query().Where(adaudience.ConnectionID(connectionID)).Order(ent.Asc(adaudience.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// callsQueued are the Ad audiences that a call of the platform is queued for.
func (e *reachEnv) callsQueued(t *testing.T) []int64 {
	t.Helper()
	return lo.Map(e.JobRowsOf(t, adaudiences.SyncArgs{}.Kind()), func(row *rivertype.JobRow, _ int) int64 {
		var args adaudiences.SyncArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		return args.AdAudienceID
	})
}

func TestSiteAdAudiencesListShowsWhatThePlatformMayKeep(t *testing.T) {
	env := newReachEnv(t)
	member := env.SiteActor(t, fixtures.AdreachMemberMaxEmail)
	params := siteapi.SiteAdAudiencesListParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID)}

	list, err := member.SiteAdAudiencesList(t.Context(), params)

	require.NoError(t, err)
	type shown struct {
		Connection string
		Wanted     siteapi.SiteAdAudienceWanted
		State      siteapi.SiteAdAudienceState
		Hold       siteapi.SiteAdAudienceHold
		MayStand   bool
	}
	items := lo.Map(list.Items, func(a siteapi.SiteAdAudienceResource, _ int) shown {
		return shown{a.ConnectionName, a.Wanted, a.State, a.Hold.Value, a.ListMayStand}
	})
	const on, removed = siteapi.SiteAdAudienceWantedOn, siteapi.SiteAdAudienceWantedRemoved
	assert.Equal(t, []shown{
		{"Pending ads", on, siteapi.SiteAdAudienceStatePending, "", false},
		{"Ready ads", on, siteapi.SiteAdAudienceStateReady, "", true},
		{"Resting ads", on, siteapi.SiteAdAudienceStateReady, "", true},
		{"Processing ads", on, siteapi.SiteAdAudienceStateProcessing, "", true},
		{"Underway ads", on, siteapi.SiteAdAudienceStateProcessing, "", true},
		{"Failed ads", on, siteapi.SiteAdAudienceStateFailed, "", true},
		{"Missing ads", on, siteapi.SiteAdAudienceStateMissing, "", false},
		{"Leftover ads", on, siteapi.SiteAdAudienceStateMissing, "", true},
		{"Removed ads", removed, siteapi.SiteAdAudienceStateReady, "", true},
		{"Unfound ads", removed, siteapi.SiteAdAudienceStatePending, "", true},
		{"Expired ads", on, siteapi.SiteAdAudienceStatePending, "", false},
		{"Paused ads", on, siteapi.SiteAdAudienceStateReady, siteapi.SiteAdAudienceHoldConnectionPaused, true},
		{"Stopped ads", on, siteapi.SiteAdAudienceStateReady, siteapi.SiteAdAudienceHoldConnectionSettings, true},
		{"Refused ads", on, siteapi.SiteAdAudienceStateReady, siteapi.SiteAdAudienceHoldConnectionRefused, true},
	}, items)
	free := lo.Filter(list.Connections, func(c siteapi.SiteAdAudienceConnection, _ int) bool {
		return c.ConnectionID == eid(fixtures.ConnectionAdreachFreeID)
	})
	assert.Equal(t, []siteapi.SiteAdAudienceConnection{{
		ConnectionID: eid(fixtures.ConnectionAdreachFreeID), Name: "Free ads", ProviderID: integrationstest.AdPlatformID,
		ProviderName: "Example Ad Platform", MinimumMembers: 2,
	}}, free, "one the Segment has no Ad audience in is offered too")
}

func TestSiteAdAudiencesListFindsNoSegmentOfAnotherWorkspace(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesListParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentGlobexID)}

	_, err := rose.SiteAdAudiencesList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A Connection deleted between the reads of its audiences and of itself takes its audiences out of the answer.
func TestSiteAdAudiencesListWithAConnectionGoneBetweenItsReads(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesListParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID)}
	env.Unscoped.Connection.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) { return []*ent.Connection{}, nil })
	}))

	list, err := rose.SiteAdAudiencesList(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, list.Items)
}

func TestSiteAdAudiencesListOfConnectionNamesTheirSegments(t *testing.T) {
	env := newReachEnv(t)
	member := env.SiteActor(t, fixtures.AdreachMemberMaxEmail)
	params := siteapi.SiteAdAudiencesListOfConnectionParams{WorkspaceID: eid(fixtures.AdreachID), ConnectionID: eid(fixtures.ConnectionAdreachReadyID)}

	rows, err := member.SiteAdAudiencesListOfConnection(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(rows, func(r siteapi.SiteConnectionAdAudience, _ int) string { return r.SegmentName })
	assert.Equal(t, []string{"Readers", "Nobody"}, names)
	assert.Equal(t, eid(fixtures.SegmentAdreachReadersID), rows[0].SegmentID)
	base := env.FixturesNow()
	audience := rows[0].Audience
	assert.WithinDuration(t, base.Add(-24*time.Hour), time.Time(audience.LastListAt.Value), time.Minute)
	assert.WithinDuration(t, base.Add(time.Hour), time.Time(audience.NextSyncAt.Value), time.Minute)
	assert.WithinDuration(t, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC), time.Time(audience.StatedAt), 0)
	audience.LastListAt, audience.NextSyncAt, audience.StatedAt = siteapi.NilTimestamp{}, siteapi.NilTimestamp{}, siteapi.Timestamp{}
	assert.Equal(t, siteapi.SiteAdAudienceResource{
		ID: eid(fixtures.AdAudienceAdreachReadyID), ConnectionID: eid(fixtures.ConnectionAdreachReadyID), ConnectionName: "Ready ads",
		ProviderID: integrationstest.AdPlatformID, ProviderName: "Example Ad Platform", MinimumMembers: 2,
		Name: "Readers adreach ready", SegmentVersion: 1, Wanted: siteapi.SiteAdAudienceWantedOn, State: siteapi.SiteAdAudienceStateReady,
		Issue: siteapi.NilSiteAdAudienceIssue{Null: true}, Hold: siteapi.NilSiteAdAudienceHold{Null: true},
		PeopleSent: 4, ListMayStand: true,
		StatedBy: siteapi.NewNilString(fixtures.AdreachOwnerRoseEmail),
	}, audience)
}

func TestSiteAdAudiencesListOfConnectionFindsNoConnectionOfAnotherWorkspace(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesListOfConnectionParams{WorkspaceID: eid(fixtures.AdreachID), ConnectionID: eid(fixtures.ConnectionGlobexVonageID)}

	_, err := rose.SiteAdAudiencesListOfConnection(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteConnectionsCatalogTellsWhatAnAdPlatformTakes(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.AdreachID)}

	catalog, err := rose.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	entry, found := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool { return e.ProviderID == integrationstest.AdPlatformID })
	require.True(t, found)
	assert.Equal(t, int32(2), entry.AdAudiences.Value.MinimumMembers)
	assert.Equal(t, "reports.read", entry.AdSpend.Value.Permission)
}

func TestSiteAdAudiencesTurnOnQueuesTheFirstList(t *testing.T) {
	env := newReachEnv(t)
	ann := env.SiteActor(t, fixtures.AdreachAdminAnnEmail)
	params := siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID)}
	form := fakeAdAudienceForm(eid(fixtures.ConnectionAdreachFreeID), 2)

	audience, err := ann.SiteAdAudiencesTurnOn(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteAdAudienceStatePending, audience.State)
	assert.Equal(t, siteapi.SiteAdAudienceWantedOn, audience.Wanted)
	assert.Equal(t, siteapi.VersionNumber(2), audience.SegmentVersion)
	assert.Contains(t, audience.Name, "Readers ")
	assert.Equal(t, siteapi.NewNilString(fixtures.AdreachAdminAnnEmail), audience.StatedBy)
	assert.False(t, audience.ListMayStand, "nothing was sent yet")
	row := env.audience(t, testhelper.Key(audience.ID))
	assert.Equal(t, int64(fixtures.AdreachID), row.WorkspaceID)
	assert.Equal(t, int64(fixtures.SegmentAdreachReadersID), row.SegmentID)
	assert.Equal(t, int64(fixtures.ConnectionAdreachFreeID), row.ConnectionID)
	assert.Equal(t, int64(fixtures.SegmentVersionAdreachReadersSecondID), row.SegmentVersionID)
	calls := env.callsQueued(t)
	assert.Equal(t, []int64{testhelper.Key(audience.ID)}, calls)
	audited := auditTargetIDs(env.AuditEntries(t, fixtures.AdreachID, "ad_audience.enable"))
	assert.Equal(t, []string{string(audience.ID)}, audited)
}

// One whose list the platform lost, and one being turned off, are turned on again in their row, for the version stated.
func TestSiteAdAudiencesTurnOnAgainKeepsTheRow(t *testing.T) {
	for name, tc := range map[string]struct{ connection, audience int64 }{
		"after the platform lost its list": {fixtures.ConnectionAdreachMissingID, fixtures.AdAudienceAdreachMissingID},
		"while its list is to be deleted":  {fixtures.ConnectionAdreachRemovedID, fixtures.AdAudienceAdreachRemovedID},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
			params := siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID)}
			form := fakeAdAudienceForm(eid(tc.connection), 2)

			audience, err := rose.SiteAdAudiencesTurnOn(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, eid(tc.audience), audience.ID)
			assert.Equal(t, siteapi.SiteAdAudienceStatePending, audience.State)
			assert.Equal(t, siteapi.SiteAdAudienceWantedOn, audience.Wanted)
			assert.Equal(t, siteapi.VersionNumber(2), audience.SegmentVersion)
			assert.WithinDuration(t, env.clock.Now(), time.Time(audience.NextSyncAt.Value), time.Second)
			row := env.audience(t, tc.audience)
			assert.Equal(t, adaudiencestate.WantedOn, row.WantedState)
			assert.Equal(t, adaudiencestate.StatePending, row.PlatformState)
			assert.Equal(t, int64(fixtures.SegmentVersionAdreachReadersSecondID), row.SegmentVersionID)
		})
	}
}

func TestSiteAdAudiencesTurnOnNeedsTheStatement(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID)}
	form := fakeAdAudienceForm(eid(fixtures.ConnectionAdreachFreeID), 2)
	form.StatementAccepted = false

	_, err := rose.SiteAdAudiencesTurnOn(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields, "statementAccepted")
	stored := env.audiencesOf(t, fixtures.ConnectionAdreachFreeID)
	assert.Empty(t, stored)
}

func TestSiteAdAudiencesTurnOnIsRefusedToAMember(t *testing.T) {
	env := newReachEnv(t)
	member := env.SiteActor(t, fixtures.AdreachMemberMaxEmail)
	params := siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID)}
	form := fakeAdAudienceForm(eid(fixtures.ConnectionAdreachFreeID), 2)

	_, err := member.SiteAdAudiencesTurnOn(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored := env.audiencesOf(t, fixtures.ConnectionAdreachFreeID)
	assert.Empty(t, stored)
}

func TestSiteAdAudiencesTurnOnRefusesASecondOneOfTheConnection(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID)}
	form := fakeAdAudienceForm(eid(fixtures.ConnectionAdreachRestingID), 2)

	_, err := rose.SiteAdAudiencesTurnOn(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	row := env.audience(t, fixtures.AdAudienceAdreachRestingID)
	assert.Equal(t, int64(fixtures.SegmentVersionAdreachReadersFirstID), row.SegmentVersionID)
	stored := env.audiencesOf(t, fixtures.ConnectionAdreachRestingID)
	assert.Equal(t, []int64{fixtures.AdAudienceAdreachRestingID}, stored)
}

func TestSiteAdAudiencesTakeVersionMovesToTheLatest(t *testing.T) {
	env := newReachEnv(t)
	ann := env.SiteActor(t, fixtures.AdreachAdminAnnEmail)
	params := siteapi.SiteAdAudiencesTakeVersionParams{
		WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID), AdAudienceID: eid(fixtures.AdAudienceAdreachRestingID),
	}
	form := &siteapi.SiteAdAudienceStatement{SegmentVersion: 2, StatementAccepted: true}

	audience, err := ann.SiteAdAudiencesTakeVersion(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.VersionNumber(2), audience.SegmentVersion)
	assert.Equal(t, siteapi.SiteAdAudienceStatePending, audience.State)
	assert.Equal(t, siteapi.NewNilString(fixtures.AdreachAdminAnnEmail), audience.StatedBy)
	assert.WithinDuration(t, env.clock.Now(), time.Time(audience.NextSyncAt.Value), time.Second)
	row := env.audience(t, fixtures.AdAudienceAdreachRestingID)
	assert.Equal(t, int64(fixtures.SegmentVersionAdreachReadersSecondID), row.SegmentVersionID)
	calls := env.callsQueued(t)
	assert.Equal(t, []int64{fixtures.AdAudienceAdreachRestingID}, calls)
	audited := auditTargetIDs(env.AuditEntries(t, fixtures.AdreachID, "ad_audience.take_version"))
	assert.Equal(t, []string{string(audience.ID)}, audited)
}

func TestSiteAdAudiencesTakeVersionIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		segment, audience int64
		form              siteapi.SiteAdAudienceStatement
		status            int
	}{
		"without the statement": {
			fixtures.SegmentAdreachReadersID, fixtures.AdAudienceAdreachRestingID, siteapi.SiteAdAudienceStatement{SegmentVersion: 2}, http.StatusBadRequest,
		},
		"for a version that is not the latest": {
			fixtures.SegmentAdreachReadersID, fixtures.AdAudienceAdreachRestingID,
			siteapi.SiteAdAudienceStatement{SegmentVersion: 1, StatementAccepted: true}, http.StatusConflict,
		},
		"of an archived Segment": {
			fixtures.SegmentAdreachOldID, fixtures.AdAudienceAdreachOfArchivedID,
			siteapi.SiteAdAudienceStatement{SegmentVersion: 1, StatementAccepted: true}, http.StatusConflict,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
			params := siteapi.SiteAdAudiencesTakeVersionParams{WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(tc.segment), AdAudienceID: eid(tc.audience)}
			before := env.audience(t, tc.audience)

			_, err := rose.SiteAdAudiencesTakeVersion(t.Context(), &tc.form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			after := env.audience(t, tc.audience)
			assert.Equal(t, before.SegmentVersionID, after.SegmentVersionID)
			assert.Equal(t, before.StatedAt, after.StatedAt)
			assert.Equal(t, before.Revision, after.Revision)
		})
	}
}

func TestSiteAdAudiencesSyncMakesTheNextCallDueNow(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesSyncParams{
		WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID), AdAudienceID: eid(fixtures.AdAudienceAdreachRestingID),
	}

	audience, err := rose.SiteAdAudiencesSync(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteAdAudienceStatePending, audience.State)
	assert.WithinDuration(t, env.clock.Now(), time.Time(audience.NextSyncAt.Value), time.Second)
	row := env.audience(t, fixtures.AdAudienceAdreachRestingID)
	assert.Equal(t, adaudiencestate.StatePending, row.PlatformState)
	assert.WithinDuration(t, env.clock.Now(), *row.NextSyncAt, time.Second)
	calls := env.callsQueued(t)
	assert.Equal(t, []int64{fixtures.AdAudienceAdreachRestingID}, calls)
}

// An audience whose list the platform lost waits for a Member to turn it on again.
func TestSiteAdAudiencesSyncIsRefusedOnceTheListIsMissing(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesSyncParams{
		WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID), AdAudienceID: eid(fixtures.AdAudienceAdreachMissingID),
	}

	_, err := rose.SiteAdAudiencesSync(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	row := env.audience(t, fixtures.AdAudienceAdreachMissingID)
	assert.Equal(t, adaudiencestate.StateMissing, row.PlatformState)
	assert.Empty(t, row.NextSyncAt)
}

func TestSiteAdAudiencesTurnOffQueuesTheDeletionOfTheList(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesTurnOffParams{
		WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID), AdAudienceID: eid(fixtures.AdAudienceAdreachRestingID),
	}

	err := rose.SiteAdAudiencesTurnOff(t.Context(), params)

	require.NoError(t, err)
	row := env.audience(t, fixtures.AdAudienceAdreachRestingID)
	assert.Equal(t, adaudiencestate.WantedRemoved, row.WantedState)
	assert.WithinDuration(t, env.clock.Now(), *row.NextSyncAt, time.Second)
	calls := env.callsQueued(t)
	assert.Equal(t, []int64{fixtures.AdAudienceAdreachRestingID}, calls)
	audited := auditTargetIDs(env.AuditEntries(t, fixtures.AdreachID, "ad_audience.turn_off"))
	assert.Equal(t, []string{string(params.AdAudienceID)}, audited)
}

// A list never handed over leaves nothing at the platform, so turning off removes the audience at once.
func TestSiteAdAudiencesTurnOffOfAListNeverSentRemovesTheRow(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesTurnOffParams{
		WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID), AdAudienceID: eid(fixtures.AdAudienceAdreachPendingID),
	}

	err := rose.SiteAdAudiencesTurnOff(t.Context(), params)

	require.NoError(t, err)
	stored := env.audiencesOf(t, fixtures.ConnectionAdreachPendingID)
	assert.Empty(t, stored)
	calls := env.callsQueued(t)
	assert.Empty(t, calls)
}

func TestSiteAdAudiencesLeaveKeepsTheListAtThePlatform(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteAdAudiencesLeaveParams{
		WorkspaceID: eid(fixtures.AdreachID), SegmentID: eid(fixtures.SegmentAdreachReadersID), AdAudienceID: eid(fixtures.AdAudienceAdreachRestingID),
	}

	err := rose.SiteAdAudiencesLeave(t.Context(), params)

	require.NoError(t, err)
	stored := env.audiencesOf(t, fixtures.ConnectionAdreachRestingID)
	assert.Empty(t, stored)
	calls := env.callsQueued(t)
	assert.Empty(t, calls, "nothing is asked of the platform")
	audited := auditTargetIDs(env.AuditEntries(t, fixtures.AdreachID, "ad_audience.leave"))
	assert.Equal(t, []string{string(params.AdAudienceID)}, audited)
}

func TestSiteConnectionsDependenciesNameTheAdAudiences(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteConnectionsDependenciesParams{WorkspaceID: eid(fixtures.AdreachID), ConnectionID: eid(fixtures.ConnectionAdreachRestingID)}

	uses, err := rose.SiteConnectionsDependencies(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerAdAudiences), uses.DeleteBlockedBy)
	assert.True(t, uses.AdAudiences)
}

// assertAdreachRestingStays fails unless the Connection with an Ad audience is there with its grant.
func assertAdreachRestingStays(t *testing.T, env *reachEnv) {
	t.Helper()
	row, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionAdreachRestingID)
	require.NoError(t, err)
	assert.Empty(t, row.DiscardedAt)
	assert.NotEmpty(t, row.AuthorizationEncrypted, "the grant stays")
}

func TestSiteConnectionsDeleteIsRefusedWhileAnAdAudienceIsOn(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(fixtures.AdreachID), ConnectionID: eid(fixtures.ConnectionAdreachRestingID)}

	err := rose.SiteConnectionsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assertAdreachRestingStays(t, env)
}

func TestSiteConnectionsDeleteAuthorizationIsRefusedWhileAnAdAudienceIsOn(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceID: eid(fixtures.AdreachID), ConnectionID: eid(fixtures.ConnectionAdreachRestingID)}

	err := rose.SiteConnectionsDeleteAuthorization(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assertAdreachRestingStays(t, env)
}

func TestExternalConnectionsDependenciesNameTheAdAudiences(t *testing.T) {
	env := newReachEnv(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AdreachID, apitokens.ScopeIntegrationsRead))
	params := externalapi.ConnectionsDependenciesParams{ConnectionID: testhelper.EID[externalapi.EntityID](fixtures.ConnectionAdreachRestingID)}

	uses, err := api.ConnectionsDependencies(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, uses.AdAudiences)
}

func TestExternalConnectionsDeleteIsRefusedWhileAnAdAudienceIsOn(t *testing.T) {
	env := newReachEnv(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AdreachID, apitokens.ScopeIntegrationsWrite))
	params := externalapi.ConnectionsDeleteParams{ConnectionID: testhelper.EID[externalapi.EntityID](fixtures.ConnectionAdreachRestingID)}

	// test writes: the deletion that /api refuses is the operation under test
	err := api.ConnectionsDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assertAdreachRestingStays(t, env)
}

// The pinned version is a use of what it names, whatever the Segment says now.
func TestSiteTagsDeleteIsRefusedForAVersionAnAdAudiencePins(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.AdreachID), TagID: eid(fixtures.TagAdreachReaderID)}

	err := rose.SiteTagsDelete(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	kinds := lo.Map(refused.UsedBy, func(use siteapi.SiteErrorUsedBy, _ int) siteapi.SiteErrorUsedByKind { return use.Kind })
	assert.Equal(t, []siteapi.SiteErrorUsedByKind{siteapi.SiteErrorUsedByKindAdAudience}, kinds)
	tag, err := env.Unscoped.Tag.Get(t.Context(), fixtures.TagAdreachReaderID)
	require.NoError(t, err)
	assert.Equal(t, "reader", tag.Name)
}

// The platform signs no callback, so a taken account is named only to whoever the exchange proved holds it (ADR 0402).
func TestSiteConnectionsOAuthCompletionNamesATakenAccountOnlyToItsHolder(t *testing.T) {
	for name, tc := range map[string]struct {
		callback string
		message  i18n.ID
	}{
		"a code that proves it":      {"code=fixture-code&state=adreach-taken-state", i18n.ErrorsConnectionOauthAccountTaken},
		"a code that proves nothing": {"state=adreach-taken-state", i18n.ErrorsConnectionReplacementRejected},
	} {
		t.Run(name, func(t *testing.T) {
			env := newReachEnv(t)
			rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
			params := siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: eid(fixtures.AdreachID)}
			form := &siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: tc.callback}

			_, err := rose.SiteConnectionsCreateOAuthAttemptCompletion(t.Context(), form, params)

			message := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
			assert.Equal(t, i18n.T(tc.message, nil), message)
			made, err := env.Unscoped.Connection.Query().
				Where(connection.WorkspaceID(fixtures.AdreachID), connection.Name("New ads")).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, made)
		})
	}
}

// A platform that takes back no grant of its own accord leaves that to the account's owner: the app forgets the
// tokens it holds.
func TestSiteConnectionsDeleteAuthorizationOfAPlatformThatCannotRevoke(t *testing.T) {
	env := newReachEnv(t)
	rose := env.SiteActor(t, fixtures.AdreachOwnerRoseEmail)
	params := siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceID: eid(fixtures.AdreachID), ConnectionID: eid(fixtures.ConnectionAdreachFreeID)}

	err := rose.SiteConnectionsDeleteAuthorization(t.Context(), params)

	require.NoError(t, err)
	row, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionAdreachFreeID)
	require.NoError(t, err)
	assert.Empty(t, row.AuthorizationEncrypted)
}

// adDriver is Acme with a new Connection to the Ad platform, for the tests of other files that connect one.
type adDriver struct {
	t        *testing.T
	env      *testhelper.TestEnv
	clock    *testhelper.Clock
	platform *processingPlatform
	owner    *siteapi.Client
	acme     siteapi.EntityID
}

func newAdDriver(t *testing.T) *adDriver {
	t.Helper()
	d := &adDriver{
		t: t, clock: testhelper.NewClock(time.Now()),
		platform: &processingPlatform{AdPlatform: &integrationstest.AdPlatform{}},
		acme:     testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
	}
	d.env = testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(d.clock.Now),
		testhelper.WithEmbeddedProvider(d.platform.Provider()),
		testhelper.WithConfig(func(cfg *config.Config) { cfg.ProviderOAuthApps = adPlatformApps() }))
	d.owner = d.env.SiteActor(t, fixtures.OwnerJohnEmail)
	return d
}

// connect authorizes a new Connection of Acme at the platform.
func (d *adDriver) connect() siteapi.EntityID {
	d.t.Helper()
	// test writes: connecting an Ad platform is what the callers check, and no fixture row authorizes one
	start, err := d.owner.SiteConnectionsCreateOAuthAttempt(d.t.Context(), &siteapi.SiteStartConnectionOAuthInput{
		ProviderID: integrationstest.AdPlatformID, Name: "Example ads",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"login": integrationstest.AdPlatformAccount}),
	}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: d.acme})
	require.NoError(d.t, err)
	authorization, err := url.Parse(start.AuthorizationURL)
	require.NoError(d.t, err)
	query := url.Values{"code": {"fixture-code"}, "state": {authorization.Query().Get("state")}}
	// test writes: the completion makes the Connection
	row, err := d.owner.SiteConnectionsCreateOAuthAttemptCompletion(d.t.Context(),
		&siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: query.Encode()},
		siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: d.acme})
	require.NoError(d.t, err)
	return row.ID
}

func (d *adDriver) turnOn(segment int64, connectionID siteapi.EntityID) (*siteapi.SiteAdAudienceResource, error) {
	d.t.Helper()
	// test writes: turning on is the operation under test, and a row needs its list at the platform
	return d.owner.SiteAdAudiencesTurnOn(d.t.Context(), &siteapi.SiteTurnOnAdAudienceInput{
		ConnectionID: connectionID, SegmentVersion: d.version(segment), StatementAccepted: true,
	}, siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](segment)})
}

func (d *adDriver) version(segment int64) siteapi.VersionNumber {
	d.t.Helper()
	row, err := d.owner.SiteSegmentsGet(d.t.Context(), siteapi.SiteSegmentsGetParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](segment)})
	require.NoError(d.t, err)
	return row.Version
}

func key(d *adDriver, segment int64, id siteapi.EntityID) (workspaceID, segmentID, audienceID siteapi.EntityID) {
	return d.acme, testhelper.EID[siteapi.EntityID](segment), id
}

// walkAdAudience drives every audited change of an Ad audience of Acme.
func walkAdAudience(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client) {
	t.Helper()
	d := &adDriver{t: t, env: env, owner: owner, acme: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	connectionID := d.connect()
	segment := int64(fixtures.SegmentActiveID)
	turned, err := d.turnOn(segment, connectionID)
	require.NoError(t, err)
	workspace, segmentID, id := key(d, segment, turned.ID)
	// test writes: the audit test walks every audited operation
	_, err = owner.SiteAdAudiencesTakeVersion(t.Context(), &siteapi.SiteAdAudienceStatement{SegmentVersion: turned.SegmentVersion, StatementAccepted: true},
		siteapi.SiteAdAudiencesTakeVersionParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id})
	require.NoError(t, err)
	// Nothing was sent yet, so it is gone at once.
	// test writes: the audit test walks every audited operation
	require.NoError(t, owner.SiteAdAudiencesTurnOff(t.Context(), siteapi.SiteAdAudiencesTurnOffParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id}))
	again, err := d.turnOn(segment, connectionID)
	require.NoError(t, err)
	// test writes: the audit test walks every audited operation
	require.NoError(t, owner.SiteAdAudiencesLeave(t.Context(), siteapi.SiteAdAudiencesLeaveParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: again.ID}))
}

func (d *adDriver) list(segment int64) *siteapi.SiteAdAudienceList {
	d.t.Helper()
	listing, err := d.owner.SiteAdAudiencesList(d.t.Context(), siteapi.SiteAdAudiencesListParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](segment)})
	require.NoError(d.t, err)
	return listing
}

func (d *adDriver) only(segment int64) siteapi.SiteAdAudienceResource {
	d.t.Helper()
	items := d.list(segment).Items
	require.NotEmpty(d.t, items)
	require.Empty(d.t, items[1:])
	return items[0]
}

// work runs the calls queued.
func (d *adDriver) work() { d.env.PerformEnqueuedJobs(d.t, adaudiences.SyncArgs{}) }

// syncDue lets after pass, and makes the call then due for the one audience of the Segment.
func (d *adDriver) syncDue(segmentID int64, after time.Duration) {
	d.t.Helper()
	d.clock.Advance(after)
	id, err := d.env.Unscoped.AdAudience.Query().Where(adaudience.WorkspaceID(fixtures.AcmeID), adaudience.SegmentID(segmentID)).OnlyID(d.t.Context())
	require.NoError(d.t, err)
	d.env.EnqueueJob(d.t, adaudiences.SyncArgs{WorkspaceID: fixtures.AcmeID, AdAudienceID: id})
	d.work()
}

// standing are the platform's ids of the lists that stand there.
func (d *adDriver) standing() []string { return slices.Sorted(maps.Keys(d.platform.Audiences())) }

// emails are those of the people of the platform's one audience.
func (d *adDriver) emails() []string {
	d.t.Helper()
	var emails []string
	for _, id := range d.standing() {
		for _, member := range d.platform.Audiences()[id].Members {
			emails = append(emails, member.GetEmail())
		}
	}
	return emails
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
