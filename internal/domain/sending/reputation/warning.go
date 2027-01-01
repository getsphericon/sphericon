package reputation

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
)

// The deliverability warning's limits (ADR 0273), the core's and fixed: no setting changes them,
// as none changes those of the other Needs attention items over a rate. The Bounce rate warns from
// WarningMinBounces hard bounces that are at least WarningBounceBP of what was sent; the Complaint
// rate at WarningComplaintBP, where it is defined (over its floor of deliveries, ADR 0185). Both
// are in basis points (1 bp = 0.01%), so a comparison is exact integer arithmetic. The window is
// long enough to hold a week between two Broadcasts.
const (
	WarningWindow      = 7 * 24 * time.Hour
	WarningMinBounces  = 10
	WarningBounceBP    = 500
	WarningComplaintBP = 10
)

// Metric is the rate a warning is about.
type Metric string

const (
	MetricComplaint Metric = "complaint"
	MetricBounce    Metric = "bounce"
)

// LimitBP is the warning's limit on the metric's rate, in basis points.
func (m Metric) LimitBP() int {
	switch m {
	case MetricComplaint:
		return WarningComplaintBP
	case MetricBounce:
		return WarningBounceBP
	}
	return 0
}

// Warning is a Sending domain whose Bounce rate or Complaint rate is over the warning's limit: the
// rate as the counts behind it. Numerator over Denominator is hard bounces over sent, or complaints
// over the deliveries to the providers that report them (ADR 0185).
type Warning struct {
	Domain                 string
	Metric                 Metric
	Numerator, Denominator int
}

// Rate is the warning's rate, 0–1.
func (w Warning) Rate() float64 { return Share(w.Numerator, w.Denominator) }

// Share is numerator over denominator, 0 while the denominator is zero.
func Share(numerator, denominator int) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

// Percent renders a 0–1 rate as a percentage without trailing zeros.
func Percent(r float64) string { return fmt.Sprintf("%.4g%%", r*100) }

// Warnings reads the Sending domains of the Workspace behind s that are over a warning limit over
// the WarningWindow ending now (the module's clock), in the order of the domains' ids, a domain's Complaint rate
// before its Bounce rate. A rate that is not defined warns of nothing (the Complaint rate under its
// floor of deliveries).
func (m *Module) Warnings(ctx context.Context, s *scoped.Scoped) ([]Warning, error) {
	rates, err := m.Rates(ctx, s, Trailing(WarningWindow, m.now()))
	if err != nil {
		return nil, err
	}
	var warnings []Warning
	for _, r := range rates {
		if r.Complaint.Rate != nil && reached(r.Complaint, MetricComplaint.LimitBP()) {
			warnings = append(warnings, Warning{Domain: r.Domain.Domain, Metric: MetricComplaint, Numerator: r.Complaint.Numerator, Denominator: r.Complaint.Denominator})
		}
		if r.Bounce.Numerator >= WarningMinBounces && reached(r.Bounce, MetricBounce.LimitBP()) {
			warnings = append(warnings, Warning{Domain: r.Domain.Domain, Metric: MetricBounce, Numerator: r.Bounce.Numerator, Denominator: r.Bounce.Denominator})
		}
	}
	return warnings, nil
}

// reached reports whether the rate's counts are at or over bp basis points, exactly.
func reached(r ratio.Rate, bp int) bool {
	return r.Denominator > 0 && r.Numerator*10000 >= bp*r.Denominator
}
