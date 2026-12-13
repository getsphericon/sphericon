package usages_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	entusage "github.com/getsphericon/sphericon/ent/usage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func at(y int, m time.Month, d, h int) time.Time { return time.Date(y, m, d, h, 0, 0, 0, time.UTC) }

var (
	jan = at(2027, time.January, 1, 0)
	feb = at(2027, time.February, 1, 0)
)

// month is the first instant of the calendar month n months back from now, the way the Meter
// fixtures' monthAgo places their rows; moment is a day and hour inside it.
func month(n int) time.Time { return usages.PeriodOf(time.Now()).AddDate(0, -n, 0) }

func moment(n, day, hour int) time.Time {
	return month(n).AddDate(0, 0, day-1).Add(time.Duration(hour) * time.Hour)
}

// refresh is what the job's fan-out does under lic, on a clock stopped at now: a Refresh of every
// Workspace Due lists, with their failures joined.
func refresh(t *testing.T, env *testhelper.TestEnv, lic *licensekey.License, now time.Time) error {
	t.Helper()
	m := usages.New(env.DB, lic, func() time.Time { return now })
	due, err := m.Due(t.Context())
	require.NoError(t, err)
	errs := make([]error, 0, len(due))
	for _, ws := range due {
		errs = append(errs, m.Refresh(t.Context(), ws))
	}
	return errors.Join(errs...)
}

// workspaceIDOf is the Workspace a listed usage belongs to.
func workspaceIDOf(w usages.WorkspaceUsage, _ int) int64 { return w.WorkspaceID }

// usage is the module whose reads the tests check what a refresh stored with.
func usage(env *testhelper.TestEnv) *usages.Module { return usages.New(env.DB, nil, time.Now) }

// settle moves a pending fixture message of Meter to sent at `when`: the send arrives after the
// moment a test first measured.
func settle(t *testing.T, env *testhelper.TestEnv, key string, when time.Time) {
	t.Helper()
	// test writes: the send settling after the measurement is the late writer the refresh is checked against
	require.NoError(t, env.DB.Scoped(fixtures.MeterID).OutboundMessage().Update().
		Where(outboundmessage.IdempotencyKey("meter:"+key)).
		SetDeliveryState(outboundmessage.DeliveryStateSent).SetSentAt(when).Exec(t.Context()))
}

// figure is Meter's emails_sent figure of the period, failing when there is none.
func figure(t *testing.T, env *testhelper.TestEnv, period time.Time) usages.Figure {
	t.Helper()
	return figureFor(t, env, fixtures.MeterID, period, usages.EmailsSent)
}

// listAll reads every page of the period's usage listing, whatever the number of Workspaces.
func listAll(t *testing.T, env *testhelper.TestEnv, period time.Time) []usages.WorkspaceUsage {
	t.Helper()
	var all []usages.WorkspaceUsage
	for p := 1; ; p++ {
		page, err := usage(env).List(t.Context(), period, pagination.Params{Page: p, PageSize: 100})
		require.NoError(t, err)
		all = append(all, page.Items...)
		if p >= page.TotalPages {
			return all
		}
	}
}

func figureFor(t *testing.T, env *testhelper.TestEnv, workspaceID int64, period time.Time, metric usages.Metric) usages.Figure {
	t.Helper()
	for _, w := range listAll(t, env, period) {
		if w.WorkspaceID != workspaceID {
			continue
		}
		for _, f := range w.Figures {
			if f.Metric == metric {
				return f
			}
		}
	}
	require.Failf(t, "no figure", "workspace %d has no %s figure for %s", workspaceID, metric, period.Format("2006-01"))
	return usages.Figure{}
}

func TestThePeriodIsTheCalendarMonthInUTC(t *testing.T) {
	zone := time.FixedZone("far east", 14*3600)
	got := usages.PeriodOf(time.Date(2027, time.February, 1, 5, 0, 0, 0, zone))

	assert.Equal(t, at(2027, time.January, 1, 0), got, "05:00 on 1 Feb at +14:00 is still January in UTC")
	assert.Equal(t, feb, usages.PeriodOf(at(2027, time.February, 28, 23)))
}

// meterPending is the number of pending email messages Meter's fixtures hold, in every month.
const meterPending = 4

func TestEmailsSentCountsOnePerRecipientOverAllSurfacesAndNeverASkippedOrFailedOne(t *testing.T) {
	env := testhelper.Setup(t)
	// Meter's month 17 holds three sends (a Broadcast, an Automation, a Transactional), one skipped
	// and one failed; the first instant of the next month holds a fourth.
	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, month(16).Add(time.Hour))
	require.NoError(t, err)

	f := figure(t, env, month(17))
	assert.EqualValues(t, 3, f.Value)
	assert.True(t, f.Final)
}

func TestLiveUsageReportsSendsStillInFlightApartFromEmailsSent(t *testing.T) {
	env := testhelper.Setup(t)
	now := moment(14, 10, 12)
	lic := testhelper.License(t, licensekey.FeatureStaff)

	err := refresh(t, env, lic, now)
	require.NoError(t, err)

	f := figure(t, env, month(14))
	assert.EqualValues(t, 1, f.Value, "an in-flight send is not yet sent")
	assert.False(t, f.Final)
	assert.True(t, f.ComputedAt.Equal(now), "computed_at is the time of the refresh")
	inFlight := figureFor(t, env, fixtures.MeterID, month(14), usages.InFlightSends)
	assert.EqualValues(t, meterPending, inFlight.Value, "every pending email of the Workspace is in flight, whatever its month")
	assert.False(t, inFlight.Final)
}

func TestLiveUsageIsRefreshedAndNeverRecountedOnRead(t *testing.T) {
	env := testhelper.Setup(t)
	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, moment(12, 10, 12))
	require.NoError(t, err)
	settle(t, env, "late", moment(12, 10, 13))

	read := figure(t, env, month(12))
	assert.EqualValues(t, 0, read.Value, "a read does not recount")

	err = refresh(t, env, lic, moment(12, 10, 14))
	require.NoError(t, err)
	refreshed := figure(t, env, month(12))
	assert.EqualValues(t, 1, refreshed.Value)
}

func TestAClosedSnapshotNeverChangesAndARerunIsTheSame(t *testing.T) {
	env := testhelper.Setup(t)
	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, month(9).Add(time.Minute))
	require.NoError(t, err)
	closed := figure(t, env, month(10))

	// A message dated inside the closed month is accepted after the close, and the job runs again.
	settle(t, env, "closed-straggler", moment(10, 20, 10))
	err = refresh(t, env, lic, month(9).Add(time.Hour))
	require.NoError(t, err)
	err = refresh(t, env, lic, month(9).Add(2*time.Hour))
	require.NoError(t, err)

	rerun := figure(t, env, month(10))
	assert.Equal(t, closed.Value, rerun.Value)
	assert.EqualValues(t, 1, rerun.Value)
	assert.True(t, closed.ComputedAt.Equal(rerun.ComputedAt))
}

func TestALateRunClosesEveryElapsedPeriodWithTheSameFiguresAsAnOnTimeRun(t *testing.T) {
	env := testhelper.Setup(t)
	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, month(7).Add(24*time.Hour))
	require.NoError(t, err, "an early run leaves the first month open")

	err = refresh(t, env, lic, moment(4, 9, 0))
	require.NoError(t, err)

	for period, want := range map[time.Time]int64{month(7): 1, month(6): 2, month(5): 1} {
		f := figure(t, env, period)
		assert.Equal(t, want, f.Value, period.Format("2006-01"))
		assert.True(t, f.Final, period.Format("2006-01"))
	}
}

func TestAMessageInFlightAtTheCloseIsCountedInThePeriodItWasSentIn(t *testing.T) {
	env := testhelper.Setup(t)
	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, month(2).Add(time.Minute))
	require.NoError(t, err)
	closedBefore := figure(t, env, month(3))
	assert.EqualValues(t, 0, closedBefore.Value, "a send not yet accepted is not in a snapshot")

	settle(t, env, "close-inflight", month(2).Add(2*time.Minute))
	err = refresh(t, env, lic, month(2).Add(time.Hour))
	require.NoError(t, err)

	closedAfter := figure(t, env, month(3))
	assert.EqualValues(t, 0, closedAfter.Value)
	sentIn := figure(t, env, month(2))
	assert.EqualValues(t, 1, sentIn.Value)
}

func TestNothingIsMaterializedWithoutTheStaffLicense(t *testing.T) {
	env := testhelper.Setup(t)
	for _, lic := range []*licensekey.License{nil, testhelper.License(t), testhelper.License(t, licensekey.FeatureAudit)} {
		err := refresh(t, env, lic, month(5))
		require.NoError(t, err)
	}

	listed := listAll(t, env, month(7))
	assert.Empty(t, listed, "the refreshes stored nothing")
}

func TestListPagesEveryWorkspaceByIdAndDefaultsNothingItselfToARowlessPeriod(t *testing.T) {
	env := testhelper.Setup(t)
	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, month(6).Add(time.Hour))
	require.NoError(t, err)

	all := listAll(t, env, month(6))
	first, err := usage(env).List(t.Context(), month(6), pagination.Params{Page: 1, PageSize: 1})
	require.NoError(t, err)
	second, err := usage(env).List(t.Context(), month(6), pagination.Params{Page: 2, PageSize: 1})
	require.NoError(t, err)

	// Bluth is discarded and Maya's four Workspaces (Brightpath, Lakeside, Orbit and Sandbox) are
	// created after the period: they have no figure.
	allIDs := lo.Map(all, workspaceIDOf)
	assert.IsIncreasing(t, allIDs, "the Workspaces are listed by id")
	assert.Subset(t, allIDs, []int64{fixtures.AcmeID, fixtures.GlobexID, fixtures.MeterID}, "these Workspaces have a figure")
	assert.NotContains(t, allIDs, int64(fixtures.BluthID))
	assert.Equal(t, first.TotalItems, second.TotalItems, "every page reports the same total")
	firstIDs := lo.Map(first.Items, workspaceIDOf)
	require.Equal(t, []int64{fixtures.AcmeID}, firstIDs)
	secondIDs := lo.Map(second.Items, workspaceIDOf)
	require.Equal(t, []int64{fixtures.GlobexID}, secondIDs)
	assert.Equal(t, month(6), first.Items[0].Period)
}

func TestAWorkspaceThatFailsLeavesTheOthersToClose(t *testing.T) {
	env := testhelper.Setup(t)
	boom := errors.New("boom")
	env.Unscoped.Usage.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if id, ok := m.(interface{ WorkspaceID() (int64, bool) }); ok {
				if ws, set := id.WorkspaceID(); set && ws == fixtures.AcmeID {
					return nil, boom
				}
			}
			return next.Mutate(ctx, m)
		})
	})
	m := usages.New(env.DB, testhelper.License(t, licensekey.FeatureStaff), func() time.Time { return month(6).Add(time.Hour) })

	acme := m.Refresh(t.Context(), fixtures.AcmeID)
	globex := m.Refresh(t.Context(), fixtures.GlobexID)

	require.ErrorIs(t, acme, boom)
	require.NoError(t, globex)
	ids := lo.Map(listAll(t, env, month(6)), workspaceIDOf)
	assert.Contains(t, ids, int64(fixtures.GlobexID), "Globex closes its own period")
	assert.NotContains(t, ids, int64(fixtures.AcmeID))
}

// The job fans out over the live Workspaces only, and a Workspace that entered its deletion window
// after the tick queued its job is left alone when the job runs.
func TestRefreshSkipsAWorkspaceInItsDeletionWindow(t *testing.T) {
	env := testhelper.Setup(t) // Bluth has been in its deletion window for 5 days
	now := time.Now().Truncate(time.Second)
	m := usages.New(env.DB, testhelper.License(t, licensekey.FeatureStaff), func() time.Time { return now })

	due, err := m.Due(t.Context())
	require.NoError(t, err)
	require.NoError(t, m.Refresh(t.Context(), fixtures.BluthID))
	stored, err := env.DB.Scoped(fixtures.BluthID).Usage().Query().Where(entusage.ComputedAt(now)).All(t.Context())
	require.NoError(t, err)

	assert.Contains(t, due, int64(fixtures.AcmeID), "live Workspaces are still measured")
	assert.NotContains(t, due, int64(fixtures.BluthID))
	assert.Empty(t, stored, "Bluth's job stores nothing")
}

// outbound adds one Outbound message to Meter's month n, in the given state and channel.
func outbound(t *testing.T, env *testhelper.TestEnv, id int64, kind outboundmessage.Kind, channel channels.Channel, state outboundmessage.DeliveryState, captured bool, when time.Time) {
	t.Helper()
	// test writes: the messages of one period, of every channel and surface, are the data under test
	c := env.DB.Scoped(fixtures.MeterID).OutboundMessage().Create().
		SetKind(kind).SetIdempotencyKey(fmt.Sprintf("usage-test:%d", id)).
		SetChannel(channel).SetDeliveryState(state).SetCaptured(captured).SetClaimedAt(when)
	if state == outboundmessage.DeliveryStateSent {
		c.SetSentAt(when)
	}
	require.NoError(t, c.Exec(t.Context()))
}

func TestEmailsSentCountsOnlyAcceptedNonCapturedEmailConfirmationRequestsIncluded(t *testing.T) {
	env := testhelper.Setup(t)
	when := moment(21, 5, 10)
	sent, pending := outboundmessage.DeliveryStateSent, outboundmessage.DeliveryStatePending
	outbound(t, env, 9100001, outboundmessage.KindBroadcast, channels.Email, sent, false, when)
	outbound(t, env, 9100002, outboundmessage.KindConfirmation, channels.Email, sent, false, when)
	outbound(t, env, 9100003, outboundmessage.KindAutomation, channels.SMS, sent, false, when)
	outbound(t, env, 9100004, outboundmessage.KindAutomation, channels.Telegram, sent, false, when)
	outbound(t, env, 9100005, outboundmessage.KindBroadcast, channels.Email, sent, true, when)
	outbound(t, env, 9100006, outboundmessage.KindBroadcast, channels.Email, pending, false, when)

	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, month(20).Add(time.Hour))
	require.NoError(t, err)

	got := figure(t, env, month(21))
	assert.EqualValues(t, 2, got.Value, "the Broadcast and the Confirmation request, both email, accepted, not captured")
}

func TestLiveUsageCountsEveryPendingEmailInFlightWhateverItsClaimTime(t *testing.T) {
	env := testhelper.Setup(t)
	pending := outboundmessage.DeliveryStatePending
	// A released claim carries the Unix epoch as its claim time until the claim moves to a lease end.
	outbound(t, env, 9100011, outboundmessage.KindBroadcast, channels.Email, pending, false, time.Unix(0, 0).UTC())
	outbound(t, env, 9100012, outboundmessage.KindBroadcast, channels.Email, pending, false, moment(21, 5, 10))
	outbound(t, env, 9100013, outboundmessage.KindBroadcast, channels.SMS, pending, false, moment(21, 5, 10))

	lic := testhelper.License(t, licensekey.FeatureStaff)
	err := refresh(t, env, lic, moment(21, 10, 12))
	require.NoError(t, err)

	got := figureFor(t, env, fixtures.MeterID, month(21), usages.InFlightSends)
	assert.EqualValues(t, meterPending+2, got.Value, "the released claim and the old one count, the SMS does not")
}
