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
	"github.com/getsphericon/sphericon/internal/domain/sending/preset"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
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
	// and through Presets that report them (ADR 0185): the same mail on both sides, so it stays in
	// [0, 1]. Undefined while those deliveries are under the volume floor.
	Complaint Rate
	// ComplaintCoverage is the share of the window's deliveries the Complaint rate counts: its
	// denominator over every delivery. Undefined with no delivery.
	ComplaintCoverage Rate
	// Bounce is hard bounces / sent. Soft bounces are not counted.
	Bounce Rate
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
	floor     int
	reporting []string
}

// New builds the module. complaintFloor is the fewest counted deliveries in a window for the
// Complaint rate to be defined (ADR 0185); presets are the Presets the Instance offers, of which
// only those that declare complaints carry mail the Complaint rate counts.
func New(complaintFloor int, presets *preset.Registry) *Module {
	var reporting []string
	for _, name := range presets.Names() {
		// A name the registry does not hold names no Preset, and no mail it could report a
		// complaint of.
		if p, ok := presets.Get(name); ok && p.Reports(preset.Complaint) {
			reporting = append(reporting, name)
		}
	}
	return &Module{floor: complaintFloor, reporting: reporting}
}

// ComplaintFloor is the fewest counted deliveries in a window for the Complaint rate to be
// defined.
func (m *Module) ComplaintFloor() int { return m.floor }

// Rates returns the rates of every Sending domain of the workspace, archived ones too (ADR 0049: archiving never changes past figures) over the window. A domain with no traffic is still listed, with undefined rates.
func (m *Module) Rates(ctx context.Context, s *ent.Scoped, w Window) ([]DomainRates, error) {
	domains, err := s.SendingDomain().QueryWithDiscarded().
		Order(ent.Asc(sendingdomain.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]DomainRates, 0, len(domains))
	for _, d := range domains {
		count := func(action string, extra ...predicate.Event) (int, error) {
			preds := append([]predicate.Event{
				event.Action(action),
				inWindow(w), onDomain(d.Domain), notCaptured(),
			}, extra...)
			return s.Event().Query().Where(preds...).Count(ctx)
		}
		sent, err := count(systemevent.EmailSent)
		if err != nil {
			return nil, err
		}
		hard, err := count(systemevent.EmailBounced, hardBounce())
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
		out = append(out, DomainRates{
			Domain:            d,
			Complaint:         newRate(complaints, counted, m.floor),
			ComplaintCoverage: newRate(counted, delivered, 0),
			Bounce:            newRate(hard, sent, 0),
		})
	}
	return out, nil
}

// counted selects the mail the Complaint rate counts (ADR 0185): to a recipient domain recorded
// at a Mailbox provider that reports complaints, through a Preset that declares them. Mail through
// a Preset that does not, or through none, could never bring a complaint back.
func (m *Module) counted() []predicate.Event {
	return []predicate.Event{mailboxproviders.Reporting(), throughPresets(m.reporting)}
}

// inWindow selects Events by when they happened.
func inWindow(w Window) predicate.Event {
	return event.And(event.OccurredAtGTE(w.Since), event.OccurredAtLT(w.Until))
}

// notCaptured leaves out the Events of mail kept in a Test inbox: it reached no mailbox.
func notCaptured() predicate.Event { return events.NotCaptured() }

func onDomain(domain string) predicate.Event {
	return func(s *sql.Selector) {
		s.Where(sqljson.ValueEQ(event.FieldProperties, domain, sqljson.Path("sendingDomain")))
	}
}

// throughPresets selects the Events whose Delivery notice came through one of the named Presets;
// an Event that names none is not selected.
func throughPresets(names []string) predicate.Event {
	return func(s *sql.Selector) {
		if len(names) == 0 {
			s.Where(sql.False())
			return
		}
		s.Where(sqljson.ValueIn(event.FieldProperties, lo.ToAnySlice(names), sqljson.Path(systemevent.ProviderProperty)))
	}
}

func hardBounce() predicate.Event {
	return func(s *sql.Selector) {
		s.Where(sqljson.ValueEQ(event.FieldProperties, systemevent.BounceKindHard, sqljson.Path(systemevent.BounceKindProperty)))
	}
}
