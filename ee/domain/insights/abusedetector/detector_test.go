package abusedetector_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// support is the Instance's support contact the notices give an owner to appeal to.
const support = "support@sphericon.test"

// withSupport gives the Instance its support contact.
var withSupport = testhelper.WithConfig(func(c *config.Config) { c.SupportEmail = support })

func detector(t *testing.T, env *testhelper.TestEnv) *pass {
	t.Helper()
	return newDetector(env, testhelper.License(t, licensekey.FeatureStaff), limits)
}

// pass runs the detector at a moment a test picks: the detector reads the clock it was built
// with, which Run moves first.
type pass struct {
	detector *abusedetector.Detector
	now      time.Time
}

// outcomes is who a pass over every Workspace warned and who it froze.
type outcomes struct {
	Warned, Frozen []int64
}

// Run is what the job's fan-out does at at: a Judge of every Workspace Due lists, with who was
// warned and who frozen gathered and the failures joined.
func (p *pass) Run(ctx context.Context, at time.Time) (outcomes, error) {
	p.now = at
	var sum outcomes
	due, err := p.detector.Due(ctx)
	if err != nil {
		return sum, err
	}
	var errs []error
	for _, ws := range due {
		// test writes: Judge is the operation under test: every caller asserts which Workspaces the pass warned or froze and what it left stored
		outcome, err := p.detector.Judge(ctx, ws)
		switch outcome {
		case abusedetector.Warned:
			sum.Warned = append(sum.Warned, ws)
		case abusedetector.Frozen:
			sum.Frozen = append(sum.Frozen, ws)
		case abusedetector.Unchanged:
		}
		errs = append(errs, err)
	}
	return sum, errors.Join(errs...)
}

// newDetector is the detector over the env's bus, as the Edition builds it: what it publishes
// tells the owners through the platform sender.
func newDetector(env *testhelper.TestEnv, lic *licensekey.License, limits abusedetector.Limits) *pass {
	p := &pass{}
	watch := abusedetector.NewWatch(lic, limits, rates(env, limits), func() time.Time { return p.now })
	p.detector = abusedetector.NewDetector(env.DB, env.Bus, watch, testhelper.Module[*suspension.Suspender](env), testhelper.Module[*workspaces.Module](env))
	return p
}

// rates are the Instance's rates with the Complaint rate's floor scaled down to the tests' volume
// floor.
func rates(_ *testhelper.TestEnv, limits abusedetector.Limits) *reputation.Module {
	return reputation.New(limits.VolumeFloor, time.Now)
}

// watchAt is the staff-licensed Watch over limits, on a clock stopped at when.
func watchAt(t *testing.T, env *testhelper.TestEnv, limits abusedetector.Limits, when time.Time) *abusedetector.Watch {
	t.Helper()
	return abusedetector.NewWatch(testhelper.License(t, licensekey.FeatureStaff), limits, rates(env, limits), func() time.Time { return when })
}

// The traffic the tests judge is in fixtures/events.yml, one scenario per day offset: a test runs
// the detector at `at(days)` and sees only that scenario in the trailing 24 hours. The volumes are
// small, so the detector judges with floors of 20 instead of the default 1000: 20 sent for the Bounce
// rate, 20 deliveries to the providers that report complaints for the Complaint rate.
const (
	overDay       = 3  // Vandelay: 15% complaints, over the freeze limit; Kramerica, exempt: 50%
	floorDay      = 6  // Vandelay: 19 sent, all bounced hard, under the floor
	multiDay      = 33 // Vandelay: a clean mail domain and a news domain over the freeze limit
	warnDay       = 36 // Vandelay: 7.5% complaints, in the warning tier
	warnAgainDay  = 34 // the same traffic once more, 48 hours later
	noDeliveryDay = 39 // Vandelay: 40 sent and 25% complaints, but no delivery notices
	unjudgedDay   = 2  // Monarch, suspended, and Bluth, in its deletion window: both over the freeze limit
)

var limits = abusedetector.Limits{VolumeFloor: 20, WarnComplaintBP: 500, WarnBounceBP: 1000, FreezeComplaintBP: 1000, FreezeBounceBP: 2000}

// The scenarios at the default thresholds (0.1% and 0.3% complaints, 5% and 10% bounces), with the
// floors scaled down to 20 as in limits.
const (
	gmailWarnDay           = 42 // Vandelay: 1 complaint on 500 reporting deliveries (0.2%) and 1,000 at Gmail
	gmailFreezeDay         = 45 // Vandelay: 1 complaint on 200 reporting deliveries (0.5%) and 1,000 at Gmail
	underComplaintFloorDay = 48 // Vandelay: 2 of 40 bounced hard; 10 complaints on 19 reporting deliveries
	senderRejectionDay     = 51 // Vandelay: 40 sent, 26 Sender rejections (65%)
)

var defaultThresholds = abusedetector.Limits{VolumeFloor: 20, WarnComplaintBP: 10, WarnBounceBP: 500, FreezeComplaintBP: 30, FreezeBounceBP: 1000}

func at(days int) time.Time { return time.Now().Add(-time.Duration(days) * 24 * time.Hour) }

func TestAWorkspaceOverTheFreezeLimitIsFrozenAndItsOwnersTold(t *testing.T) {
	env := testhelper.Setup(t, withSupport)

	summary, err := detector(t, env).Run(t.Context(), at(overDay))

	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.VandelayID}, summary.Frozen)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.VandelayID)
	require.NotNil(t, ws.SuspendedAt)
	assert.Equal(t, workspace.SuspendedByKindSystem, *ws.SuspendedByKind)
	assert.Contains(t, *ws.SuspensionReason, "complaint rate 15% (6 of 40 deliveries to providers that report complaints)")
	assert.Contains(t, *ws.SuspensionReason, "mail.vandelay.test")
	assert.ElementsMatch(t, []string{fixtures.VandelayOwnerArtEmail, fixtures.VandelayOwnerCosmoEmail}, recipients(env), "both owners are told")
	for _, m := range env.SystemMail.Messages() {
		assert.Contains(t, m.Text, support)
	}
}

func suspended(t *testing.T, env *testhelper.TestEnv, ws int64) bool {
	t.Helper()
	return env.DB.Workspace.GetX(t.Context(), ws).SuspendedAt != nil
}

func recipients(env *testhelper.TestEnv) []string {
	to := make([]string, 0, len(env.SystemMail.Messages()))
	msgs := env.SystemMail.Messages()
	for i := range msgs {
		to = append(to, msgs[i].To)
	}
	return to
}

func TestNothingRunsWithoutTheStaffLicense(t *testing.T) {
	env := testhelper.Setup(t)

	for _, lic := range []*licensekey.License{nil, testhelper.License(t), testhelper.License(t, licensekey.FeatureRetention)} {
		d := newDetector(env, lic, limits)
		summary, err := d.Run(t.Context(), at(overDay))
		require.NoError(t, err)
		assert.Equal(t, outcomes{}, summary)
	}
	isSuspended := suspended(t, env, fixtures.VandelayID)
	assert.False(t, isSuspended)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestBelowTheVolumeFloorNothingHappensEvenAtAHundredPercent(t *testing.T) {
	env := testhelper.Setup(t)

	summary, err := detector(t, env).Run(t.Context(), at(floorDay)) // every send bounced hard

	require.NoError(t, err)
	assert.Equal(t, outcomes{}, summary)
	isSuspended := suspended(t, env, fixtures.VandelayID)
	assert.False(t, isSuspended)
	assert.Empty(t, env.SystemMail.Messages())
}

// A Sender rejection is no hard bounce (ADR 0267): over the volume floor, 65% of them is neither
// warned nor frozen, though 65% hard bounces would pass the freeze limit.
func TestSenderRejectionsNeitherWarnNorFreeze(t *testing.T) {
	env := testhelper.Setup(t)

	summary, err := detector(t, env).Run(t.Context(), at(senderRejectionDay))

	require.NoError(t, err)
	isSuspended := suspended(t, env, fixtures.VandelayID)
	assert.Equal(t, outcomes{}, summary)
	assert.False(t, isSuspended)
}

// Each limit at and just under its boundary, with the floor's worth of sends: a rate
// exactly at the limit reaches the tier, one event fewer does not. The scenarios are in
// fixtures/events.yml, one per day.
func TestEachLimitAtAndJustUnderItsBoundary(t *testing.T) {
	cases := []struct {
		name       string
		day        int
		wantFrozen bool
		wantWarned bool
	}{
		{"complaints at the freeze limit (10%)", 9, true, false},
		{"complaints just under the freeze limit", 12, false, true},
		{"complaints at the warning limit (5%)", 15, false, true},
		{"complaints just under the warning limit", 18, false, false},
		{"bounces at the freeze limit (20%)", 21, true, false},
		{"bounces just under the freeze limit", 24, false, true},
		{"bounces at the warning limit (10%)", 27, false, true},
		{"bounces just under the warning limit", 30, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			summary, err := detector(t, env).Run(t.Context(), at(c.day))

			require.NoError(t, err)
			isSuspended := suspended(t, env, fixtures.VandelayID)
			assert.Equal(t, c.wantFrozen, isSuspended)
			assert.Equal(t, c.wantWarned, slices.Contains(summary.Warned, fixtures.VandelayID))
			assert.Equal(t, c.wantFrozen, slices.Contains(summary.Frozen, fixtures.VandelayID))
		})
	}
}

// Complaint rate is over delivered mail (ADR 0053): with no delivery notice at all it is
// undefined, so even 25% complaints per send are not judged on this metric.
func TestWithNoDeliveryNoticesTheComplaintRateIsNotJudged(t *testing.T) {
	env := testhelper.Setup(t)
	d := detector(t, env)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.VandelayID)

	breach, err := watchAt(t, env, limits, at(noDeliveryDay)).Warning(t.Context(), env.DB.Scoped(fixtures.VandelayID), ws)
	require.NoError(t, err)
	summary, err := d.Run(t.Context(), at(noDeliveryDay))

	require.NoError(t, err)
	assert.Equal(t, abusedetector.TierNone, breach.Tier)
	assert.Equal(t, outcomes{}, summary)
	isSuspended := suspended(t, env, fixtures.VandelayID)
	assert.False(t, isSuspended)
	assert.Empty(t, env.SystemMail.Messages())
}

// The complaint tiers read the Complaint rate of the mail that can bring a complaint back (ADR 0185):
// a Workspace with most of its mail at Gmail, which reports none, is judged on its complaints at the
// providers that do. Over every delivery each scenario's rate is under the warning limit.
func TestComplaintsAtReportingProvidersAreJudgedWhenMostMailIsAtGmail(t *testing.T) {
	cases := []struct {
		name        string
		day         int
		tier        abusedetector.Tier
		denominator int
	}{
		{"0.2% of the reporting deliveries is warned", gmailWarnDay, abusedetector.TierWarn, 500},
		{"0.5% of the reporting deliveries is frozen", gmailFreezeDay, abusedetector.TierFreeze, 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			d := newDetector(env, testhelper.License(t, licensekey.FeatureStaff), defaultThresholds)
			ws := env.DB.Workspace.GetX(t.Context(), fixtures.VandelayID)

			breach, err := watchAt(t, env, defaultThresholds, at(c.day)).Warning(t.Context(), env.DB.Scoped(fixtures.VandelayID), ws)
			require.NoError(t, err)
			summary, err := d.Run(t.Context(), at(c.day))

			require.NoError(t, err)
			assert.Equal(t, c.tier, breach.Tier)
			assert.Equal(t, abusedetector.Complaint, breach.Metric)
			assert.Equal(t, 1, breach.Numerator)
			assert.Equal(t, c.denominator, breach.Denominator, "the reporting deliveries only")
			assert.Equal(t, c.tier == abusedetector.TierWarn, slices.Contains(summary.Warned, fixtures.VandelayID))
			assert.Equal(t, c.tier == abusedetector.TierFreeze, slices.Contains(summary.Frozen, fixtures.VandelayID))
			isSuspended := suspended(t, env, fixtures.VandelayID)
			assert.Equal(t, c.tier == abusedetector.TierFreeze, isSuspended)
		})
	}
}

// The Complaint rate's floor counts the deliveries to providers that report complaints (ADR 0185):
// under it the complaint tiers are silent however high the complaints run, and the bounce tiers are
// judged on sent mail as before.
func TestUnderTheComplaintRatesFloorOnlyTheBouncesAreJudged(t *testing.T) {
	env := testhelper.Setup(t)
	d := newDetector(env, testhelper.License(t, licensekey.FeatureStaff), defaultThresholds)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.VandelayID)

	breach, err := watchAt(t, env, defaultThresholds, at(underComplaintFloorDay)).Warning(t.Context(), env.DB.Scoped(fixtures.VandelayID), ws)
	require.NoError(t, err)
	summary, err := d.Run(t.Context(), at(underComplaintFloorDay))

	require.NoError(t, err)
	assert.Equal(t, abusedetector.TierWarn, breach.Tier)
	assert.Equal(t, abusedetector.Bounce, breach.Metric)
	assert.Equal(t, []int64{fixtures.VandelayID}, summary.Warned)
	assert.Empty(t, summary.Frozen)
	isSuspended := suspended(t, env, fixtures.VandelayID)
	assert.False(t, isSuspended)
}

func TestAWarningMailsEveryOwnerOnceAndFreezesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	d := detector(t, env)

	first, err := d.Run(t.Context(), at(warnDay))
	require.NoError(t, err)
	second, err := d.Run(t.Context(), at(warnDay).Add(time.Minute))
	require.NoError(t, err)

	assert.Equal(t, []int64{fixtures.VandelayID}, first.Warned)
	assert.Empty(t, second.Warned, "one email per episode, not one per hour")
	isSuspended := suspended(t, env, fixtures.VandelayID)
	assert.False(t, isSuspended)
	assert.ElementsMatch(t, []string{fixtures.VandelayOwnerArtEmail, fixtures.VandelayOwnerCosmoEmail}, recipients(env), "every owner")
	assert.Empty(t, env.CustomerMail.Messages(), "the notice never goes through the Workspace's own Integration")
	assert.Contains(t, env.SystemMail.Messages()[0].Text, "mail.vandelay.test")
}

func TestARecoveredWorkspaceStartsANewEpisodeWhenItReEntersTheTier(t *testing.T) {
	env := testhelper.Setup(t)
	d := detector(t, env)
	_, err := d.Run(t.Context(), at(warnDay))
	require.NoError(t, err)
	warnedOwners := recipients(env)
	require.ElementsMatch(t, []string{fixtures.VandelayOwnerArtEmail, fixtures.VandelayOwnerCosmoEmail}, warnedOwners)

	recovered, err := d.Run(t.Context(), at(warnDay-1)) // the old traffic has left the 24-hour window
	require.NoError(t, err)
	assert.Empty(t, recovered.Warned)

	again, err := d.Run(t.Context(), at(warnAgainDay)) // the same traffic, once more
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.VandelayID}, again.Warned)
	warnedTwice := recipients(env)
	assert.ElementsMatch(t, []string{fixtures.VandelayOwnerArtEmail, fixtures.VandelayOwnerCosmoEmail, fixtures.VandelayOwnerArtEmail, fixtures.VandelayOwnerCosmoEmail}, warnedTwice)
}

// A warning whose mail fails is not warned again by the next pass: the episode is marked with the
// warning, and the warning's send is retried on its own until the owners have it.
func TestAWarningWhoseMailFailedIsRetriedByItsSend(t *testing.T) {
	env := testhelper.Setup(t)
	d := detector(t, env)
	env.SystemMail.SetErr(assert.AnError)

	warned, err := d.Run(t.Context(), at(warnDay))
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.VandelayID}, warned.Warned)
	assert.Empty(t, env.SystemMail.Messages(), "the send failed")

	env.SystemMail.SetErr(nil)
	again, err := d.Run(t.Context(), at(warnDay))
	require.NoError(t, err)
	assert.Empty(t, again.Warned, "the episode is already warned")
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	assert.ElementsMatch(t, []string{fixtures.VandelayOwnerArtEmail, fixtures.VandelayOwnerCosmoEmail}, recipients(env))
}

func TestAnyOneOfSeveralDomainsFreezesTheWholeWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	summary, err := detector(t, env).Run(t.Context(), at(multiDay))

	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.VandelayID}, summary.Frozen)
	assert.Contains(t, *env.DB.Workspace.GetX(t.Context(), fixtures.VandelayID).SuspensionReason, "news.vandelay.test")
}

func TestAFreezeIsAuditedAsTheSystemAndSendsNoWarning(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := detector(t, env).Run(t.Context(), at(overDay))
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	entry, err := env.DB.Scoped(fixtures.VandelayID).AuditEntry().Query().
		Where(auditentry.Action(events.ActionWorkspaceSuspend)).Only(t.Context())
	require.NoError(t, err, "exactly one suspension is audited")
	assert.Equal(t, auditentry.ActorKindSystem, entry.ActorKind)
	for _, m := range env.SystemMail.Messages() {
		assert.Contains(t, m.Subject, "suspended", "a direct freeze mails the freeze notice only")
	}
}

func TestAFailedFreezeNoticeLeavesTheFreezeInPlace(t *testing.T) {
	env := testhelper.Setup(t)
	env.SystemMail.SetErr(assert.AnError)

	summary, err := detector(t, env).Run(t.Context(), at(overDay))

	require.NoError(t, err, "logged, not retried: a suspended Workspace is skipped from now on")
	assert.Equal(t, []int64{fixtures.VandelayID}, summary.Frozen)
	isSuspended := suspended(t, env, fixtures.VandelayID)
	assert.True(t, isSuspended)
}

func TestASuspendedWorkspaceIsSkippedAndKeepsItsFirstActorAndReason(t *testing.T) {
	env := testhelper.Setup(t)

	summary, err := detector(t, env).Run(t.Context(), at(unjudgedDay))

	require.NoError(t, err)
	assert.Equal(t, outcomes{}, summary)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.MonarchID)
	assert.Equal(t, workspace.SuspendedByKindStaff, *ws.SuspendedByKind)
	assert.Equal(t, "chargeback", *ws.SuspensionReason)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestTheDetectorNeverLiftsASuspension(t *testing.T) {
	env := testhelper.Setup(t)
	d := detector(t, env)
	_, err := d.Run(t.Context(), at(overDay))
	require.NoError(t, err)

	_, err = d.Run(t.Context(), at(overDay-2)) // clean by then

	require.NoError(t, err)
	vandelaySuspended := suspended(t, env, fixtures.VandelayID)
	assert.True(t, vandelaySuspended)
	hooliSuspended := suspended(t, env, fixtures.HooliID)
	assert.True(t, hooliSuspended, "a suspension by anyone else stands too")
}

func TestAnExemptWorkspaceIsNeitherWarnedNorFrozenButCanBeSuspendedByHand(t *testing.T) {
	env := testhelper.Setup(t)

	summary, err := detector(t, env).Run(t.Context(), at(overDay)) // Kramerica is at 50% complaints

	require.NoError(t, err)
	assert.NotContains(t, summary.Frozen, fixtures.KramericaID)
	assert.NotContains(t, summary.Warned, fixtures.KramericaID)
	isSuspended := suspended(t, env, fixtures.KramericaID)
	assert.False(t, isSuspended)
	assert.NotContains(t, recipients(env), fixtures.KramericaOwnerNewmanEmail)
	// test writes: the manual Suspend of an exempt Workspace is the operation under test: an exemption must not block it
	changed, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.KramericaID, suspension.SuspendInput{By: suspension.CLI, Reason: "verified abuse"})
	require.NoError(t, err)
	assert.True(t, changed, "an exemption is not a loophole for real abuse")
}

// The clearance scenario is Strict's traffic at day 0 in fixtures/events.yml (Kramerica's, for a
// Workspace that is not exempt): over the freeze limit an hour ago, 19 sent with 3 complaints an hour
// ahead and the 20th send two hours ahead.
func TestAfterAnUnsuspendOnlyNewerEventsCountUntilTheFloorIsMetAgain(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Now()
	d := detector(t, env)
	_, err := d.Run(t.Context(), now)
	require.NoError(t, err)
	isSuspended := suspended(t, env, fixtures.StrictID)
	require.True(t, isSuspended)
	// test writes: the clearance is the transition under test: the later runs count only the events newer than it
	_, err = testhelper.Module[*suspension.Suspender](env).Unsuspend(t.Context(), fixtures.StrictID, suspension.StaffMember(1))
	require.NoError(t, err)

	immediately, err := d.Run(t.Context(), now.Add(time.Minute))
	require.NoError(t, err)
	assert.Empty(t, immediately.Frozen, "the same old complaints do not freeze a cleared sender again")

	underFloor, err := d.Run(t.Context(), now.Add(90*time.Minute))
	require.NoError(t, err)
	assert.Empty(t, underFloor.Frozen, "under the floor since the clearance")

	refrozen, err := d.Run(t.Context(), now.Add(3*time.Hour)) // the 20th send is in
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.StrictID}, refrozen.Frozen)
}

func TestUnsuspendingRecordsTheClearance(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Unsuspend is the operation under test: it records the clearance the assertion reads
	_, err := testhelper.Module[*suspension.Suspender](env).Unsuspend(t.Context(), fixtures.HooliID, suspension.StaffMember(1))
	require.NoError(t, err)

	assert.NotNil(t, env.DB.Workspace.GetX(t.Context(), fixtures.HooliID).ClearedAt)
}

func TestTheDashboardWarningIsTheDetectorsOwnComputation(t *testing.T) {
	env := testhelper.Setup(t)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.VandelayID)

	breach, err := watchAt(t, env, limits, at(warnDay)).Warning(t.Context(), env.DB.Scoped(fixtures.VandelayID), ws)

	require.NoError(t, err)
	assert.Equal(t, abusedetector.TierWarn, breach.Tier)
	assert.Equal(t, abusedetector.Complaint, breach.Metric)
	assert.Equal(t, "mail.vandelay.test", breach.Domain)
}

func TestAWarnedWorkspaceThatIsThenSuspendedByHandEndsItsEpisode(t *testing.T) {
	env := testhelper.Setup(t)
	d := detector(t, env)
	_, err := d.Run(t.Context(), at(warnDay))
	require.NoError(t, err)
	warned := env.DB.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(fixtures.VandelayID)).OnlyX(t.Context())
	require.NotNil(t, warned.AbuseWarningNotifiedAt)

	// test writes: the manual Suspend is the step under test: the next detector run must end the Warning episode it finds
	_, err = testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.VandelayID, suspension.SuspendInput{By: suspension.CLI, Reason: "manual"})
	require.NoError(t, err)
	_, err = d.Run(t.Context(), at(warnDay).Add(time.Minute))

	require.NoError(t, err)
	ended := env.DB.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(fixtures.VandelayID)).OnlyX(t.Context())
	assert.Nil(t, ended.AbuseWarningNotifiedAt)
}

func TestAWorkspaceInItsDeletionWindowIsNotJudged(t *testing.T) {
	env := testhelper.Setup(t)

	summary, err := detector(t, env).Run(t.Context(), at(unjudgedDay))

	require.NoError(t, err)
	assert.Equal(t, outcomes{}, summary)
	isSuspended := suspended(t, env, fixtures.BluthID)
	assert.False(t, isSuspended)
	assert.Empty(t, env.SystemMail.Messages())
}

// A job the tick queued judges its Workspace as it stands when the job runs: one suspended or in
// its deletion window since then is left alone.
func TestAJobForAWorkspaceThatLeftTheDetectorsReachChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	d := detector(t, env)
	d.now = at(unjudgedDay)

	monarch, err := d.detector.Judge(t.Context(), fixtures.MonarchID)
	require.NoError(t, err)
	bluth, err := d.detector.Judge(t.Context(), fixtures.BluthID)
	require.NoError(t, err)
	reason := env.DB.Workspace.GetX(t.Context(), fixtures.MonarchID).SuspensionReason
	bluthSuspended := suspended(t, env, fixtures.BluthID)

	assert.Equal(t, abusedetector.Unchanged, monarch)
	assert.Equal(t, "chargeback", *reason)
	assert.Equal(t, abusedetector.Unchanged, bluth)
	assert.False(t, bluthSuspended)
}
