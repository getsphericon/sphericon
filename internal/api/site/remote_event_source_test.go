package site_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

const remoteFeedID = "fixture-event-feed"

// remoteFeedEnv is the app whose Event feed runs behind the executor.
func remoteFeedEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.SetupAtFixturesNow(t, testhelper.ConfiguredProviderExecution(t, integrationstest.EventFeed()))
}

// feedInput is an attempt of a feed of Tidewater, by the input it came through.
type feedInput struct {
	inputID int64
	outcome string
}

func remoteFeedAttempts(t *testing.T, env *testhelper.TestEnv) []feedInput {
	t.Helper()
	rows, err := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.WorkspaceID(fixtures.TidewaterID)).
		Order(ent.Asc(trackingattempt.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.TrackingAttempt, _ int) feedInput {
		return feedInput{lo.FromPtr(row.EventSourceInputID), row.Outcome}
	})
}

// feedVisitor is the visitor of an Event, whose id is one of the Event source that named it.
type feedVisitor struct {
	sourceID int64
	id       string
}

// remoteFeedVisitors are the visitors of the Events recorded in Tidewater.
func remoteFeedVisitors(t *testing.T, env *testhelper.TestEnv) []feedVisitor {
	t.Helper()
	rows, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.TidewaterID), event.Action("Pricing Viewed")).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.Event, _ int) feedVisitor {
		return feedVisitor{lo.FromPtr(row.EventSourceID), lo.FromPtr(row.VisitorID)}
	})
}

func TestARemoteEventFeedIsOfferedWithItsAddresses(t *testing.T) {
	env := remoteFeedEnv(t)
	assertEventFeedIsOffered(t, env)
}

// A message is recorded for the input whose Key it came with, and its visitor is the feed's own, apart from
// the visitors of the other feeds and of the tracker.
func TestARemoteEventFeedRecordsAMessageForTheInputOfItsKey(t *testing.T) {
	for name, tt := range map[string]struct {
		prefix  string
		inputID int64
	}{
		"an input that claims":      {"tidefeedsite", fixtures.EventInputTidewaterFeedWebsiteID},
		"an input of a server only": {"tidefeedback", fixtures.EventInputTidewaterFeedBackendID},
	} {
		t.Run(name, func(t *testing.T) {
			env := remoteFeedEnv(t)
			assertEventFeedRecordsAMessage(t, env, tt.prefix, tt.inputID)
		})
	}
}

// assertEventFeedIsOffered reads the feed's entry of the catalog.
func assertEventFeedIsOffered(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

	catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.TidewaterID)})

	require.NoError(t, err)
	feed, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool { return entry.ProviderID == remoteFeedID })
	require.True(t, found)
	assert.Equal(t, "Example Event Feed", feed.DisplayName)
	assert.Equal(t, []siteapi.SiteProviderSetupSection{{Title: "Forward events", Body: "Use the connection's Key."}}, feed.SetupSections)
	assert.True(t, feed.CanAddEventSourceInput.Or(false))
	assert.Contains(t, feed.EventSourceUrls.Value.Delivery, paths.EventSourceDelivery.Link(remoteFeedID).String())
	assert.Contains(t, feed.EventSourceUrls.Value.TestDelivery, paths.EventSourceTestDelivery.Link(remoteFeedID).String())
	assert.Contains(t, feed.EventSourceUrls.Value.TestAuth, paths.EventSourceTestAuth.Link(remoteFeedID).String())
}

// assertEventFeedRecordsAMessage delivers a message with the Key of the input.
func assertEventFeedRecordsAMessage(t *testing.T, env *testhelper.TestEnv, prefix string, inputID int64) {
	t.Helper()
	message := fixtureInputMessage(t, "segment", "track_anonymous", nil)

	reply := deliverToInput(t, env, paths.EventSourceDelivery.Link(remoteFeedID).String(), eventInputKey(prefix), message)

	assert.Equal(t, http.StatusOK, reply.Code)
	attempts := remoteFeedAttempts(t, env)
	assert.Equal(t, []feedInput{{inputID, trackingattempts.OutcomeAccepted}}, attempts)
	visitors := remoteFeedVisitors(t, env)
	assert.Equal(t, []feedVisitor{{fixtures.EventSourceTidewaterFeedID, "0f6c2a9e-3b51-4d08-a7c4-e5b19d8f3c70"}}, visitors)
}

// A disabled input takes nothing, and a test delivery is parsed and recorded as no Event.
func TestARemoteEventFeedRecordsNoEventOfADisabledInputOrATest(t *testing.T) {
	for name, tt := range map[string]struct {
		path, prefix string
		status       int
		attempts     []feedInput
	}{
		"a disabled input":           {paths.EventSourceDelivery.Link(remoteFeedID).String(), "tidefeedrest", http.StatusForbidden, []feedInput{}},
		"a test delivery":            {paths.EventSourceTestDelivery.Link(remoteFeedID).String(), "tidefeedback", http.StatusOK, []feedInput{{fixtures.EventInputTidewaterFeedBackendID, trackingattempts.OutcomeTestParsed}}},
		"a test of the access alone": {paths.EventSourceTestAuth.Link(remoteFeedID).String(), "tidefeedback", http.StatusOK, []feedInput{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := remoteFeedEnv(t)
			message := fixtureInputMessage(t, "segment", "track_anonymous", nil)

			reply := deliverToInput(t, env, tt.path, eventInputKey(tt.prefix), message)

			assert.Equal(t, tt.status, reply.Code)
			attempts := remoteFeedAttempts(t, env)
			assert.Equal(t, tt.attempts, attempts)
			visitors := remoteFeedVisitors(t, env)
			assert.Empty(t, visitors)
		})
	}
}

func TestSiteEventSourcesAddInputOfARemoteFeed(t *testing.T) {
	env := remoteFeedEnv(t)
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	form := &siteapi.SiteCreateEventSourceInput{Name: "Mobile app", ServerOnly: siteapi.NewOptBool(true)}

	added, err := owner.SiteEventSourcesAddInput(t.Context(), form, siteapi.SiteEventSourcesAddInputParams{WorkspaceID: eid(fixtures.TidewaterID), Platform: remoteFeedID})

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.EventSourceTidewaterFeedID), added.Resource.ID, "another input of the feed there is")
	assert.Equal(t, remoteFeedID, added.Resource.Platform)
	assert.True(t, added.Resource.ServerOnly)
	assert.NotEmpty(t, added.Key)
	row, err := env.Unscoped.EventSourceInput.Query().
		Where(eventsourceinput.EventSourceID(fixtures.EventSourceTidewaterFeedID), eventsourceinput.Name(string(form.Name))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, inputtrust.ServerOnly, row.TrustState)
	assert.True(t, row.Enabled)
}

func TestSiteDataSourcesSummarizeARemoteFeed(t *testing.T) {
	env := remoteFeedEnv(t)
	member := env.SiteActor(t, fixtures.TidewaterMemberEmail)

	rows, err := member.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: eid(fixtures.TidewaterID)})

	require.NoError(t, err)
	feed, found := lo.Find(rows, func(row siteapi.SiteDataSourceSummary) bool { return row.ProviderID == remoteFeedID })
	require.True(t, found)
	assert.Equal(t, int32(3), feed.ConnectionCount)
	assert.Equal(t, int32(2), feed.EnabledCount)
	assert.WithinDuration(t, env.FixturesNow().Add(-2*time.Hour), time.Time(feed.LastActivityAt.Value), time.Second)
}

// A message that arrives while the executor is away is refused as one to send again, and is recorded when it
// is: with the same Key, at the same address, once.
//
// request sequence: the second request is the first one sent again, which is the rule.
func TestARemoteEventFeedTakesAgainTheMessageAnOutageInterrupted(t *testing.T) {
	var offline atomic.Bool
	env := testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, versionedEventFeed(), grpc.UnaryInterceptor(
		func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			if offline.Load() {
				return nil, status.Error(codes.Unavailable, "executor offline")
			}
			return next(ctx, req)
		},
	)))
	message := fixtureInputMessage(t, "segment", "track_anonymous", nil)
	offline.Store(true)
	interrupted := deliverToInput(t, env, paths.EventSourceDelivery.Link(remoteFeedID).String(), eventInputKey("tidefeedback"), message)
	offline.Store(false)

	again := deliverToInput(t, env, paths.EventSourceDelivery.Link(remoteFeedID).String(), eventInputKey("tidefeedback"), message)

	assert.Equal(t, http.StatusServiceUnavailable, interrupted.Code)
	assert.Equal(t, http.StatusOK, again.Code)
	attempts := remoteFeedAttempts(t, env)
	assert.Equal(t, []feedInput{
		{fixtures.EventInputTidewaterFeedBackendID, trackingattempts.OutcomeRejected},
		{fixtures.EventInputTidewaterFeedBackendID, trackingattempts.OutcomeAccepted},
	}, attempts)
	visitors := remoteFeedVisitors(t, env)
	assert.Equal(t, []feedVisitor{{fixtures.EventSourceTidewaterFeedID, "0f6c2a9e-3b51-4d08-a7c4-e5b19d8f3c70"}}, visitors)
}

// An Event source's settings version is an adapter decision and independent of the RPC protocol.
func versionedEventFeed() providerexec.Provider {
	feed := integrationstest.EventFeed()
	feed.Manifest.SettingsVersion, feed.Manifest.SettingsVersionsRead = 2, []uint32{2}
	return feed
}
