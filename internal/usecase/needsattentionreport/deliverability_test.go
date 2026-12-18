package needsattentionreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// The traffic the deliverability warning judges is in fixtures/events.yml, one scenario per run of
// days: a test moves the clock back to a day, so the trailing 7 days hold only the Events up to it.
// The warning's limits are fixed and the Instance has no license for it: every test runs without one.
const (
	quietDay = 60 // Vandelay sent nothing over the 7 days before it
	// Hard bounces (mail.vandelay.test sent 200; news.vandelay.test sent 9 and all 9 bounced hard).
	nineBouncesDay    = 80 // 9 of 200: under the count
	bouncesAtLimitDay = 79 // 10 of 200 (5%): the limit exactly
	bouncesUnderDay   = 78 // 10 of 201 (4.97%): under the share
	bouncesStaleDay   = 71 // the 10 bounces are over 7 days old
	// Complaints (mail.vandelay.test, 1 complaint at yahoo-hosted.test through ses).
	underFloorDay        = 90 // 1 of 999 deliveries: the Complaint rate is undefined
	complaintsAtLimitDay = 89 // 1 of 1,000 (0.1%): the limit exactly
	complaintsUnderDay   = 88 // 1 of 1,001: under it
)

func daysAgo(days int) func() time.Time {
	return func() time.Time { return time.Now().Add(-time.Duration(days) * 24 * time.Hour) }
}

// warningsAt is the deliverability warnings among the items of Vandelay with the clock at day.
func warningsAt(t *testing.T, day int) []needsattentionreport.Item {
	t.Helper()
	env := testhelper.Setup(t, testhelper.WithoutLicense(), testhelper.WithClock(daysAgo(day)))
	var warnings []needsattentionreport.Item
	items := itemsOf(t, env, fixtures.VandelayID)
	for i := range items {
		if items[i].Kind == needsattentionreport.KindDeliverabilityWarning {
			warnings = append(warnings, items[i])
		}
	}
	return warnings
}

func TestTenHardBouncesAtFivePercentAreADeliverabilityWarningWithNoLicense(t *testing.T) {
	warnings := warningsAt(t, bouncesAtLimitDay)

	// news.vandelay.test bounced 9 of 9: nine are no warning
	domains := lo.Map(warnings, func(w needsattentionreport.Item, _ int) string { return w.Abuse.Domain })
	require.Equal(t, []string{fixtures.SendingDomainVandelayDomain}, domains)
	warning := warnings[0]
	assert.Equal(t, needsattentionreport.SeverityDegraded, warning.Severity)
	assert.Equal(t, reputation.MetricBounce, warning.Abuse.Metric)
	assert.Equal(t, 10, warning.Abuse.Numerator, "the counts behind the rate")
	assert.Equal(t, 200, warning.Abuse.Denominator)
	assert.InDelta(t, 0.05, warning.Abuse.Rate(), 1e-9)
}

func TestTenHardBouncesUnderFivePercentAreNoWarning(t *testing.T) {
	warnings := warningsAt(t, bouncesUnderDay)

	assert.Empty(t, warnings)
}

func TestNineHardBouncesAreNoWarningWhateverTheirShare(t *testing.T) {
	// mail.vandelay.test: 9 of 200; news.vandelay.test: 9 of 9, all of what it sent.
	warnings := warningsAt(t, nineBouncesDay)

	assert.Empty(t, warnings)
}

func TestHardBouncesOlderThanSevenDaysDoNotCount(t *testing.T) {
	warnings := warningsAt(t, bouncesStaleDay)

	assert.Empty(t, warnings)
}

func TestAComplaintRateOfAThousandthIsADeliverabilityWarningWithNoLicense(t *testing.T) {
	warnings := warningsAt(t, complaintsAtLimitDay)

	domains := lo.Map(warnings, func(w needsattentionreport.Item, _ int) string { return w.Abuse.Domain })
	require.Equal(t, []string{fixtures.SendingDomainVandelayDomain}, domains)
	assert.Equal(t, reputation.MetricComplaint, warnings[0].Abuse.Metric)
	assert.Equal(t, 1, warnings[0].Abuse.Numerator)
	assert.Equal(t, 1000, warnings[0].Abuse.Denominator)
}

func TestAComplaintRateUnderAThousandthIsNoWarning(t *testing.T) {
	warnings := warningsAt(t, complaintsUnderDay)

	assert.Empty(t, warnings)
}

func TestComplaintsUnderTheFloorOfDeliveriesAreNoWarning(t *testing.T) {
	warnings := warningsAt(t, underFloorDay) // 1 complaint on 999 deliveries: the Complaint rate is undefined

	assert.Empty(t, warnings)
}
