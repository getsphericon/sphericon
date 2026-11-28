package orders

import (
	"context"
	"fmt"
	"math"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/controlgroupperiod"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
)

// The Control group report (ADR 0163) compares, per period, the Orders of the Contacts the period
// held back with everyone else's: credited revenue says which message was near a purchase, this
// says what the messages added. Each figure is a mean over the Contacts of a side, a Contact with no
// Order counting as zero, and the difference is the rest's minus the Control group's.

// z95 is the two-sided 95% quantile of the standard normal distribution.
const z95 = 1.959963984540054

// Sample is one figure over the Contacts of one side, as sums: how many Contacts, the sum of their
// values and the sum of their squares.
type Sample struct {
	N       int
	Sum     float64
	Squares float64
}

// mean is the figure per Contact, zero for no Contact.
func (s Sample) mean() float64 {
	if s.N == 0 {
		return 0
	}
	return s.Sum / float64(s.N)
}

// variance is the sample variance of the values; the caller has checked that N is at least two.
func (s Sample) variance() float64 {
	v := (s.Squares - s.Sum*s.Sum/float64(s.N)) / float64(s.N-1)
	// The subtraction of two close sums may round below zero.
	return math.Max(v, 0)
}

// Comparison is one figure for the Control group and the rest, the difference (the rest's minus the
// Control group's) and its 95% confidence interval, nil while either side has fewer than two
// Contacts.
type Comparison struct {
	ControlGroup, Rest, Difference float64
	Lower, Upper                   *float64
}

// Compare compares the means of the two sides with Welch's interval for a difference of means: the
// standard error of each mean from its own variance, so the sides need not spread alike. A share is
// the mean of values of 0 and 1, so it is compared the same way.
func Compare(control, rest Sample) Comparison {
	c := Comparison{ControlGroup: control.mean(), Rest: rest.mean()}
	c.Difference = c.Rest - c.ControlGroup
	if control.N < 2 || rest.N < 2 {
		return c
	}
	margin := z95 * math.Sqrt(control.variance()/float64(control.N)+rest.variance()/float64(rest.N))
	c.Lower, c.Upper = lo.ToPtr(c.Difference-margin), lo.ToPtr(c.Difference+margin)
	return c
}

// ControlGroupPeriod is one period of the Control group report: when it ran, the share it held
// back, the Contacts of each side (those created before it ended) and the comparison of their
// Orders over it, in the Reporting currency (Currency, nil while unset and every revenue figure
// zero).
type ControlGroupPeriod struct {
	StartedAt            time.Time
	EndedAt              *time.Time
	Share                int
	Currency             *string
	ControlGroupContacts int
	RestContacts         int
	// RevenuePerContact is the net sum of the Movements in the period per Contact, in the minor
	// unit of Currency.
	RevenuePerContact Comparison
	// OrderingShare is the share of the Contacts with an Order completed in the period.
	OrderingShare Comparison
	// OrdersPerContact is the Orders completed in the period per Contact.
	OrdersPerContact Comparison
}

// ControlGroupReport reads the Control group report of the Workspace behind s: every period, the
// running one first, then the earlier ones newest first, each read from the Order Movements at the
// time of the read. Only the Orders in the Reporting currency count, as in every revenue figure.
func (r *Revenues) ControlGroupReport(ctx context.Context, s *ent.Scoped) ([]ControlGroupPeriod, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	periods, err := s.ControlGroupPeriod().Query().
		Order(ent.Desc(controlgroupperiod.FieldStartedAt), ent.Desc(controlgroupperiod.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("control group periods: %w", err)
	}
	out := make([]ControlGroupPeriod, 0, len(periods))
	for _, p := range periods {
		report, err := controlGroupPeriodOf(ctx, s, p, ws.ReportingCurrency)
		if err != nil {
			return nil, err
		}
		out = append(out, report)
	}
	return out, nil
}

// side is the sums of one side of a period: its Contacts, and of them, the revenue, the Orders and
// whether they ordered.
type side struct {
	revenue, orders, ordering Sample
}

// controlGroupPeriodOf compares the two sides of the period p in the Reporting currency cur.
func controlGroupPeriodOf(ctx context.Context, s *ent.Scoped, p *ent.ControlGroupPeriod, cur *string) (ControlGroupPeriod, error) {
	member := eligibility.ControlGroupOf(p.Salt, p.Share)
	control, err := sideOf(ctx, s, p, cur, member)
	if err != nil {
		return ControlGroupPeriod{}, err
	}
	rest, err := sideOf(ctx, s, p, cur, contact.Not(member))
	if err != nil {
		return ControlGroupPeriod{}, err
	}
	return ControlGroupPeriod{
		StartedAt: p.StartedAt, EndedAt: p.EndedAt, Share: p.Share, Currency: cur,
		ControlGroupContacts: control.revenue.N, RestContacts: rest.revenue.N,
		RevenuePerContact: Compare(control.revenue, rest.revenue),
		OrderingShare:     Compare(control.ordering, rest.ordering),
		OrdersPerContact:  Compare(control.orders, rest.orders),
	}, nil
}

// sideOf sums the side of the period p whose Contacts which narrows to: those created before the
// period ended, and the Movements of their Orders in cur that fell in it. A Contact with no Order
// adds to the count and to no sum.
func sideOf(ctx context.Context, s *ent.Scoped, p *ent.ControlGroupPeriod, cur *string, which predicate.Contact) (side, error) {
	contacts := []predicate.Contact{which}
	if p.EndedAt != nil {
		contacts = append(contacts, contact.CreatedAtLT(*p.EndedAt))
	}
	n, err := s.Contact().Query().Where(contacts...).Count(ctx)
	if err != nil {
		return side{}, fmt.Errorf("control group contacts: %w", err)
	}
	out := side{revenue: Sample{N: n}, orders: Sample{N: n}, ordering: Sample{N: n}}
	if cur == nil || n == 0 {
		return out, nil
	}
	inPeriod := []predicate.OrderMovement{
		ordermovement.OccurredAtGTE(p.StartedAt),
		ordermovement.HasOrderWith(order.Currency(*cur), order.HasContactWith(contacts...)),
	}
	if p.EndedAt != nil {
		inPeriod = append(inPeriod, ordermovement.OccurredAtLT(*p.EndedAt))
	}
	var buyers []struct {
		Amount *int64 `sql:"amount"`
		Orders int    `sql:"orders"`
	}
	err = s.OrderMovement().Query().
		Where(inPeriod...).
		Modify(func(sel *sql.Selector) {
			o := sql.Table(order.Table)
			sel.Join(o).On(sel.C(ordermovement.FieldOrderID), o.C(order.FieldID))
			netAndCompleted(sel)
			sel.GroupBy(o.C(order.FieldContactID))
		}).Scan(ctx, &buyers)
	if err != nil {
		return side{}, fmt.Errorf("control group orders: %w", err)
	}
	for _, b := range buyers {
		amount, orders := float64(lo.FromPtr(b.Amount)), float64(b.Orders)
		out.revenue.Sum += amount
		out.revenue.Squares += amount * amount
		out.orders.Sum += orders
		out.orders.Squares += orders * orders
		if b.Orders > 0 {
			out.ordering.Sum++
			out.ordering.Squares++
		}
	}
	return out, nil
}
