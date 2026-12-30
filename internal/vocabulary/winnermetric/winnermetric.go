// Package winnermetric names what picks the Winner of a Split test (ADR 0152). It is a leaf, so the
// ent schema types its column with it.
package winnermetric

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Metric is the Winner metric of a Split test: the figure its Variants are compared on.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new metric is added by adding
// its constant, then following the lint errors, which name metricOrder below among the tables and
// switches that do not list it.
type Metric string

const (
	// ClickRate is the share of a Variant's tracked messages that were clicked.
	ClickRate Metric = "click_rate"
	// RevenuePerRecipient is the revenue of the Orders credited to a Variant over its recipients.
	RevenuePerRecipient Metric = "revenue_per_recipient"
)

// metricOrder is every Winner metric, in the order its column lists them.
var metricOrder = closedset.Order[Metric]{
	ClickRate:           0,
	RevenuePerRecipient: 1,
}

// Values is every Winner metric, as an ent enum column takes them.
func (Metric) Values() []string { return metricOrder.Values() }
