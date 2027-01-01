package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// A paused store Connection acknowledges what its store sends, keeps it waiting and processes it on
// resume in order of receipt. Reconciliation preserves the accepted fact and recovers a missed live purchase (ADR 0324).

// newWaitingStore is a paused store with one purchase told twice, and the jobs worked.
func newWaitingStore(t *testing.T, mode string) *liveStore {
	t.Helper()
	s := newLiveStore(t, mode, pausedStore)
	s.sells(t, "42", "19.00", "USD", fixtures.ContactStorefrontDanEmail)
	s.sells(t, "42", "19.00", "USD", fixtures.ContactStorefrontDanEmail)
	s.work(t)
	return s
}

// resume ends the pause and works what waited.
func (s *liveStore) resume(t *testing.T) {
	t.Helper()
	// test writes: a sequence under test, the resume of a store with deliveries that waited.
	_, err := testhelper.Module[*connections.Module](s.env).SetPaused(t.Context(), s.scope(), s.account, false)
	require.NoError(t, err)
	s.work(t)
}

func TestAPausedStoresWebhook(t *testing.T) {
	for name, tc := range map[string]struct {
		authentic bool
		status    int
		kept      []businesseventprocessing.State
	}{
		"signed":            {true, http.StatusOK, []businesseventprocessing.State{businesseventprocessing.Pending}},
		"signed by another": {false, http.StatusForbidden, []businesseventprocessing.State{}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newLiveStore(t, "embedded", pausedStore)

			status := s.orders.post(t, s.env, s.path(t), "42", s.shop, "19.00", s.soldAt.UTC().Format(time.RFC3339), fixtures.ContactStorefrontDanEmail, tc.authentic)

			assert.Equal(t, tc.status, status)
			s.work(t)
			kept := s.states(t)
			assert.Equal(t, tc.kept, kept)
		})
	}
}

// A delivery that waits is kept once and however old it grows: the sweep ends only settled ones.
func TestSiteConnectionsGetCountsTheDeliveriesThatWait(t *testing.T) {
	for name, tc := range map[string]struct {
		prepare func(t *testing.T, s *liveStore)
		waiting int64
	}{
		"told twice":       {func(*testing.T, *liveStore) {}, 1},
		"31 days old":      {func(t *testing.T, s *liveStore) { t.Helper(); s.after(t, 31*24*time.Hour) }, 1},
		"after the resume": {func(t *testing.T, s *liveStore) { t.Helper(); s.resume(t) }, 0},
	} {
		t.Run(name, func(t *testing.T) {
			s := newWaitingStore(t, "embedded")
			tc.prepare(t, s)
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account)}

			store, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.waiting, store.WaitingDeliveries)
		})
	}
}

func TestSiteConnectionsResumeProcessesWhatWaited(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			s := newWaitingStore(t, mode)
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteConnectionsResumeParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account)}

			store, err := owner.SiteConnectionsResume(t.Context(), params)

			require.NoError(t, err)
			assert.False(t, store.Paused)
			s.work(t)
			states := s.states(t)
			assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Applied}, states)
			stored := s.env.Unscoped.Connection.GetX(t.Context(), s.account)
			assert.False(t, stored.Paused)
		})
	}
}

// reconciled has the store list a conflicting amount of the recorded purchase and a live one it never told of.
func (s *liveStore) reconciled(t *testing.T) {
	t.Helper()
	s.resume(t)
	s.changed = []string{s.listed(t, "42", "99.00", fixtures.ContactStorefrontDanEmail), s.listed(t, "43", "7.00", fixtures.ContactStorefrontEliEmail)}
	s.clock.Advance(time.Hour + 6*time.Minute)
	s.env.ReconcileStreams(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
}

func TestAPausedStoresPurchaseIsRevenueAfterTheResume(t *testing.T) {
	for name, tc := range map[string]struct {
		mode    string
		prepare func(t *testing.T, s *liveStore)
		total   siteapi.MoneyAmount
		orders  int32
	}{
		"paused":                            {"embedded", func(*testing.T, *liveStore) {}, "0", 0},
		"resumed":                           {"embedded", func(t *testing.T, s *liveStore) { t.Helper(); s.resume(t) }, "19.00", 1},
		"reconciled":                        {"embedded", func(t *testing.T, s *liveStore) { t.Helper(); s.reconciled(t) }, "26.00", 2},
		"reconciled by the remote executor": {"grpc", func(t *testing.T, s *liveStore) { t.Helper(); s.reconciled(t) }, "26.00", 2},
	} {
		t.Run(name, func(t *testing.T) {
			s := newWaitingStore(t, tc.mode)
			tc.prepare(t, s)
			owner := s.env.SiteActor(t, s.owner)

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), s.weekParams())

			require.NoError(t, err)
			assert.Equal(t, tc.total, revenue.Current.Total)
			assert.Equal(t, tc.orders, revenue.Current.Orders)
		})
	}
}

func TestAPausedStoresPurchaseEnrollsItsBuyerAfterTheResume(t *testing.T) {
	dan, eli := eid(fixtures.ContactStorefrontDanID), eid(fixtures.ContactStorefrontEliID)
	for name, tc := range map[string]struct {
		prepare  func(t *testing.T, s *liveStore)
		enrolled []siteapi.EntityID
	}{
		"resumed":    {func(t *testing.T, s *liveStore) { t.Helper(); s.resume(t) }, []siteapi.EntityID{dan}},
		"reconciled": {func(t *testing.T, s *liveStore) { t.Helper(); s.reconciled(t) }, []siteapi.EntityID{dan, eli}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newWaitingStore(t, "embedded")
			tc.prepare(t, s)
			owner := s.env.SiteActor(t, s.owner)

			enrollments, err := owner.SiteEnrollmentsList(t.Context(), s.enrollmentParams())

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.enrolled, enrolledContacts(enrollments))
		})
	}
}
