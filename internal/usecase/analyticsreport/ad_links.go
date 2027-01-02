package analyticsreport

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/adlinks"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const (
	// adLinkDays is the period the arrivals are read over: it bounds what is read of a large history.
	adLinkDays = 30
	// untaggedGroups is how many groups of untagged paid visits are listed, the largest first.
	untaggedGroups = 20
	// doubtfulGroups bounds the groups only the rule of a Source can decide.
	doubtfulGroups = 100
)

// UntaggedVisits are the paid visits of one tagging that came without a `utm_id`.
type UntaggedVisits struct {
	Source, Medium, Campaign string
	// ClickID is the parameter of the click ID the ad's platform added, empty when none did.
	ClickID string
	Visits  int
	LastAt  time.Time
}

// AdLinks are the link suffixes of the ad platforms and whether visits tagged by them arrive.
type AdLinks struct {
	Links    []adlinks.Link
	From, To string
	// LastTaggedAt is when the last visit of the period with a `utm_id` came, nil when none did.
	LastTaggedAt *time.Time
	// UntaggedVisits counts the paid visits of the period without a `utm_id`; Untagged are the
	// largest groups of them.
	UntaggedVisits int
	Untagged       []UntaggedVisits
	// VisitorsDeletedUpTo is set when the period reaches back before it: the visits of the Visitors nobody
	// identified deleted up to then are missing (ADR 0215), the tagged ones too.
	VisitorsDeletedUpTo *time.Time
}

// AdLinks reads the last adLinkDays Report days. A visit is paid when the parameters of its address
// say so by the rule of a Source (visitsource), with a value no platform filled read as absent
// (visitstart).
//
// The collect key is public, so anybody can make any number of groups: they are bounded in the
// database, and the unpaid ones are left out before the bound, so that they take no paid group's
// place. A paid medium, or a click ID with no medium, says an ad whatever the source. Only a click ID
// beside a medium that names nothing known is left to the rule, which asks the source: of those the
// doubtfulGroups largest are read.
func (m *UseCase) AdLinks(ctx context.Context, s *scoped.Scoped) (*AdLinks, error) {
	return readOver(ctx, m, s, reportday.Last(adLinkDays), func(ctx context.Context, s *scoped.Scoped, window reportday.Window) (*AdLinks, error) {
		missing, err := m.visitorsDeletedUpTo(ctx, s, window)
		if err != nil {
			return nil, err
		}
		out, err := adLinks(ctx, s, window)
		if err != nil {
			return nil, err
		}
		out.VisitorsDeletedUpTo = missing
		return out, nil
	})
}

func adLinks(ctx context.Context, s *scoped.Scoped, window reportday.Window) (*AdLinks, error) {
	out := &AdLinks{Links: adlinks.All(), From: window.First(), To: window.Last()}
	visits := func() *ent.EventQuery {
		return s.Event().Query().Where(event.Action(systemevent.VisitStarted),
			event.OccurredAtGTE(window.Since), event.OccurredAtLT(window.Until))
	}

	tagged, err := visits().
		Where(func(sel *sql.Selector) { sel.Where(notEmpty(contactsources.CampaignValue(sel, "utm_id"))) }).
		Order(ent.Desc(event.FieldOccurredAt, event.FieldID)).First(ctx)
	switch {
	case err == nil:
		out.LastTaggedAt = &tagged.OccurredAt
	case !ent.IsNotFound(err):
		return nil, fmt.Errorf("find the last tagged visit: %w", err)
	}

	paid, total, err := untaggedGroupsOf(ctx, visits(), untaggedGroups, func(f addressFields) *sql.Predicate {
		return sql.Or(f.medium("~", visitsource.PaidMedia), sql.And(f.hasClick, sql.Not(f.hasMedium)))
	})
	if err != nil {
		return nil, fmt.Errorf("read the paid visits without a campaign's id: %w", err)
	}
	doubtful, _, err := untaggedGroupsOf(ctx, visits(), doubtfulGroups, func(f addressFields) *sql.Predicate {
		return sql.And(f.hasClick, f.hasMedium, f.medium("!~", visitsource.PaidMedia),
			f.medium("!~", visitsource.UnpaidMedia), f.source("!~", visitsource.MailSource))
	})
	if err != nil {
		return nil, fmt.Errorf("read the visits of an unknown medium without a campaign's id: %w", err)
	}
	doubtful = lo.Filter(doubtful, func(g UntaggedVisits, _ int) bool { return adlinks.IsPaid(g.Source, g.Medium, g.ClickID) })
	out.UntaggedVisits = total + lo.SumBy(doubtful, func(g UntaggedVisits) int { return g.Visits })
	paid = append(paid, doubtful...)
	slices.SortFunc(paid, func(a, b UntaggedVisits) int {
		return cmp.Or(cmp.Compare(b.Visits, a.Visits), b.LastAt.Compare(a.LastAt),
			cmp.Compare(a.Source, b.Source), cmp.Compare(a.Medium, b.Medium),
			cmp.Compare(a.Campaign, b.Campaign), cmp.Compare(a.ClickID, b.ClickID))
	})
	out.Untagged = lo.Slice(paid, 0, untaggedGroups)
	return out, nil
}

func notEmpty(value sql.Querier) *sql.Predicate {
	// raw sql: ent compares columns, not expressions.
	return sql.P(func(b *sql.Builder) { b.Join(value).WriteString(" <> ''") })
}

// matches compares value, as the rule of a Source spells it, with the pattern by the operator.
func matches(value sql.Querier, operator, pattern string) *sql.Predicate {
	// raw sql: ent has no regular expression.
	return sql.P(func(b *sql.Builder) {
		b.WriteString("lower(btrim(").Join(value).WriteString(`, E' \t\r\n')) ` + operator + " ").Arg(pattern)
	})
}

// addressFields are what a predicate over the address of a visit asks.
type addressFields struct {
	hasClick, hasMedium *sql.Predicate
	medium, source      func(operator, pattern string) *sql.Predicate
}

// untaggedGroupsOf groups, in the database, the visits without a `utm_id` that match where, the
// largest limit groups of them, and counts the visits of all the groups.
func untaggedGroupsOf(ctx context.Context, visits *ent.EventQuery, limit int,
	where func(addressFields) *sql.Predicate,
) ([]UntaggedVisits, int, error) {
	var rows []struct {
		Source   string    `sql:"source"`
		Medium   string    `sql:"medium"`
		Campaign string    `sql:"campaign"`
		ClickID  string    `sql:"click_id"`
		Count    int       `sql:"count"`
		Total    int       `sql:"total"`
		LastAt   time.Time `sql:"last_at"`
	}
	err := visits.Modify(func(sel *sql.Selector) {
		has := func(click visitsource.AdClick) *sql.Predicate {
			return sql.Or(lo.Map(click.Params, func(p string, _ int) *sql.Predicate { return notEmpty(contactsources.CampaignValue(sel, p)) })...)
		}
		field := func(key string) func(string, string) *sql.Predicate {
			return func(operator, pattern string) *sql.Predicate {
				return matches(contactsources.CampaignValue(sel, key), operator, pattern)
			}
		}
		sel.Where(sql.And(sql.Not(notEmpty(contactsources.CampaignValue(sel, "utm_id"))), where(addressFields{
			hasClick:  sql.Or(lo.Map(visitsource.AdClicks, func(c visitsource.AdClick, _ int) *sql.Predicate { return has(c) })...),
			hasMedium: notEmpty(contactsources.CampaignValue(sel, "utm_medium")),
			medium:    field("utm_medium"),
			source:    field("utm_source"),
		})))
		// raw sql: ent has no CASE expression.
		click := sql.ExprFunc(func(b *sql.Builder) {
			b.WriteString("CASE")
			for _, click := range visitsource.AdClicks {
				b.WriteString(" WHEN ").Join(has(click)).WriteString(" THEN ").Arg(click.Name).WriteString("::text")
			}
			b.WriteString(" ELSE '' END")
		})
		// raw sql: ent has no window function: the visits of every group, past the limit too.
		total := sql.ExprFunc(func(b *sql.Builder) { b.WriteString("(SUM(COUNT(*)) OVER ())::bigint") })
		sel.SelectExpr().
			AppendSelectExprAs(contactsources.CampaignValue(sel, "utm_source"), "source").
			AppendSelectExprAs(contactsources.CampaignValue(sel, "utm_medium"), "medium").
			AppendSelectExprAs(contactsources.CampaignValue(sel, "utm_campaign"), "campaign").
			AppendSelectExprAs(click, "click_id").
			AppendSelectAs(sql.Count("*"), "count").
			AppendSelectExprAs(total, "total").
			AppendSelectAs(sql.Max(sel.C(event.FieldOccurredAt)), "last_at").
			GroupBy("source", "medium", "campaign", "click_id").
			OrderBy(sql.Desc("count"), sql.Desc("last_at"), "source", "medium", "campaign", "click_id").
			Limit(limit)
	}).Scan(ctx, &rows)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return nil, 0, nil
	}
	out := make([]UntaggedVisits, len(rows))
	for i, r := range rows {
		out[i] = UntaggedVisits{Source: r.Source, Medium: r.Medium, Campaign: r.Campaign, ClickID: r.ClickID, Visits: r.Count, LastAt: r.LastAt}
	}
	return out, rows[0].Total, nil
}
