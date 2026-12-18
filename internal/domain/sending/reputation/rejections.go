package reputation

import (
	"context"
	"slices"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Rejections is what one Mailbox provider rejected of one Sending domain's mail over a window
// (ADR 0267): the Sender rejections of the domain's mail to recipient domains at the provider, and
// the mail it sent there.
type Rejections struct {
	Domain   *ent.SendingDomain
	Provider mailboxproviders.Provider
	// Count is the Sender rejections, and Sent the emails sent to the provider's recipient domains.
	Count, Sent int
	// Code is the most frequent enhanced status code of the rejections, the first in order on a
	// tie; empty when none carried one.
	Code string
	// Answer is the provider's answer in the latest rejection: its reason. It can quote the
	// recipient's address, so only the console shows it.
	Answer string
}

// RejectedBy reads, for each kept Sending domain and Mailbox provider whose rejections the
// accepts predicate accepts, the Sender rejections over the window: their count, the emails sent
// there, the most frequent code and the latest answer. A recipient domain not yet looked up is at no provider and
// counts nowhere (ADR 0185); an archived Sending domain is left out. The rows are in the order of
// the domains' ids, then of the providers.
func (m *Module) RejectedBy(ctx context.Context, s *ent.Scoped, w Window, accepts func(rejected, sent int) bool) ([]Rejections, error) {
	domains, err := s.SendingDomain().Query().Order(ent.Asc(sendingdomain.FieldID)).All(ctx)
	if err != nil || len(domains) == 0 {
		return nil, err
	}
	names := lo.Map(domains, func(d *ent.SendingDomain, _ int) string { return d.Domain })
	base := func(action string, extra ...predicate.Event) predicate.Event {
		return event.And(append([]predicate.Event{event.Action(action), counts(w, names)}, extra...)...)
	}
	sent, err := countByDomainAndProvider(ctx, s, base(systemevent.MessageSent, events.OnChannel(channels.Email)))
	if err != nil {
		return nil, err
	}
	rejected, err := countByDomainAndProvider(ctx, s, base(systemevent.EmailBounced, senderRejection()))
	if err != nil {
		return nil, err
	}
	var out []Rejections
	for _, d := range domains {
		for _, p := range mailboxproviders.Providers() {
			key := groupKey{domain: d.Domain, provider: p}
			byCode := rejected[key]
			total := lo.Sum(lo.Values(byCode))
			sentThere := lo.Sum(lo.Values(sent[key]))
			if total == 0 || !accepts(total, sentThere) {
				continue
			}
			answer, err := m.latestAnswer(ctx, s, base(systemevent.EmailBounced, senderRejection(), mailboxproviders.AtProvider(p), onDomains([]string{d.Domain})))
			if err != nil {
				return nil, err
			}
			out = append(out, Rejections{
				Domain: d, Provider: p, Count: total, Sent: sentThere,
				Code: mostFrequent(byCode), Answer: answer,
			})
		}
	}
	return out, nil
}

// groupKey is a Sending domain and the Mailbox provider of the recipient domains.
type groupKey struct {
	domain   string
	provider mailboxproviders.Provider
}

// countByDomainAndProvider counts the Events where selects by the Sending domain each names, the
// Mailbox provider of its recipient domain and its status code (the empty code for an Event with
// none); Events at no provider are left out.
func countByDomainAndProvider(ctx context.Context, s *ent.Scoped, where predicate.Event) (map[groupKey]map[string]int, error) {
	var rows []struct {
		Domain   string                     `sql:"domain"`
		Provider *mailboxproviders.Provider `sql:"provider"`
		Code     *string                    `sql:"code"`
		Count    int                        `sql:"count"`
	}
	err := s.Event().Query().Where(where).Modify(func(sel *sql.Selector) {
		domain := sendingDomainOf(sel)
		provider := mailboxproviders.JoinProvider(sel, sel.C(event.FieldEmail))
		var b sql.Builder
		b.SetDialect(sel.Dialect())
		code := b.Join(sqljson.ValuePath(sel.C(event.FieldProperties), sqljson.Path(systemevent.StatusCodeProperty), sqljson.Unquote(true))).String()
		sel.Select(sql.As(domain, "domain"), sql.As(provider, "provider"), sql.As(code, "code"), sql.As(sql.Count("*"), "count")).
			GroupBy(domain, provider, code)
	}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := map[groupKey]map[string]int{}
	for _, r := range rows {
		if r.Provider == nil {
			continue
		}
		key := groupKey{domain: r.Domain, provider: *r.Provider}
		if out[key] == nil {
			out[key] = map[string]int{}
		}
		out[key][lo.FromPtr(r.Code)] += r.Count
	}
	return out, nil
}

// mostFrequent is the code of byCode with the most Events, the smallest on a tie, and empty when
// the only Events have no code.
func mostFrequent(byCode map[string]int) string {
	codes := lo.Keys(byCode)
	slices.Sort(codes)
	best, most := "", 0
	for _, c := range codes {
		if c != "" && byCode[c] > most {
			best, most = c, byCode[c]
		}
	}
	return best
}

// latestAnswer is the reason of the latest Event where selects.
func (m *Module) latestAnswer(ctx context.Context, s *ent.Scoped, where predicate.Event) (string, error) {
	latest, err := s.Event().Query().Where(where).
		Order(ent.Desc(event.FieldOccurredAt), ent.Desc(event.FieldID)).First(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	answer, _ := latest.Properties[systemevent.ReasonProperty].(string)
	return answer, nil
}
