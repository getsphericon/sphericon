package site_test

import (
	"context"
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
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/adaudience"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
	provider.AdAudiences, provider.AdSpend = p, p
	return provider
}

func (p *processingPlatform) ReadAdSpend(ctx context.Context, req *v1.ReadAdSpendRequest) (*v1.ReadAdSpendResponse, error) {
	p.periods = append(p.periods, req.GetFirstDay()+" "+req.GetLastDay())
	response, err := p.AdPlatform.ReadAdSpend(ctx, req)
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

func TestSiteAdAudiencesOfAConnection(t *testing.T) {
	d := newAdDriver(t)
	ctx := t.Context()
	connection := d.connect()
	for _, segment := range []int64{fixtures.SegmentActiveID, fixtures.SegmentNewsletterID} {
		_, err := d.turnOn(segment, connection)
		require.NoError(t, err)
	}
	d.work()
	globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	jane := d.env.SiteActor(t, fixtures.OwnerJaneEmail)
	member := d.env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAdAudiencesListOfConnectionParams{WorkspaceID: d.acme, ConnectionID: connection}

	rows, err := member.SiteAdAudiencesListOfConnection(ctx, params)
	require.NoError(t, err)
	require.Equal(t, []string{fixtures.SegmentActiveName, fixtures.SegmentNewsletterName},
		lo.Map(rows, func(r siteapi.SiteConnectionAdAudience, _ int) string { return r.SegmentName }))
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.SegmentNewsletterID), rows[1].SegmentID)
	assert.Equal(t, d.only(fixtures.SegmentActiveID), rows[0].Audience, "it reads as on the Segment")

	// Another Connection of the Workspace has none of them.
	rows, err = d.owner.SiteAdAudiencesListOfConnection(ctx, siteapi.SiteAdAudiencesListOfConnectionParams{
		WorkspaceID: d.acme, ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeShopifyID),
	})
	require.NoError(t, err)
	assert.Empty(t, rows)

	// Another Workspace's Connection is not found, whichever way round.
	_, err = jane.SiteAdAudiencesListOfConnection(ctx, siteapi.SiteAdAudiencesListOfConnectionParams{WorkspaceID: globex, ConnectionID: connection})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = d.owner.SiteAdAudiencesListOfConnection(ctx, siteapi.SiteAdAudiencesListOfConnectionParams{
		WorkspaceID: d.acme, ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionGlobexVonageID),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// adPlatformApps is the Instance's OAuth app of the AdPlatform.
func adPlatformApps() config.ProviderOAuthApps {
	return config.ProviderOAuthApps{providers.ID(integrationstest.AdPlatformID): {ClientID: "fixture-app", ClientSecret: "fixture-app-secret"}}
}

// walkAdAudience drives every audited change of an Ad audience of Acme.
func walkAdAudience(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client) {
	t.Helper()
	d := &adDriver{t: t, env: env, owner: owner, acme: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	connection := d.connect()
	segment := int64(fixtures.SegmentActiveID)
	turned, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	workspace, segmentID, id := key(d, segment, turned.ID)
	// test writes: the audit test walks every audited operation
	_, err = owner.SiteAdAudiencesTakeVersion(t.Context(), &siteapi.SiteAdAudienceStatement{SegmentVersion: turned.SegmentVersion, StatementAccepted: true},
		siteapi.SiteAdAudiencesTakeVersionParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id})
	require.NoError(t, err)
	// Nothing was sent yet, so it is gone at once.
	// test writes: the audit test walks every audited operation
	require.NoError(t, owner.SiteAdAudiencesTurnOff(t.Context(), siteapi.SiteAdAudiencesTurnOffParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id}))
	again, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	// test writes: the audit test walks every audited operation
	require.NoError(t, owner.SiteAdAudiencesLeave(t.Context(), siteapi.SiteAdAudiencesLeaveParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: again.ID}))
}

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

// authorize sends the platform's callback for a new authorization attempt, with code.
func (d *adDriver) authorize(client *siteapi.Client, workspace siteapi.EntityID, code string, connectionID siteapi.OptEntityID) (*siteapi.ConnectionResource, error) {
	d.t.Helper()
	input := &siteapi.SiteStartConnectionOAuthInput{ProviderID: integrationstest.AdPlatformID, ConnectionID: connectionID}
	if !connectionID.Set {
		input.Name = "Example ads"
		input.Authorization = siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"login": integrationstest.AdPlatformAccount})
	}
	// test writes: connecting an Ad platform is what the callers check, and no fixture row authorizes one
	start, err := client.SiteConnectionsCreateOAuthAttempt(d.t.Context(), input, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: workspace})
	require.NoError(d.t, err)
	authorization, err := url.Parse(start.AuthorizationURL)
	require.NoError(d.t, err)
	query := url.Values{"code": {code}, "state": {authorization.Query().Get("state")}}
	if code == "" {
		query.Del("code")
	}
	// test writes: the completion is the operation under test
	return client.SiteConnectionsCreateOAuthAttemptCompletion(d.t.Context(),
		&siteapi.SiteCompleteConnectionOAuthInput{CallbackQuery: query.Encode()},
		siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: workspace})
}

func (d *adDriver) connect() siteapi.EntityID {
	d.t.Helper()
	row, err := d.authorize(d.owner, d.acme, "fixture-code", siteapi.OptEntityID{})
	require.NoError(d.t, err)
	return row.ID
}

func (d *adDriver) turnOn(segment int64, connection siteapi.EntityID) (*siteapi.SiteAdAudienceResource, error) {
	d.t.Helper()
	// test writes: turning on is the operation under test, and a row needs its list at the platform
	return d.owner.SiteAdAudiencesTurnOn(d.t.Context(), &siteapi.SiteTurnOnAdAudienceInput{
		ConnectionID: connection, SegmentVersion: d.version(segment), StatementAccepted: true,
	}, siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](segment)})
}

func (d *adDriver) version(segment int64) siteapi.VersionNumber {
	d.t.Helper()
	row, err := d.owner.SiteSegmentsGet(d.t.Context(), siteapi.SiteSegmentsGetParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](segment)})
	require.NoError(d.t, err)
	return row.Version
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

// standing are the platform's ids of the lists that stand there.
func (d *adDriver) standing() []string { return slices.Sorted(maps.Keys(d.platform.Audiences())) }

// work runs the calls queued.
func (d *adDriver) work() { d.env.PerformEnqueuedJobs(d.t, adaudiences.SyncArgs{}) }

// sweep lets after pass, and runs the sweep and the calls it queues.
func (d *adDriver) sweep(after time.Duration) {
	d.t.Helper()
	d.clock.Advance(after)
	d.env.EnqueueJob(d.t, jobs.SweepAdAudiencesArgs{})
	d.env.PerformEnqueuedJobs(d.t, jobs.SweepAdAudiencesArgs{}, adaudiences.SyncArgs{})
}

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

func key(d *adDriver, segment int64, id siteapi.EntityID) (workspaceID, segmentID, audienceID siteapi.EntityID) {
	return d.acme, testhelper.EID[siteapi.EntityID](segment), id
}

func TestSiteAdAudienceHoldsTheSegmentsPeople(t *testing.T) {
	d := newAdDriver(t)
	ctx := t.Context()
	connection := d.connect()
	segment := int64(fixtures.SegmentActiveID)

	catalog, err := d.owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: d.acme})
	require.NoError(t, err)
	entry, found := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool { return e.ProviderID == integrationstest.AdPlatformID })
	require.True(t, found)
	assert.EqualValues(t, integrationstest.AdPlatformMinimum, entry.AdAudiences.Value.MinimumMembers)
	connections := d.list(segment).Connections
	require.NotEmpty(t, connections)
	assert.Equal(t, connection, connections[0].ConnectionID)

	// Without the statement nothing is turned on.
	_, err = d.owner.SiteAdAudiencesTurnOn(ctx, &siteapi.SiteTurnOnAdAudienceInput{ConnectionID: connection, SegmentVersion: d.version(segment)},
		siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](segment)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	require.Empty(t, d.list(segment).Items)

	turned, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteAdAudienceStatePending, turned.State)
	assert.Contains(t, turned.Name, fixtures.SegmentActiveName)
	_, err = d.turnOn(segment, connection)
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	d.work()
	row := d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateReady, row.State)
	assert.True(t, row.Issue.Null)
	emails := d.emails()
	assert.Positive(t, row.PeopleSent)
	assert.NotContains(t, emails, "ethan.data@codebasics.dev", "a suppressed address is not passed on")
	assert.NotContains(t, emails, "scarlett.sql@codebasics.dev", "nor one unsubscribed from everything")
	assert.Contains(t, emails, "bob@example.com", "an Unsubscribe of one source says nothing of ads")
	require.False(t, row.NextSyncAt.Null)
	assert.WithinDuration(t, d.clock.Now().Add(22*time.Hour), time.Time(row.NextSyncAt.Value), time.Minute)

	// Nothing is due before then, and the next list replaces this one.
	d.sweep(time.Hour)
	assert.Equal(t, row.LastListAt, d.only(segment).LastListAt)
	d.sweep(22 * time.Hour)
	assert.NotEqual(t, row.LastListAt, d.only(segment).LastListAt)
	assert.Equal(t, []string{"1"}, d.standing(), "the list is replaced, not made anew")

	enabled := d.env.AuditEntries(t, fixtures.AcmeID, "ad_audience.enable")
	assert.NotEmpty(t, enabled)
}

func TestSiteAdAudienceVersionAndArchivedSegment(t *testing.T) {
	d := newAdDriver(t)
	ctx := t.Context()
	connection := d.connect()
	segment := int64(fixtures.SegmentActiveID)
	turned, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	d.work()
	first := d.emails()
	workspace, segmentID, id := key(d, segment, turned.ID)

	_, err = d.owner.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(
		testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`),
	)}, siteapi.SiteSegmentsUpdateParams{WorkspaceID: workspace, SegmentID: segmentID})
	require.NoError(t, err)

	// A save changes nothing at the platform: the pinned version is what is listed.
	d.sweep(23 * time.Hour)
	assert.Equal(t, first, d.emails())
	assert.Equal(t, turned.SegmentVersion, d.only(segment).SegmentVersion)

	take := siteapi.SiteAdAudiencesTakeVersionParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id}
	_, err = d.owner.SiteAdAudiencesTakeVersion(ctx, &siteapi.SiteAdAudienceStatement{SegmentVersion: d.version(segment)}, take)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = d.owner.SiteAdAudiencesTakeVersion(ctx, &siteapi.SiteAdAudienceStatement{SegmentVersion: turned.SegmentVersion, StatementAccepted: true}, take)
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	taken, err := d.owner.SiteAdAudiencesTakeVersion(ctx, &siteapi.SiteAdAudienceStatement{SegmentVersion: d.version(segment), StatementAccepted: true}, take)
	require.NoError(t, err)
	assert.Equal(t, d.version(segment), taken.SegmentVersion)
	d.work()
	after := d.emails()
	assert.Subset(t, first, after)
	assert.NotEqual(t, first, after)

	_, err = d.owner.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceID: workspace, SegmentID: segmentID})
	require.NoError(t, err)

	// Archiving leaves the Ad audience at work, and nothing about it can be stated anew.
	before := d.only(segment).LastListAt
	d.sweep(23 * time.Hour)
	assert.NotEqual(t, before, d.only(segment).LastListAt)
	_, err = d.owner.SiteAdAudiencesTakeVersion(ctx, &siteapi.SiteAdAudienceStatement{SegmentVersion: taken.SegmentVersion, StatementAccepted: true}, take)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteAdAudienceAnswersOfThePlatform(t *testing.T) {
	d := newAdDriver(t)
	ctx := t.Context()
	connection := d.connect()
	segment := int64(fixtures.SegmentActiveID)

	d.platform.Refuse(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED})
	turned, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	d.work()
	row := d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceIssuePermissionDenied, row.Issue.Value)
	assert.WithinDuration(t, d.clock.Now().Add(time.Hour), time.Time(row.NextSyncAt.Value), time.Minute)

	d.platform.Refuse(nil)
	d.platform.processing = true
	d.sweep(61 * time.Minute)
	row = d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateProcessing, row.State)
	assert.True(t, row.Issue.Null)

	// While the platform processes, its state is read again each hour.
	for id := range d.platform.Audiences() {
		d.platform.SetState(id, v1.AdAudienceState_AD_AUDIENCE_STATE_READY)
	}
	d.sweep(61 * time.Minute)
	assert.Equal(t, siteapi.SiteAdAudienceStateReady, d.only(segment).State)

	// An audience deleted at the platform stops, until a Member turns it on again.
	d.platform.processing = false
	for id := range d.platform.Audiences() {
		d.platform.Drop(id)
	}
	d.sweep(23 * time.Hour)
	row = d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceStateMissing, row.State)
	assert.True(t, row.NextSyncAt.Null)
	workspace, segmentID, id := key(d, segment, turned.ID)
	_, err = d.owner.SiteAdAudiencesSync(ctx, siteapi.SiteAdAudiencesSyncParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	_, err = d.turnOn(segment, connection)
	require.NoError(t, err)
	d.work()
	assert.Equal(t, siteapi.SiteAdAudienceStateReady, d.only(segment).State)
	assert.Equal(t, []string{"2"}, d.standing(), "turned on again, a new list is made")

	// Too few people: the platform keeps no list.
	empty, err := d.turnOn(103, connection)
	require.NoError(t, err)
	d.work()
	small := d.only(103)
	assert.Equal(t, empty.ID, small.ID)
	assert.Equal(t, siteapi.SiteAdAudienceStateTooSmall, small.State)
	assert.True(t, small.LastListAt.Null)
}

func TestSiteAdAudienceTurnedOffAndLeft(t *testing.T) {
	d := newAdDriver(t)
	ctx := t.Context()
	connection := d.connect()
	segment := int64(fixtures.SegmentActiveID)
	turned, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	d.work()
	workspace, segmentID, id := key(d, segment, turned.ID)
	connectionParams := siteapi.SiteConnectionsDeleteParams{WorkspaceID: workspace, ConnectionID: connection}

	// It holds its Connection and its grant.
	deps, err := d.owner.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceID: workspace, ConnectionID: connection})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerAdAudiences), deps.DeleteBlockedBy)
	assert.True(t, deps.AdAudiences)
	testhelper.SiteRefusal(t, d.owner.SiteConnectionsDelete(ctx, connectionParams), http.StatusConflict)
	testhelper.SiteRefusal(t, d.owner.SiteConnectionsDeleteAuthorization(ctx,
		siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceID: workspace, ConnectionID: connection}), http.StatusConflict)

	// /api names the Ad audience among what keeps the Connection, and refuses the deletion too.
	api := d.env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	apiConnection := testhelper.EID[externalapi.EntityID](testhelper.Key(connection))
	uses, err := api.ConnectionsDependencies(ctx, externalapi.ConnectionsDependenciesParams{ConnectionID: apiConnection})
	require.NoError(t, err)
	assert.True(t, uses.AdAudiences)
	// test writes: only /ui turns an Ad audience on, so the deletion /api must refuse is asked for here
	err = api.ConnectionsDelete(ctx, externalapi.ConnectionsDeleteParams{ConnectionID: apiConnection})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	// A refusal to delete keeps the row, to be tried again daily.
	d.platform.Refuse(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED})
	off := siteapi.SiteAdAudiencesTurnOffParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id}
	require.NoError(t, d.owner.SiteAdAudiencesTurnOff(ctx, off))
	d.work()
	row := d.only(segment)
	assert.Equal(t, siteapi.SiteAdAudienceWantedRemoved, row.Wanted)
	assert.Equal(t, siteapi.SiteAdAudienceIssuePermissionDenied, row.Issue.Value)
	assert.WithinDuration(t, d.clock.Now().Add(24*time.Hour), time.Time(row.NextSyncAt.Value), time.Minute)

	d.platform.Refuse(nil)
	d.sweep(25 * time.Hour)
	assert.Empty(t, d.list(segment).Items)
	assert.Empty(t, d.platform.Audiences())

	// Leaving it at the platform deletes the row alone.
	left, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	d.work()
	require.NoError(t, d.owner.SiteAdAudiencesLeave(ctx, siteapi.SiteAdAudiencesLeaveParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: left.ID}))
	assert.Empty(t, d.list(segment).Items)
	assert.Equal(t, []string{"2"}, d.standing())
	require.NoError(t, d.owner.SiteConnectionsDelete(ctx, connectionParams))

	turnedOff := d.env.AuditEntries(t, fixtures.AcmeID, "ad_audience.turn_off")
	assert.NotEmpty(t, turnedOff)
	leftThere := d.env.AuditEntries(t, fixtures.AcmeID, "ad_audience.leave")
	assert.NotEmpty(t, leftThere)
}

// A list sent while the audience was being turned off is one the app knows, so it is deleted.
func TestSiteAdAudienceTurnedOffWhileItsListIsSent(t *testing.T) {
	d := newAdDriver(t)
	connection := d.connect()
	segment := int64(fixtures.SegmentActiveID)
	turned, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	workspace, segmentID, id := key(d, segment, turned.ID)
	d.platform.during = func() {
		assert.NoError(t, d.owner.SiteAdAudiencesTurnOff(t.Context(),
			siteapi.SiteAdAudiencesTurnOffParams{WorkspaceID: workspace, SegmentID: segmentID, AdAudienceID: id}))
	}
	// The call is made as the job makes it, outside the test's job transaction, which would hold the
	// queued job's row against the turn off.
	scoped := d.env.DB.Scoped(fixtures.AcmeID)
	row, err := scoped.AdAudience().Query().Where(adaudience.SegmentID(fixtures.SegmentActiveID)).Only(t.Context())
	require.NoError(t, err)
	// test writes: the sync is the operation under test
	require.NoError(t, testhelper.Module[*adaudiences.Module](d.env).Sync(t.Context(), scoped, row.ID))
	assert.Equal(t, siteapi.SiteAdAudienceWantedRemoved, d.only(segment).Wanted)
	assert.Equal(t, []string{"1"}, d.standing())

	d.sweep(time.Minute)
	assert.Empty(t, d.list(segment).Items)
	assert.Empty(t, d.platform.Audiences())
}

// The pinned version is a use of what it names, whatever the Segment says now.
func TestSiteAdAudiencePinnedVersionHoldsItsTag(t *testing.T) {
	d := newAdDriver(t)
	ctx := t.Context()
	connection := d.connect()
	segment := int64(fixtures.SegmentNewsletterReadersID)
	_, err := d.turnOn(segment, connection)
	require.NoError(t, err)
	_, err = d.owner.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(
		testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	)}, siteapi.SiteSegmentsUpdateParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](segment)})
	require.NoError(t, err)

	refusal := testhelper.SiteRefusal(t, d.owner.SiteTagsDelete(ctx,
		siteapi.SiteTagsDeleteParams{WorkspaceID: d.acme, TagID: testhelper.EID[siteapi.EntityID](fixtures.TagNewsletterID)}), http.StatusConflict)
	kinds := lo.Map(refusal.UsedBy, func(use siteapi.SiteErrorUsedBy, _ int) siteapi.SiteErrorUsedByKind { return use.Kind })
	assert.Contains(t, kinds, siteapi.SiteErrorUsedByKindAdAudience)
}

// The platform signs no callback, so a taken account is named only to whoever the exchange proved
// holds it (ADR 0402).
func TestSiteAdPlatformUnsignedCallback(t *testing.T) {
	d := newAdDriver(t)
	connection := d.connect()
	jane := d.env.SiteActor(t, fixtures.OwnerJaneEmail)
	globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)

	// A code that proves nothing is refused as such, whoever holds the account.
	_, err := d.authorize(jane, globex, "", siteapi.OptEntityID{})
	unproved := testhelper.SiteRefusal(t, err, http.StatusConflict)
	_, err = d.authorize(jane, globex, "fixture-code", siteapi.OptEntityID{})
	taken := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.NotEqual(t, taken.Form.Value, unproved.Form.Value)

	renewed, err := d.authorize(d.owner, d.acme, "fixture-code", siteapi.NewOptEntityID(connection))
	require.NoError(t, err)
	assert.Equal(t, connection, renewed.ID)
}

// A platform that takes back no grant of its own accord leaves that to the account's owner: the app
// forgets the tokens it holds, and the account can be authorized again.
func TestSiteAdPlatformThatCannotRevoke(t *testing.T) {
	d := newAdDriver(t)
	account := d.connect()
	// test writes: revoking is the operation under test
	require.NoError(t, d.owner.SiteConnectionsDeleteAuthorization(t.Context(),
		siteapi.SiteConnectionsDeleteAuthorizationParams{WorkspaceID: d.acme, ConnectionID: account}))
	row, err := d.env.DB.Scoped(fixtures.AcmeID).Connection().Query().Where(entconnection.ExternalAccount(integrationstest.AdPlatformAccount)).Only(t.Context())
	require.NoError(t, err)
	assert.Empty(t, row.AuthorizationEncrypted)

	renewed, err := d.authorize(d.owner, d.acme, "fixture-code", siteapi.NewOptEntityID(account))
	require.NoError(t, err)
	assert.Equal(t, account, renewed.ID)
}

func TestSiteAdAudiencePermissions(t *testing.T) {
	d := newAdDriver(t)
	ctx := t.Context()
	connection := d.connect()
	segment := int64(fixtures.SegmentActiveID)
	version := d.version(segment)
	member := d.env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAdAudiencesListParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](segment)}

	_, err := member.SiteAdAudiencesList(ctx, params)
	require.NoError(t, err)
	_, err = member.SiteAdAudiencesTurnOn(ctx, &siteapi.SiteTurnOnAdAudienceInput{ConnectionID: connection, SegmentVersion: version, StatementAccepted: true},
		siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: d.acme, SegmentID: params.SegmentID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	admin := d.env.SiteActor(t, fixtures.AdminAliceEmail)
	_, err = admin.SiteAdAudiencesTurnOn(ctx, &siteapi.SiteTurnOnAdAudienceInput{ConnectionID: connection, SegmentVersion: version, StatementAccepted: true},
		siteapi.SiteAdAudiencesTurnOnParams{WorkspaceID: d.acme, SegmentID: params.SegmentID})
	require.NoError(t, err)

	// Another Workspace's Segment is not found.
	_, err = d.owner.SiteAdAudiencesList(ctx, siteapi.SiteAdAudiencesListParams{WorkspaceID: d.acme, SegmentID: testhelper.EID[siteapi.EntityID](fixtures.SegmentGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
