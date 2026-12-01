package mailboxproviders

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
)

// Rate is a figure as the (numerator, denominator, rate) triple of ADR 0011, with no floor: Rate
// is nil only when the denominator is zero, never reported as 0.
type Rate struct {
	Numerator, Denominator int
	Rate                   *float64
}

func rateOf(numerator, denominator int) Rate {
	r := Rate{Numerator: numerator, Denominator: denominator}
	if denominator > 0 {
		r.Rate = new(float64(numerator) / float64(denominator))
	}
	return r
}

// Figures are the figures of the email messages sent to one Mailbox provider's domains (ADR 0185),
// each rate beside its denominator: delivered and bounced over the messages sent, clicked over the
// tracked ones (ADR 0120), complaints over the delivered ones. Display only: no floor and no limit
// reads them.
type Figures struct {
	// Provider is the Mailbox provider; nil on the row of the domains not yet looked up.
	Provider                    *Provider
	Delivered, Bounced, Clicked Rate
	// Complained counts the complaints, whatever the provider.
	Complained int
	// ComplaintRate is complaints over delivered, nil on the row of a provider that reports no
	// complaints (ReportsComplaints) and on the row of the domains not yet looked up.
	ComplaintRate *Rate
}

// Split reads email messages split by the Mailbox provider of their recipient domain.
type Split struct{}

// NewSplit builds the read; it holds nothing.
func NewSplit() *Split { return &Split{} }

// Of splits the sent email messages that messages selects by the Mailbox provider of their
// recipient domain: one row per provider of Providers, in its order, then the row of the domains
// not yet looked up, which also takes a message whose address an Erasure cleared. Each message is
// in exactly one row, so the rows add up to the messages' own counts. The provider is joined
// when the rows are read (ADR 0185): a domain the job looks up later moves to its provider's row.
func (*Split) Of(ctx context.Context, s *ent.Scoped, messages predicate.OutboundMessage) ([]Figures, error) {
	sent := outboundmessage.And(messages, sentEmail())
	var stamps []struct {
		Provider   *Provider `sql:"provider"`
		Sent       int       `sql:"sent"`
		Delivered  int       `sql:"delivered"`
		Bounced    int       `sql:"bounced"`
		Complained int       `sql:"complained"`
	}
	err := s.OutboundMessage().Query().Where(sent).
		Modify(func(sel *sql.Selector) {
			provider := joinProvider(sel)
			sel.Select(
				sql.As(provider, "provider"),
				sql.As(sql.Count("*"), "sent"),
				sql.As(sql.Count(sel.C(outboundmessage.FieldDeliveredAt)), "delivered"),
				sql.As(sql.Count(sel.C(outboundmessage.FieldBouncedAt)), "bounced"),
				sql.As(sql.Count(sel.C(outboundmessage.FieldComplainedAt)), "complained"),
			).GroupBy(provider)
		}).
		Scan(ctx, &stamps)
	if err != nil {
		return nil, fmt.Errorf("mailbox providers: split the messages' stamps: %w", err)
	}
	var engaged []struct {
		Provider *Provider `sql:"provider"`
		Tracked  int       `sql:"tracked"`
		Clicked  int       `sql:"clicked"`
	}
	err = s.OutboundMessage().Query().Where(sent, outboundmessages.TrackedMessages()).
		Modify(func(sel *sql.Selector) {
			provider := joinProvider(sel)
			sel.Select(
				sql.As(provider, "provider"),
				sql.As(sql.Count("*"), "tracked"),
				sql.As(sql.Count(sel.C(outboundmessage.FieldClickedAt)), "clicked"),
			).GroupBy(provider)
		}).
		Scan(ctx, &engaged)
	if err != nil {
		return nil, fmt.Errorf("mailbox providers: split the messages' clicks: %w", err)
	}

	counts := map[Provider]*counted{}
	notLookedUp := &counted{}
	row := func(p *Provider) *counted {
		if p == nil {
			return notLookedUp
		}
		if counts[*p] == nil {
			counts[*p] = &counted{}
		}
		return counts[*p]
	}
	for _, r := range stamps {
		c := row(r.Provider)
		c.sent, c.delivered, c.bounced, c.complained = r.Sent, r.Delivered, r.Bounced, r.Complained
	}
	for _, r := range engaged {
		c := row(r.Provider)
		c.tracked, c.clicked = r.Tracked, r.Clicked
	}
	out := make([]Figures, 0, len(Providers())+1)
	for _, p := range Providers() {
		out = append(out, row(&p).figures(&p))
	}
	return append(out, notLookedUp.figures(nil)), nil
}

// sentEmail selects the sent email messages: those the split counts, and those whose domains the
// sweep keeps (Sweep).
func sentEmail() predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.ChannelEQ(channels.Email),
		outboundmessage.StatusEQ(outboundmessage.StatusSent))
}

// counted is one row's counts as the two grouped reads give them.
type counted struct {
	sent, delivered, bounced, complained, tracked, clicked int
}

// figures are the row's figures for provider p, nil for the domains not yet looked up: the
// complaint rate only where p reports complaints.
func (c *counted) figures(p *Provider) Figures {
	f := Figures{
		Provider:   p,
		Delivered:  rateOf(c.delivered, c.sent),
		Bounced:    rateOf(c.bounced, c.sent),
		Clicked:    rateOf(c.clicked, c.tracked),
		Complained: c.complained,
	}
	if p != nil && ReportsComplaints(*p) {
		f.ComplaintRate = new(rateOf(c.complained, c.delivered))
	}
	return f
}
