package adspend

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/adcampaign"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
)

// ReportInput is the period a report reads, by the ad accounts' own days: midnight UTC of its first and
// its last, which count in it.
type ReportInput struct {
	FirstDay, LastDay time.Time
}

// Report is what each campaign spent over a period, every origin and account added up (ADR 0427).
type Report struct {
	// Campaigns are those of all the Workspace's spend, whatever its day, so that a visit is of the same
	// campaign in every report.
	Campaigns adcampaign.Campaigns
	// Names are the latest names they have; a campaign whose rows give none is not there.
	Names map[adcampaign.Campaign]string
	// Spent are those with spend in the period.
	Spent map[adcampaign.Campaign]*CampaignSpend
}

// CampaignSpend is what one campaign spent over a period.
type CampaignSpend struct {
	// Spend is an amount for each currency, by its code.
	Spend []money.Amount
	// Impressions and Clicks add up the rows that know them, and are nil when none does.
	Impressions, Clicks *int64
	// Overlap is nil unless several origins hold spend of the campaign for one day.
	Overlap *Overlap
}

// Overlap is the spend several origins hold of one campaign on the same days.
type Overlap struct {
	Origins []adspendorigin.Origin
	// Days are the days, midnight UTC of each, in order.
	Days []time.Time
}

// Report reads what the campaigns spent over a period.
func (*Module) Report(ctx context.Context, s *scoped.Scoped, in ReportInput) (Report, error) {
	named, err := namesOfAll(ctx, s)
	if err != nil {
		return Report{}, err
	}
	out := Report{Campaigns: adcampaign.CampaignsOf(named), Names: map[adcampaign.Campaign]string{}, Spent: map[adcampaign.Campaign]*CampaignSpend{}}
	for _, names := range named {
		// They come the latest first.
		if campaign := out.Campaigns.Of(names); names.Name != "" && out.Names[campaign] == "" {
			out.Names[campaign] = names.Name
		}
	}
	inPeriod := entadspend.And(entadspend.DayGTE(in.FirstDay), entadspend.DayLTE(in.LastDay))
	rows, err := spentIn(ctx, s, inPeriod)
	if err != nil {
		return Report{}, err
	}
	origins := map[adcampaign.Campaign][]adspendorigin.Origin{}
	for _, r := range rows {
		campaign := out.Campaigns.Of(adcampaign.Names{ID: r.CampaignID, Name: r.CampaignName})
		spent := out.Spent[campaign]
		if spent == nil {
			spent = &CampaignSpend{}
			out.Spent[campaign] = spent
		}
		spent.Spend = AddTo(spent.Spend, money.New(r.Spend, r.Currency))
		spent.Impressions, spent.Clicks = PlusKnown(spent.Impressions, r.Impressions), PlusKnown(spent.Clicks, r.Clicks)
		if r.Spend.IsPositive() && !slices.Contains(origins[campaign], r.Origin) {
			origins[campaign] = append(origins[campaign], r.Origin)
		}
	}
	several := lo.PickBy(origins, func(_ adcampaign.Campaign, of []adspendorigin.Origin) bool { return len(of) > 1 })
	return out, out.findOverlaps(ctx, s, inPeriod, slices.Collect(maps.Keys(several)))
}

// namesOfAll is what the rows of the Workspace, whatever their day, call their campaigns, the latest first.
//
// It reads the index of the names by a loose scan: the last id and name with their latest day, then the last before
// them, one probe of the index for each, so the read grows with the campaigns and not with their days. The scan stands in
// for the ad_spend table in the ent query, with the workspace_id column that the scope's predicate names.
func namesOfAll(ctx context.Context, s *scoped.Scoped) ([]adcampaign.Names, error) {
	var named []adcampaign.Names
	err := s.AdSpend().Query().Select(entadspend.FieldCampaignID, entadspend.FieldCampaignName).Modify(func(sel *entsql.Selector) {
		ws := s.WorkspaceID()
		// raw sql: ent has no recursive query, and PostgreSQL's GROUP BY reads every row of the Workspace.
		sel.FromExpr(entsql.ExprFunc(func(b *entsql.Builder) {
			b.WriteString("(WITH RECURSIVE names (campaign_id, campaign_name, day) AS (" +
				"(SELECT campaign_id, campaign_name, day FROM ad_spend WHERE workspace_id = ").Arg(ws).
				WriteString(" ORDER BY campaign_id DESC, campaign_name DESC, day DESC LIMIT 1) UNION ALL " +
					"SELECT earlier.campaign_id, earlier.campaign_name, earlier.day FROM names CROSS JOIN LATERAL (SELECT campaign_id, campaign_name, day FROM ad_spend WHERE workspace_id = ").Arg(ws).
				WriteString(" AND (campaign_id, campaign_name) < (names.campaign_id, names.campaign_name)" +
					" ORDER BY campaign_id DESC, campaign_name DESC, day DESC LIMIT 1) AS earlier) SELECT ").Arg(ws).
				WriteString("::bigint AS workspace_id, campaign_id, campaign_name, day FROM names) AS ad_spend")
		}))
		// The scope's predicate is added after this, and names its column by the alias.
		sel.As(entadspend.Table).OrderBy(entsql.Desc(entadspend.FieldDay), entadspend.FieldCampaignID, entadspend.FieldCampaignName)
	}).Scan(ctx, &named)
	if err != nil {
		return nil, fmt.Errorf("read the names of the campaigns: %w", err)
	}
	return named, nil
}

// spentRow is what the rows of one origin and currency that call their campaign the same add up to.
type spentRow struct {
	CampaignID   string               `sql:"campaign_id"`
	CampaignName string               `sql:"campaign_name"`
	Origin       adspendorigin.Origin `sql:"origin"`
	Currency     string               `sql:"currency"`
	Spend        decimal.Decimal      `sql:"spent"`
	Impressions  *int64               `sql:"shown"`
	Clicks       *int64               `sql:"clicked"`
}

func spentIn(ctx context.Context, s *scoped.Scoped, inPeriod predicate.AdSpend) ([]spentRow, error) {
	var rows []spentRow
	err := s.AdSpend().Query().Where(inPeriod).Modify(func(sel *entsql.Selector) {
		columns := []string{sel.C(entadspend.FieldCampaignID), sel.C(entadspend.FieldCampaignName), sel.C(entadspend.FieldOrigin), sel.C(entadspend.FieldCurrency)}
		sel.Select(columns...).
			AppendSelectAs(entsql.Sum(sel.C(entadspend.FieldSpend)), "spent").
			AppendSelectAs(entsql.Sum(sel.C(entadspend.FieldImpressions)), "shown").
			AppendSelectAs(entsql.Sum(sel.C(entadspend.FieldClicks)), "clicked").
			GroupBy(columns...).OrderBy(columns...)
	}).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("add up the ad spend: %w", err)
	}
	return rows, nil
}

// findOverlaps finds the days several origins hold spend of one of the campaigns for.
func (r Report) findOverlaps(ctx context.Context, s *scoped.Scoped, inPeriod predicate.AdSpend, campaigns []adcampaign.Campaign) error {
	if len(campaigns) == 0 {
		return nil
	}
	// A row by its name alone may be of a campaign with an id.
	ids := lo.Uniq(lo.Map(campaigns, func(c adcampaign.Campaign, _ int) string { return c.ID }))
	rows, err := s.AdSpend().Query().
		Where(inPeriod, entadspend.Or(entadspend.CampaignIDIn(lo.Compact(ids)...), entadspend.CampaignID(""))).
		Where(func(sel *entsql.Selector) { sel.Where(entsql.GT(sel.C(entadspend.FieldSpend), 0)) }).
		Order(ent.Asc(entadspend.FieldDay, entadspend.FieldID)).
		Select(entadspend.FieldCampaignID, entadspend.FieldCampaignName, entadspend.FieldOrigin, entadspend.FieldDay).
		All(ctx)
	if err != nil {
		return fmt.Errorf("read the days several origins hold spend for: %w", err)
	}
	byCampaign := lo.GroupBy(rows, func(row *ent.AdSpend) adcampaign.Campaign {
		return r.Campaigns.Of(adcampaign.Names{ID: row.CampaignID, Name: row.CampaignName})
	})
	for _, campaign := range campaigns {
		overlap := &Overlap{}
		for _, ofDay := range lo.PartitionBy(byCampaign[campaign], func(row *ent.AdSpend) int64 { return row.Day.Unix() }) {
			origins := lo.Uniq(lo.Map(ofDay, func(row *ent.AdSpend, _ int) adspendorigin.Origin { return row.Origin }))
			if len(origins) > 1 {
				overlap.Origins = lo.Union(overlap.Origins, origins)
				overlap.Days = append(overlap.Days, ofDay[0].Day)
			}
		}
		if len(overlap.Days) > 0 {
			slices.Sort(overlap.Origins)
			r.Spent[campaign].Overlap = overlap
		}
	}
	return nil
}

// AddTo adds the amount to those of its currency and keeps the amounts by the codes of their
// currencies: two currencies are never added up.
func AddTo(amounts []money.Amount, a money.Amount) []money.Amount {
	at, found := slices.BinarySearchFunc(amounts, a.Currency(), func(b money.Amount, code string) int { return cmp.Compare(b.Currency(), code) })
	if found {
		sum := slices.Clone(amounts)
		sum[at] = sum[at].Plus(a)
		return sum
	}
	return slices.Insert(slices.Clone(amounts), at, a)
}

// PlusKnown adds up two counts of which either may be unknown, nil.
func PlusKnown(a, b *int64) *int64 {
	if a == nil || b == nil {
		return cmp.Or(a, b)
	}
	return new(*a + *b)
}
