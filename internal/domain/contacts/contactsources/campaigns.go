package contactsources

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contactsource"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourceposition"
)

// Campaign is what a visit or a lead calls its campaign: an id, a name, both or neither.
type Campaign struct{ ID, Name string }

// Newcomers are the Contacts whose first Source calls its campaign so.
type Newcomers struct {
	CampaignID   string `sql:"campaign_id"`
	CampaignName string `sql:"campaign_name"`
	Contacts     int    `sql:"contacts"`
}

// NewcomersIn counts the Contacts whose first Source came from since up to until, by what it calls its
// campaign. A Contact whose Source is unknown is in no count.
func (*Module) NewcomersIn(ctx context.Context, s *scoped.Scoped, since, until time.Time) ([]Newcomers, error) {
	var rows []Newcomers
	err := s.ContactSource().Query().
		Where(contactsource.PositionEQ(sourceposition.First), contactsource.OccurredAtGTE(since), contactsource.OccurredAtLT(until)).
		Order(ent.Asc(contactsource.FieldCampaignID, contactsource.FieldCampaignName)).
		GroupBy(contactsource.FieldCampaignID, contactsource.FieldCampaignName).
		Aggregate(ent.As(ent.Count(), "contacts")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("count the new Contacts: %w", err)
	}
	return rows, nil
}

// CampaignsAtMost is how many campaigns CampaignsVisitedIn names at most for the visits, and as many for the leads, as
// the contracts of the report of campaigns say. The collect key is public, so anybody can make any number of them.
const CampaignsAtMost = 10_000

// Visited is the campaigns that visits and leads name.
type Visited struct {
	Campaigns []Campaign
	// All is false when they name more than CampaignsAtMost: these are the most visited then, and a campaign that
	// is not named may have a visit still.
	All bool
}

// CampaignsVisitedIn are the campaigns that the visits and the leads from since up to until name, those of
// people nobody knows included. The database groups them, so a period of millions of visits is read by the few
// campaigns they name.
func (*Module) CampaignsVisitedIn(ctx context.Context, s *scoped.Scoped, since, until time.Time) (Visited, error) {
	out := Visited{All: true}
	for _, action := range sourceActions {
		in, value := visitsource.CampaignProperties(action), CampaignValue
		if action == visitsource.ActionLead {
			// A lead's campaign is given by the platform, and not by an address it fills.
			value = propertyText
		}
		var rows []struct {
			ID   string `sql:"given_id"`
			Name string `sql:"given_name"`
		}
		err := s.Event().Query().Where(event.Action(action), event.OccurredAtGTE(since), event.OccurredAtLT(until)).
			Modify(func(sel *sql.Selector) {
				sel.SelectExpr().AppendSelectExprAs(value(sel, in.ID), "given_id").AppendSelectExprAs(value(sel, in.Name), "given_name").
					GroupBy("given_id", "given_name").
					OrderBy(sql.Desc(sql.Count("*")), sql.Desc(sql.Max(sel.C(event.FieldOccurredAt))), "given_id", "given_name").
					Limit(CampaignsAtMost + 1)
			}).Scan(ctx, &rows)
		if err != nil {
			return Visited{}, fmt.Errorf("read the campaigns of the visits: %w", err)
		}
		if len(rows) > CampaignsAtMost {
			out.All, rows = false, rows[:CampaignsAtMost]
		}
		for _, row := range rows {
			out.Campaigns = append(out.Campaigns, Campaign(row))
		}
	}
	out.Campaigns = lo.Uniq(out.Campaigns)
	return out, nil
}

// CampaignValue is a campaign parameter of a visit as it is read (visitstart.Entry.Filled): "" when
// the visit has none, or a placeholder no platform filled.
func CampaignValue(sel *sql.Selector, key string) sql.Querier {
	text := propertyText(sel, key)
	// raw sql: ent has no CASE expression.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("CASE WHEN ").Join(text).WriteString(" ~ ").Arg(visitstart.Placeholder).
			WriteString(" THEN '' ELSE ").Join(text).WriteString(" END")
	})
}

// propertyText is a property of an Event as text, "" when it has none.
func propertyText(sel *sql.Selector, key string) sql.Querier {
	properties := sel.C(event.FieldProperties)
	// raw sql: ent selects no member of a JSON column as text.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("COALESCE(").Ident(properties).WriteString(" ->> ").Arg(key).WriteString("::text, '')")
	})
}
