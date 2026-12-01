package analyticsreport

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
)

// OverviewDeliverabilityWindow is the trailing window of the overview's deliverability: it does
// not follow the overview's range.
const OverviewDeliverabilityWindow = 24 * time.Hour

// DomainRates are the Complaint and Bounce rates of one Sending domain, as the (numerator,
// denominator, rate) triples of ADR 0011: Complaint is complaints over deliveries, both to the
// Mailbox providers that report complaints (ADR 0185), with ComplaintCoverage the share of the
// deliveries it counts; Bounce is hard bounces over sent.
type DomainRates struct {
	SendingDomainID   int64
	Domain            string
	Complaint, Bounce reputation.Rate
	ComplaintCoverage reputation.Rate
}

// Deliverability is the Sending domains' rates over a window.
type Deliverability struct {
	Window  time.Duration
	Domains []DomainRates
}

// DeliverabilityReport is the Deliverability report: the Sending domains' rates, and the email
// messages sent in the window split by the Mailbox provider of their recipient domain (ADR 0185),
// which the overview does not show.
type DeliverabilityReport struct {
	Deliverability

	// MailboxProviders is a send cohort, read from the messages sent in the window and their
	// stamps, as a Broadcast's report reads its own: not from the Events the domains' rates count.
	MailboxProviders []mailboxproviders.Figures
}

// Deliverability reports the rates of the Sending domains that had sends or deliveries in the
// window, archived ones included (ADR 0049). The rates are those of
// internal/domain/sending/reputation, the one place that counts, with its volume floor on the
// Complaint rate; the core sets no limit on them. Beside them, the email messages sent in the window
// are split by Mailbox provider (mailboxproviders.Split, ADR 0185), with no floor.
func (m *UseCase) Deliverability(ctx context.Context, s *ent.Scoped, w Window) (*DeliverabilityReport, error) {
	days, err := m.days(ctx, s, w)
	if err != nil {
		return nil, err
	}
	domains, err := m.deliverability(ctx, s, reputation.Window{Since: days.Since, Until: days.Until}, time.Duration(w)*24*time.Hour)
	if err != nil {
		return nil, err
	}
	providers, err := mailboxproviders.NewSplit().Of(ctx, s, outboundmessage.And(outboundmessage.SentAtGTE(days.Since), outboundmessage.SentAtLT(days.Until)))
	if err != nil {
		return nil, err
	}
	return &DeliverabilityReport{Deliverability: *domains, MailboxProviders: providers}, nil
}

// overviewDeliverability is the overview's cut: the trailing 24 hours ending now.
func (m *UseCase) overviewDeliverability(ctx context.Context, s *ent.Scoped) (Deliverability, error) {
	now := m.now()
	d, err := m.deliverability(ctx, s, reputation.Window{Since: now.Add(-OverviewDeliverabilityWindow), Until: now}, OverviewDeliverabilityWindow)
	if err != nil {
		return Deliverability{}, err
	}
	return *d, nil
}

func (m *UseCase) deliverability(ctx context.Context, s *ent.Scoped, w reputation.Window, length time.Duration) (*Deliverability, error) {
	rates, err := m.rates.Rates(ctx, s, w)
	if err != nil {
		return nil, err
	}
	out := &Deliverability{Window: length, Domains: make([]DomainRates, 0, len(rates))}
	for _, r := range rates {
		// A domain with no traffic in the window is left out. A counted complaint or a bounce of
		// mail sent before the window is traffic too: it is listed, with its rate undefined. A
		// complaint the Complaint rate does not count is not.
		if r.Bounce.Numerator+r.Bounce.Denominator+r.Complaint.Numerator+r.ComplaintCoverage.Denominator == 0 {
			continue
		}
		out.Domains = append(out.Domains, DomainRates{
			SendingDomainID:   r.Domain.ID,
			Domain:            r.Domain.Domain,
			Complaint:         r.Complaint,
			ComplaintCoverage: r.ComplaintCoverage,
			Bounce:            r.Bounce,
		})
	}
	return out, nil
}
