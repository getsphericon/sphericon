package workspaceoversight_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func hostChanges(t *testing.T, c *serviceapi.Client, cursor string, limit int32) *serviceapi.ServiceTrackingHostFeedPage {
	t.Helper()
	params := serviceapi.ServiceTrackingHostFeedListParams{}
	if cursor != "" {
		params.Cursor = serviceapi.NewOptString(cursor)
	}
	if limit > 0 {
		params.Limit = serviceapi.NewOptInt32(limit)
	}
	page, err := c.ServiceTrackingHostFeedList(t.Context(), params)
	require.NoError(t, err)
	return page
}

// hostChangesFrom reads every page from cursor and returns the entries and the cursor to save.
func hostChangesFrom(t *testing.T, c *serviceapi.Client, cursor string) (changes []serviceapi.ServiceTrackingHostChange, next string) {
	t.Helper()
	var all []serviceapi.ServiceTrackingHostChange
	for {
		page := hostChanges(t, c, cursor, 2)
		all = append(all, page.Items...)
		cursor = page.NextCursor
		if !page.HasMore {
			return all, cursor
		}
	}
}

// hostStates folds entries in order into each host's last reported state.
func hostStates(entries []serviceapi.ServiceTrackingHostChange) map[string]serviceapi.ServiceTrackingHostState {
	out := map[string]serviceapi.ServiceTrackingHostState{}
	for _, e := range entries {
		out[e.Host] = e.State
	}
	return out
}

// hostChange is one entry of the host feed: the host and the state it reports.
type hostChange struct {
	host  string
	state serviceapi.ServiceTrackingHostState
}

// hostChangeFacts is the host and state of each entry, in the feed's order.
func hostChangeFacts(entries []serviceapi.ServiceTrackingHostChange) []hostChange {
	return lo.Map(entries, func(e serviceapi.ServiceTrackingHostChange, _ int) hostChange {
		return hostChange{host: e.Host, state: e.State}
	})
}

// hostChangesOf is hostChangeFacts of the entries of the named hosts only, in the feed's order.
func hostChangesOf(entries []serviceapi.ServiceTrackingHostChange, hosts ...string) []hostChange {
	return lo.Filter(hostChangeFacts(entries), func(c hostChange, _ int) bool { return slices.Contains(hosts, c.host) })
}

func domainsReader(t *testing.T, h *harness) *serviceapi.Client {
	t.Helper()
	return h.env.ServiceClient(t, domainsOnly)
}

// setTracking moves a fixture Tracking domain to state through ent, the way the recheck job does.
// The fixture rows themselves are loaded without the log's hook.
func setTracking(t *testing.T, h *harness, ws, id int64, state trackingdomain.ServingState) {
	t.Helper()
	h.env.Feed(t, func(tx *ent.Client) error {
		// test writes: the host feed's hook fires on this state change
		return tx.Scoped(ws).TrackingDomain().UpdateOneID(id).
			SetServingState(state).Exec(t.Context())
	})
}

func TestAHostEnteringTheVerifiedStatesIsListedWithItsWorkspace(t *testing.T) {
	h := newHarness(t)

	setTracking(t, h, fixtures.AcmeID, fixtures.TrackingDomainAcmeID, trackingdomain.ServingStateDNSVerified)

	entries, _ := hostChangesFrom(t, domainsReader(t, h), "")
	require.Equal(t, []hostChange{
		{host: fixtures.TrackingDomainAcmeHost, state: serviceapi.ServiceTrackingHostStateDNSVerified},
	}, hostChangesOf(entries, fixtures.TrackingDomainAcmeHost, fixtures.TrackingDomainClaimHost), "a pending claim of another Workspace is not listed")
	acme, _ := lo.Find(entries, func(e serviceapi.ServiceTrackingHostChange) bool { return e.Host == fixtures.TrackingDomainAcmeHost })
	assert.Equal(t, testhelper.EID[serviceapi.EntityId](fixtures.AcmeID), acme.WorkspaceId)
}

func TestReplayingAHostFeedCursorReturnsTheSameEntries(t *testing.T) {
	h := newHarness(t)
	c := domainsReader(t, h)
	setTracking(t, h, fixtures.AcmeID, fixtures.TrackingDomainAcmeID, trackingdomain.ServingStateDNSVerified)
	setTracking(t, h, fixtures.AcmeID, fixtures.TrackingDomainAcmeID, trackingdomain.ServingStateServing)
	setTracking(t, h, fixtures.InitechID, fixtures.TrackingDomainDNSVerifiedID, trackingdomain.ServingStatePending)

	first := hostChanges(t, c, "", 1)
	require.True(t, first.HasMore)
	replayed := hostChanges(t, c, "", 1)
	assert.Equal(t, first, replayed)

	// The pages after the first one, and the first, are the whole feed in order; this Workspace's
	// changes are among its entries in the order they were written.
	all, _ := hostChangesFrom(t, c, "")
	assert.Equal(t, []hostChange{
		{host: fixtures.TrackingDomainAcmeHost, state: serviceapi.ServiceTrackingHostStateDNSVerified},
		{host: fixtures.TrackingDomainAcmeHost, state: serviceapi.ServiceTrackingHostStateServing},
		{host: fixtures.TrackingDomainDNSVerifiedHost, state: serviceapi.ServiceTrackingHostStateRemoved},
	}, hostChangesOf(all, fixtures.TrackingDomainAcmeHost, fixtures.TrackingDomainDNSVerifiedHost))
	rest, end := hostChangesFrom(t, c, first.NextCursor)
	assert.Equal(t, hostChangeFacts(all), slices.Concat(hostChangeFacts(first.Items), hostChangeFacts(rest)), "the first page and the rest are the feed")
	empty := hostChanges(t, c, end, 10)
	assert.Empty(t, empty.Items)
	assert.Equal(t, end, empty.NextCursor, "an empty page keeps the cursor")
}

func TestAHostThatLeavesTheVerifiedStatesIsReportedRemoved(t *testing.T) {
	h := newHarness(t)
	c := domainsReader(t, h)
	_, saved := hostChangesFrom(t, c, "")

	setTracking(t, h, fixtures.InitechID, fixtures.TrackingDomainDNSVerifiedID, trackingdomain.ServingStatePending)
	h.env.Feed(t, func(tx *ent.Client) error {
		// test writes: the host feed's hook fires on this delete of a Tracking domain, which the feed reports as its host removed
		return tx.Scoped(fixtures.UmbrellaID).TrackingDomain().
			DeleteOneID(fixtures.TrackingDomainRetiredID).Exec(t.Context())
	})
	setTracking(t, h, fixtures.AcmeID, fixtures.TrackingDomainAcmeID, trackingdomain.ServingStateServing)

	got, saved := hostChangesFrom(t, c, saved)
	assert.Equal(t, map[string]serviceapi.ServiceTrackingHostState{
		fixtures.TrackingDomainDNSVerifiedHost: serviceapi.ServiceTrackingHostStateRemoved,
		fixtures.TrackingDomainRetiredHost:     serviceapi.ServiceTrackingHostStateRemoved,
		fixtures.TrackingDomainAcmeHost:        serviceapi.ServiceTrackingHostStateServing,
	}, hostStates(got))

	again, _ := hostChangesFrom(t, c, saved)
	assert.Empty(t, again, "an unchanged host is not reported again")
}

func TestAHostMovingFromDNSVerifiedToServingIsOneEntry(t *testing.T) {
	h := newHarness(t)
	c := domainsReader(t, h)
	_, saved := hostChangesFrom(t, c, "")

	setTracking(t, h, fixtures.InitechID, fixtures.TrackingDomainDNSVerifiedID, trackingdomain.ServingStateServing)

	got, _ := hostChangesFrom(t, c, saved)
	assert.Equal(t, []hostChange{
		{host: fixtures.TrackingDomainDNSVerifiedHost, state: serviceapi.ServiceTrackingHostStateServing},
	}, hostChangeFacts(got))
}

// A retired host is still served: retiring it is no change for the edge.
func TestRetiringAHostIsNotReported(t *testing.T) {
	h := newHarness(t)
	c := domainsReader(t, h)
	_, saved := hostChangesFrom(t, c, "")

	h.env.Feed(t, func(tx *ent.Client) error {
		// test writes: the host feed's hook fires on this retirement, which it does not report
		return tx.Scoped(fixtures.UmbrellaID).TrackingDomain().
			UpdateOneID(fixtures.TrackingDomainServingID).SetRotationState(trackingdomain.RotationStateRetired).Exec(t.Context())
	})

	got, _ := hostChangesFrom(t, c, saved)
	assert.Empty(t, got)
}

func TestAnInvalidHostFeedCursorIsABadRequest(t *testing.T) {
	h := newHarness(t)

	_, err := domainsReader(t, h).ServiceTrackingHostFeedList(t.Context(),
		serviceapi.ServiceTrackingHostFeedListParams{Cursor: serviceapi.NewOptString("not-a-cursor!")})
	testhelper.ServiceRefusal(t, err, http.StatusBadRequest)
}

func TestReadingTheHostFeedNeedsTheDomainsReadScope(t *testing.T) {
	h := newHarness(t)

	for name, value := range map[string]string{
		"workspaces and usage and holds": primary,
		"usage only":                     readOnly,
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/domains/changes", nil)
		req.Header.Set("Authorization", "Bearer "+value)
		h.env.Internal.ServeHTTP(rec, req)
		assert.Equalf(t, http.StatusForbidden, rec.Code, name)
	}
	page := hostChanges(t, domainsReader(t, h), "", 1)
	assert.NotNil(t, page)
}

func TestWithoutALicenseTheHostFeedIsNotServed(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/domains/changes", nil)
	req.Header.Set("Authorization", "Bearer "+primary)
	env.Server.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
