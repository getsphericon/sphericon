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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// DomainRates are the rates of one Sending domain.
type DomainRates struct {
	Domain *ent.SendingDomain
	// Complaint is complaints over deliveries, both to Mailbox providers that report complaints
	// and through sources that reported both when the notice arrived (ADR 0185, 0232): the same
	// mail on both sides, so it stays in [0, 1]. Undefined while those deliveries are under the
	// volume floor.
	Complaint ratio.Rate
	// ComplaintCoverage is the share of the window's deliveries the Complaint rate counts: its
	// denominator over every delivery. Undefined with no delivery.
	ComplaintCoverage ratio.Rate
	// Bounce is hard bounces / sent. Soft bounces and Sender rejections are not counted.
	Bounce ratio.Rate
	// SenderRejection is Sender rejections / sent (ADR 0267): temporary and permanent alike, the
	// same window as Bounce, undefined only when nothing was sent. They are not in Bounce.
	SenderRejection ratio.Rate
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
// no traffic is still listed, with undefined rates. However many domains the Workspace has, the
// window's Events are counted in three grouped queries: the sends, deliveries and bounces in one,
// then the deliveries and the complaints the Complaint rate counts.
func (m *Module) Rates(ctx context.Context, s *scoped.Scoped, w Window) ([]DomainRates, error) {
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
	// A bounce counts whatever its Channel, a send and a delivery only on email.
	figures, err := countByFigure(ctx, s.Event().Query().Where(
		counts(w, names),
		event.ActionIn(systemevent.MessageSent, systemevent.MessageDelivered, systemevent.EmailBounced),
		event.Or(event.Action(systemevent.EmailBounced), events.OnChannel(channels.Email)),
	))
	if err != nil {
		return nil, err
	}
	counted, err := count(systemevent.MessageDelivered, append(m.counted(), events.OnChannel(channels.Email))...)
	if err != nil {
		return nil, err
	}
	complaints, err := count(systemevent.EmailComplained, m.counted()...)
	if err != nil {
		return nil, err
	}
	for _, d := range domains {
		sent := figures[figure{domain: d.Domain, action: systemevent.MessageSent}]
		delivered := figures[figure{domain: d.Domain, action: systemevent.MessageDelivered}]
		hard := figures[figure{domain: d.Domain, action: systemevent.EmailBounced, kind: systemevent.BounceKindHard}]
		rejected := figures[figure{domain: d.Domain, action: systemevent.EmailBounced, kind: systemevent.BounceKindSender}]
		out = append(out, DomainRates{
			Domain:            d,
			Complaint:         ratio.New(complaints[d.Domain], counted[d.Domain], m.floor),
			ComplaintCoverage: ratio.New(counted[d.Domain], delivered, 0),
			Bounce:            ratio.New(hard, sent, 0),
			SenderRejection:   ratio.New(rejected, sent, 0),
		})
	}
	return out, nil
}

// TrailingRates is Rates over the window of the last days days, ending now.
func (m *Module) TrailingRates(ctx context.Context, s *scoped.Scoped, days int) ([]DomainRates, error) {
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

// figure is what Rates counts together: the Events of one action that name one Sending domain,
// a bounce by its kind as well.
type figure struct {
	domain, action string
	kind           systemevent.BounceKind
}

// countByFigure counts the Events q selects by their figure.
func countByFigure(ctx context.Context, q *ent.EventQuery) (map[figure]int, error) {
	var rows []struct {
		Domain string  `sql:"domain"`
		Action string  `sql:"action"`
		Kind   *string `sql:"kind"`
		Count  int     `sql:"count"`
	}
	err := q.Modify(func(sel *sql.Selector) {
		domain := sendingDomainOf(sel)
		action := sel.C(event.FieldAction)
		kind := textProperty(sel, systemevent.BounceKindProperty)
		sel.Select(sql.As(domain, "domain"), sql.As(action, "action"), sql.As(kind, "kind"), sql.As(sql.Count("*"), "count")).
			GroupBy(domain, action, kind)
	}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := map[figure]int{}
	for _, r := range rows {
		f := figure{domain: r.Domain, action: r.Action}
		if r.Action == systemevent.EmailBounced {
			f.kind = systemevent.BounceKind(lo.FromPtr(r.Kind))
		}
		out[f] += r.Count
	}
	return out, nil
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
		surface := textProperty(s, systemevent.SurfaceProperty)
		s.Where(sql.Or(sql.IsNull(surface), sql.NEQ(surface, string(messagesurface.Test))))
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

// sendingDomainOf is the expression of the Sending domain each Event sel selects names, as text.
func sendingDomainOf(sel *sql.Selector) string {
	return textProperty(sel, sendingDomainProperty)
}

// textProperty is the expression of a property of each Event sel selects, as text, rendered by ent
// for sel's dialect.
func textProperty(sel *sql.Selector, name string) string {
	var b sql.Builder
	b.SetDialect(sel.Dialect())
	return b.Join(sqljson.ValuePath(sel.C(event.FieldProperties), sqljson.Path(name), sqljson.Unquote(true))).String()
}

// senderRejection selects the bounces in which the receiving side refused the sender or the
// message, not the address (ADR 0267).
func senderRejection() predicate.Event {
	return func(s *sql.Selector) {
		s.Where(sqljson.ValueEQ(event.FieldProperties, systemevent.BounceKindSender, sqljson.Path(systemevent.BounceKindProperty)))
	}
}

// BusiestDay is the most messages the Sending domain sent on one Report day of the window (ADR
// 0057, in the Workspace's time zone), the measure a jump in volume is judged against (ADR 0272,
// ADR 0273): zero for a domain that sent nothing in it. Captured sends and Test sends are left out,
// as they are from the rates. The Broadcast's review and the Staff list both read it, so there is
// one measure.
func (m *Module) BusiestDay(ctx context.Context, s *scoped.Scoped, domain string, w reportday.Window) (int, error) {
	daily, err := m.DailySends(ctx, s, domain, w)
	if err != nil {
		return 0, err
	}
	return Busiest(daily, w.Dates), nil
}

// DailySends is the messages the Sending domain sent on each Report day of the window, by the
// day's label; a day it sent none on is absent. BusiestDay is the most of them.
func (m *Module) DailySends(ctx context.Context, s *scoped.Scoped, domain string, w reportday.Window) (map[string]int, error) {
	var rows []dayCount
	err := s.Event().Query().
		Where(event.Action(systemevent.MessageSent), events.OnChannel(channels.Email), counts(Window{Since: w.Since, Until: w.Until}, []string{domain})).
		Modify(func(sel *sql.Selector) {
			sel.Select(sql.As(sql.Count("*"), "count")).
				AppendSelectExprAs(reportday.Label(sel.C(event.FieldOccurredAt), w.Loc), "day").
				GroupBy("day")
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(r dayCount) (string, int) { return r.Day, r.Count }), nil
}

// Busiest is the most of the daily sends on the days named, zero when it sent none on them: the
// one reading of the busiest day, over any run of Report days.
func Busiest(daily map[string]int, days []string) int {
	busiest := 0
	for _, d := range days {
		busiest = max(busiest, daily[d])
	}
	return busiest
}

// dayCount is a row of DailySends: a Report day and its count of sends.
type dayCount struct {
	Day   string `sql:"day"`
	Count int    `sql:"count"`
}
