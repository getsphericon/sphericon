// Package reputation computes the deliverability rates of ADR 0011: complaint rate (over the
// deliveries to the Mailbox providers that report complaints, ADR 0185) and bounce rate (over
// sent) per (Workspace, Sending domain) over a trailing window.
//
// The rates are flow rates by each Event's own timestamp, computed by a live windowed
// query over events (no rollup table). Each is exposed as the (numerator, denominator,
// rate) triple; the rate is undefined (nil) when the denominator is zero, and the Complaint rate
// also while its denominator is under the volume floor.
package reputation

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Rate is a numerator over a denominator. Rate is nil when it is undefined: the Denominator is
// zero, or, for the Complaint rate, under the volume floor.
type Rate struct {
	Numerator   int
	Denominator int
	Rate        *float64
}

// newRate is numerator over denominator, undefined while the denominator is under floor (and
// always when it is zero).
func newRate(numerator, denominator, floor int) Rate {
	r := Rate{Numerator: numerator, Denominator: denominator}
	if denominator > 0 && denominator >= floor {
		v := float64(numerator) / float64(denominator)
		r.Rate = &v
	}
	return r
}

// DomainRates are the rates of one Sending domain.
type DomainRates struct {
	Domain *ent.SendingDomain
	// Complaint is complaints over deliveries, both to Mailbox providers that report complaints
	// and through sources that reported both when the notice arrived (ADR 0185, 0232): the same
	// mail on both sides, so it stays in [0, 1]. Undefined while those deliveries are under the
	// volume floor.
	Complaint Rate
	// ComplaintCoverage is the share of the window's deliveries the Complaint rate counts: its
	// denominator over every delivery. Undefined with no delivery.
	ComplaintCoverage Rate
	// Bounce is hard bounces / sent. Soft bounces and Sender rejections are not counted.
	Bounce Rate
	// SenderRejection is Sender rejections / sent (ADR 0267): temporary and permanent alike, the
	// same window as Bounce, undefined only when nothing was sent. They are not in Bounce.
	SenderRejection Rate
}

// Window is the span the rates are over: events from Since up to, not including, Until.
type Window struct {
	Since, Until time.Time
}

// Trailing is the window of the given length ending now.
func Trailing(d time.Duration, now time.Time) Window {
	return Window{Since: now.Add(-d), Until: now}
}

// Module reads the rates.
type Module struct {
	floor int
	now   func() time.Time
}

// New builds the module. complaintFloor is the fewest counted deliveries in a window for the
// Complaint rate to be defined (ADR 0185). Which mail counts is the mark each Event carries,
// decided when its notice arrived (ADR 0232). now is the Instance clock, which TrailingRates reads.
func New(complaintFloor int, now func() time.Time) *Module {
	return &Module{floor: complaintFloor, now: now}
}

// ComplaintFloor is the fewest counted deliveries in a window for the Complaint rate to be
// defined.
func (m *Module) ComplaintFloor() int { return m.floor }

// Rates returns the rates of every Sending domain of the workspace, archived ones too (ADR 0049:
// archiving never changes past figures), in the order of their ids, over the window. A domain with
// no traffic is still listed, with undefined rates. Each figure is one query over the window's
// Events, grouped by the Sending domain they name, however many domains the Workspace has.
func (m *Module) Rates(ctx context.Context, s *ent.Scoped, w Window) ([]DomainRates, error) {
	domains, err := s.SendingDomain().QueryWithDiscarded().
		Order(ent.Asc(sendingdomain.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]DomainRates, 0, len(domains))
	if len(domains) == 0 {
		return out, nil
	}

	names := lo.Uniq(lo.Map(domains, func(d *ent.SendingDomain, _ int) string { return d.Domain }))
	count := func(action string, extra ...predicate.Event) (map[string]int, error) {
		preds := append([]predicate.Event{
			event.Action(action), counts(w, names),
		}, extra...)
		return countByDomain(ctx, s.Event().Query().Where(preds...))
	}
	sent, err := count(systemevent.EmailSent)
	if err != nil {
		return nil, err
	}
	hard, err := count(systemevent.EmailBounced, hardBounce())
	if err != nil {
		return nil, err
	}
	rejected, err := count(systemevent.EmailBounced, senderRejection())
	if err != nil {
		return nil, err
	}
	delivered, err := count(systemevent.EmailDelivered)
	if err != nil {
		return nil, err
	}
	counted, err := count(systemevent.EmailDelivered, m.counted()...)
	if err != nil {
		return nil, err
	}
	complaints, err := count(systemevent.EmailComplained, m.counted()...)
	if err != nil {
		return nil, err
	}
	for _, d := range domains {
		out = append(out, DomainRates{
			Domain:            d,
			Complaint:         newRate(complaints[d.Domain], counted[d.Domain], m.floor),
			ComplaintCoverage: newRate(counted[d.Domain], delivered[d.Domain], 0),
			Bounce:            newRate(hard[d.Domain], sent[d.Domain], 0),
			SenderRejection:   newRate(rejected[d.Domain], sent[d.Domain], 0),
		})
	}
	return out, nil
}

// TrailingRates is Rates over the window of the last days days, ending now.
func (m *Module) TrailingRates(ctx context.Context, s *ent.Scoped, days int) ([]DomainRates, error) {
	return m.Rates(ctx, s, Trailing(time.Duration(days)*24*time.Hour, m.now()))
}

// countByDomain counts the Events q selects by the Sending domain each names; a domain none
// names is absent, which reads as zero.
func countByDomain(ctx context.Context, q *ent.EventQuery) (map[string]int, error) {
	var rows []domainCount
	err := q.Modify(func(sel *sql.Selector) {
		domain := sendingDomainOf(sel)
		sel.Select(sql.As(domain, "domain"), sql.As(sql.Count("*"), "count")).GroupBy(domain)
	}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(r domainCount) (string, int) { return r.Domain, r.Count }), nil
}

// domainCount is a row of countByDomain: a Sending domain and its count of Events.
type domainCount struct {
	Domain string `sql:"domain"`
	Count  int    `sql:"count"`
}

// counted selects the mail the Complaint rate counts (ADR 0185): to a recipient domain recorded
// at a Mailbox provider that reports complaints, through a source that reported both
// complaints and deliveries when the notice arrived. Mail through a source that did not, or
// through no Inbound adapter, could never bring a complaint back.
func (m *Module) counted() []predicate.Event {
	return []predicate.Event{mailboxproviders.Reporting(), event.EmailInComplaintRate(true)}
}

// counts selects the Events of the Sending domains names a figure is over in the window. A captured
// send reached no mailbox, and a Test send leaves no figure: it has no email.sent Event for its
// notices to count against.
func counts(w Window, names []string) predicate.Event {
	return event.And(inWindow(w), onDomains(names), events.NotCaptured(), notTestSend())
}

// notTestSend leaves out the Events of a Test send.
func notTestSend() predicate.Event {
	return func(s *sql.Selector) {
		var b sql.Builder
		b.SetDialect(s.Dialect())
		surface := b.Join(sqljson.ValuePath(s.C(event.FieldProperties), sqljson.Path(systemevent.SurfaceProperty), sqljson.Unquote(true))).String()
		s.Where(sql.Or(sql.IsNull(surface), sql.NEQ(surface, string(messaging.SurfaceTest))))
	}
}

// inWindow selects Events by when they happened.
func inWindow(w Window) predicate.Event {
	return event.And(event.OccurredAtGTE(w.Since), event.OccurredAtLT(w.Until))
}

// sendingDomainProperty is the property of a delivery Event that names its Sending domain.
const sendingDomainProperty = "sendingDomain"

// onDomains selects the Events whose Sending domain is one of names; with none, no Event.
func onDomains(names []string) predicate.Event {
	return func(s *sql.Selector) {
		if len(names) == 0 {
			s.Where(sql.False())
			return
		}
		s.Where(sqljson.ValueIn(event.FieldProperties, lo.ToAnySlice(names), sqljson.Path(sendingDomainProperty)))
	}
}

// sendingDomainOf is the expression of the Sending domain each Event sel selects names, as text,
// rendered by ent for sel's dialect.
func sendingDomainOf(sel *sql.Selector) string {
	var b sql.Builder
	b.SetDialect(sel.Dialect())
	return b.Join(sqljson.ValuePath(sel.C(event.FieldProperties), sqljson.Path(sendingDomainProperty), sqljson.Unquote(true))).String()
}

func hardBounce() predicate.Event {
	return func(s *sql.Selector) {
		s.Where(sqljson.ValueEQ(event.FieldProperties, systemevent.BounceKindHard, sqljson.Path(systemevent.BounceKindProperty)))
	}
}

// senderRejection selects the bounces in which the receiving side refused the sender or the
// message, not the address (ADR 0267).
func senderRejection() predicate.Event {
	return func(s *sql.Selector) {
		s.Where(sqljson.ValueEQ(event.FieldProperties, systemevent.BounceKindSender, sqljson.Path(systemevent.BounceKindProperty)))
	}
}
