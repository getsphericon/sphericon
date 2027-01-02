package analyticsreport

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/adcampaign"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
)

// CampaignRowKind is what a row of the report of campaigns is of. It is a closed enum (rule 19 of
// REVIEW.md).
type CampaignRowKind string

const (
	// RowCampaign is a campaign.
	RowCampaign CampaignRowKind = "campaign"
	// RowSpendWithoutVisits is a campaign with spend that no visit or lead of the period names.
	RowSpendWithoutVisits CampaignRowKind = "spend_without_visits"
	// RowVisitsWithoutCampaign is all that came by a Source that names no campaign.
	RowVisitsWithoutCampaign CampaignRowKind = "visits_without_campaign"
	// RowOrdersWithoutSource is the Orders with no Source but a direct one in the Ad window before them.
	RowOrdersWithoutSource CampaignRowKind = "orders_without_source"
)

// Days are Report days or an ad account's own, From the first To the last, YYYY-MM-DD.
type Days struct{ From, To string }

// CampaignFigures is what campaigns cost and brought in a period (ADR 0427).
type CampaignFigures struct {
	// Spend is an amount for each currency, empty when none is known.
	Spend []money.Amount
	// Impressions and Clicks are nil when unknown.
	Impressions, Clicks *int64
	NewContacts         int
	NewBuyers           int
	Orders              int
	// Revenue is in the Reporting currency.
	Revenue money.Amount
}

func (f CampaignFigures) plus(o CampaignFigures) CampaignFigures {
	return CampaignFigures{
		Spend:       lo.Reduce(o.Spend, func(sum []money.Amount, a money.Amount, _ int) []money.Amount { return adspend.AddTo(sum, a) }, f.Spend),
		Impressions: adspend.PlusKnown(f.Impressions, o.Impressions), Clicks: adspend.PlusKnown(f.Clicks, o.Clicks),
		NewContacts: f.NewContacts + o.NewContacts, NewBuyers: f.NewBuyers + o.NewBuyers, Orders: f.Orders + o.Orders,
		Revenue: f.Revenue.Plus(o.Revenue),
	}
}

// spentIn is the spend when all of it is in the currency of the revenue; false when none is known, or some
// is in another.
func (f CampaignFigures) spentIn() (money.Amount, bool) {
	if len(f.Spend) != 1 || f.Spend[0].Currency() != f.Revenue.Currency() {
		return money.Amount{}, false
	}
	return f.Spend[0], true
}

// CampaignOverlap is the spend more than one origin holds of a campaign for the same days.
type CampaignOverlap struct {
	Origins []adspendorigin.Origin
	Days    []Days
}

// CampaignRow is a row of the report of campaigns.
type CampaignRow struct {
	CampaignFigures

	Kind CampaignRowKind
	// CampaignID and CampaignName are nil when they are unknown, and in a row of no campaign.
	CampaignID, CampaignName *string
	// CostOfNewBuyer and ReturnOnAdSpend are nil unless all the spend is known in the currency of the revenue, and
	// while an Order came by a name that this campaign shares.
	CostOfNewBuyer  *money.Amount
	ReturnOnAdSpend *float64
	Overlap         *CampaignOverlap
	// NameShared tells that a visit or a lead gave a name of this campaign alone, and several campaigns have it.
	// What came by it is in the row of the name.
	NameShared bool
}

// Campaigns is the report of campaigns: what each cost and brought (ADR 0427).
type Campaigns struct {
	Rows              pagination.Page[CampaignRow]
	Period            Days
	AdWindowDays      int
	ReportingCurrency *string
	// Total is every row of every page, each Order once.
	Total CampaignFigures
	// OverlappingCampaigns is how many rows have an Overlap.
	OverlappingCampaigns int
	OtherCurrencyOrders  []orders.CurrencyOrders
	// AllVisitsRead is false when the visits of the period name more campaigns than the report takes. One that only
	// visits name may be missing then, and none is said to have no visits.
	AllVisitsRead bool
	// VisitorsDeletedUpTo is set when the period reaches back before it: the visits of the Visitors nobody
	// identified deleted up to then are missing (ADR 0215), so a campaign only they came by has no row or is
	// said to have no visits.
	VisitorsDeletedUpTo *time.Time
}

// Campaigns reads what each campaign cost and brought over the Report days of p. The Source of an Order is
// found from the Events as the report is read, and kept nowhere, so a change of the Ad window, a visit stitched
// to a Contact later, a Merge and an Erasure change the whole past alike. Spend is by the days of its ad account,
// which are taken for the Report days of the same date.
func (m *UseCase) Campaigns(ctx context.Context, s *scoped.Scoped, p reportday.Period, page pagination.Params) (*Campaigns, error) {
	return readOver(ctx, m, s, p, func(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*Campaigns, error) {
		ws, err := s.Workspace(ctx)
		if err != nil {
			return nil, err
		}
		window := workspaces.AdWindowDays(ws)
		first, last, err := calendarDays(days)
		if err != nil {
			return nil, err
		}
		spend, err := m.spend.Report(ctx, s, adspend.ReportInput{FirstDay: first, LastDay: last})
		if err != nil {
			return nil, err
		}
		rows := newCampaignRows(spend, money.New(decimal.Zero, lo.FromPtr(ws.ReportingCurrency)))
		newcomers, err := m.sources.NewcomersIn(ctx, s, days.Since, days.Until)
		if err != nil {
			return nil, err
		}
		placed, err := m.revenues.PlacedOver(ctx, s, days)
		if err != nil {
			return nil, err
		}
		counted, others := lo.FilterReject(placed, func(o orders.Placed, _ int) bool { return o.Net.Currency() == rows.zero.Currency() })
		sources, err := m.sourcesOf(ctx, s, counted, window)
		if err != nil {
			return nil, err
		}
		visited, err := m.sources.CampaignsVisitedIn(ctx, s, days.Since, days.Until)
		if err != nil {
			return nil, err
		}
		missing, err := m.visitorsDeletedUpTo(ctx, s, days)
		if err != nil {
			return nil, err
		}
		rows.learn(newcomers, sources, visited.Campaigns)
		for _, n := range newcomers {
			rows.of(adcampaign.Names{ID: n.CampaignID, Name: n.CampaignName}).NewContacts += n.Contacts
		}
		for i, o := range counted {
			row := rows.ofSource(sources[i])
			row.Orders++
			row.Revenue = row.Revenue.Plus(o.Net)
			if o.First {
				row.NewBuyers++
			}
		}
		rows.tellVisits(visited)
		out := rows.report(page)
		out.AllVisitsRead, out.VisitorsDeletedUpTo = visited.All, missing
		out.Period, out.AdWindowDays, out.ReportingCurrency = Days{From: days.First(), To: days.Last()}, window, ws.ReportingCurrency
		out.OtherCurrencyOrders = byCurrency(others)
		return out, nil
	})
}

// calendarDays are the first and the last of the Report days as the days of ad spend are kept.
func calendarDays(days reportday.Window) (first, last time.Time, err error) {
	if first, err = time.Parse(time.DateOnly, days.First()); err != nil {
		return first, last, fmt.Errorf("read the first Report day: %w", err)
	}
	if last, err = time.Parse(time.DateOnly, days.Last()); err != nil {
		return first, last, fmt.Errorf("read the last Report day: %w", err)
	}
	return first, last, nil
}

// sourcesOf is the last Source that is not direct in the Ad window before each of the Orders, nil when there
// is none. An Order of nobody known has none.
func (m *UseCase) sourcesOf(ctx context.Context, s *scoped.Scoped, placed []orders.Placed, window int) ([]*visitsource.Source, error) {
	return m.sources.LastIn(ctx, s, lo.Map(placed, func(o orders.Placed, _ int) contactsources.Span {
		return contactsources.Span{ContactID: o.ContactID, From: o.At.AddDate(0, 0, -window), Before: o.At}
	}))
}

// byCurrency counts the Orders of each currency, by its code.
func byCurrency(placed []orders.Placed) []orders.CurrencyOrders {
	counts := lo.CountValuesBy(placed, func(o orders.Placed) string { return o.Net.Currency() })
	out := lo.MapToSlice(counts, func(code string, n int) orders.CurrencyOrders {
		return orders.CurrencyOrders{Currency: code, Orders: n}
	})
	slices.SortFunc(out, func(a, b orders.CurrencyOrders) int { return cmp.Compare(a.Currency, b.Currency) })
	return out
}

// campaignRows is the report as it is put together.
type campaignRows struct {
	zero  money.Amount
	spend adspend.Report
	// unspent are the campaigns that visits name and no spend does.
	unspent                        adcampaign.Campaigns
	campaigns                      map[adcampaign.Campaign]*CampaignRow
	withoutCampaign, withoutSource *CampaignRow
	// shared are the campaigns of each name that a Source gave alone and several have.
	shared map[string][]adcampaign.Campaign
}

func newCampaignRows(spend adspend.Report, zero money.Amount) *campaignRows {
	r := &campaignRows{zero: zero, spend: spend, campaigns: map[adcampaign.Campaign]*CampaignRow{}, shared: map[string][]adcampaign.Campaign{}}
	r.withoutCampaign, r.withoutSource = r.row(RowVisitsWithoutCampaign), r.row(RowOrdersWithoutSource)
	for campaign, spent := range spend.Spent {
		row := r.campaign(campaign, "")
		row.Spend, row.Impressions, row.Clicks = spent.Spend, spent.Impressions, spent.Clicks
		if spent.Overlap != nil {
			row.Overlap = &CampaignOverlap{Origins: spent.Overlap.Origins, Days: runsOf(spent.Overlap.Days)}
		}
	}
	return r
}

func (r *campaignRows) row(kind CampaignRowKind) *CampaignRow {
	return &CampaignRow{Kind: kind, Revenue: r.zero}
}

// campaign is the row of the campaign, a new one when it has none yet. name is what a Source calls it, for a
// campaign whose spend gives no name.
func (r *campaignRows) campaign(c adcampaign.Campaign, name string) *CampaignRow {
	row := r.campaigns[c]
	if row == nil {
		row = r.row(RowCampaign)
		row.CampaignID = lo.EmptyableToPtr(c.ID)
		r.campaigns[c] = row
	}
	if row.CampaignName == nil {
		// An id given as the name is no name.
		row.CampaignName = lo.EmptyableToPtr(cmp.Or(r.spend.Names[c], c.Name, lo.Ternary(name == c.ID, "", name)))
	}
	return row
}

// learn takes the campaigns no spend is known of from what the Sources call theirs, to join a name given alone
// with the id that others give it with, as the spend's own are joined.
func (r *campaignRows) learn(newcomers []contactsources.Newcomers, sources []*visitsource.Source, visited []contactsources.Campaign) {
	named := lo.Map(newcomers, func(n contactsources.Newcomers, _ int) adcampaign.Names {
		return adcampaign.Names{ID: n.CampaignID, Name: n.CampaignName}
	})
	for _, visit := range visited {
		named = append(named, adcampaign.Names(visit))
	}
	for _, source := range sources {
		if source != nil {
			named = append(named, namesOf(*source))
		}
	}
	r.unspent = adcampaign.CampaignsOf(lo.FilterMap(lo.Uniq(named), func(n adcampaign.Names, _ int) (adcampaign.Names, bool) {
		return n, n != adcampaign.Names{} && len(r.spend.Campaigns.Fitting(n)) == 0
	}))
}

func namesOf(source visitsource.Source) adcampaign.Names {
	return adcampaign.Names{ID: source.CampaignID, Name: source.CampaignName}
}

func (r *campaignRows) ofSource(source *visitsource.Source) *CampaignRow {
	if source == nil {
		return r.withoutSource
	}
	return r.of(namesOf(*source))
}

// of is the row of what a Source calls its campaign.
func (r *campaignRows) of(named adcampaign.Names) *CampaignRow {
	if named == (adcampaign.Names{}) {
		return r.withoutCampaign
	}
	fitting := r.spend.Campaigns.Fitting(named)
	if len(fitting) == 0 {
		fitting = r.unspent.Fitting(named)
	}
	if len(fitting) == 1 {
		return r.campaign(fitting[0], named.Name)
	}
	r.shared[named.Name] = fitting
	return r.campaign(adcampaign.Campaign{Name: named.Name}, "")
}

// tellVisits gives a row to every campaign that a visit or a lead of the period names, and marks those with spend
// that none does. A campaign with an Order by a visit before the period is not marked: its links carry their tags.
func (r *campaignRows) tellVisits(visited contactsources.Visited) {
	quiet := lo.PickBy(r.campaigns, func(_ adcampaign.Campaign, row *CampaignRow) bool {
		return len(row.Spend) > 0 && row.NewContacts == 0 && row.Orders == 0
	})
	for _, named := range visited.Campaigns {
		r.of(adcampaign.Names(named))
		// A name several campaigns have is a visit of one of them, so none of them is said to have none.
		for _, campaign := range r.spend.Campaigns.Fitting(adcampaign.Names(named)) {
			delete(quiet, campaign)
		}
	}
	if !visited.All {
		return
	}
	for _, row := range quiet {
		row.Kind = RowSpendWithoutVisits
	}
}

// tellShared marks the rows of a name that several campaigns have, and returns those with an Order or a new buyer that
// may be another's: what a new buyer of theirs cost, and their return, are unknown.
func (r *campaignRows) tellShared() (unsure map[*CampaignRow]bool) {
	unsure = map[*CampaignRow]bool{}
	for name, campaigns := range r.shared {
		ofName := r.campaigns[adcampaign.Campaign{Name: name}]
		for _, row := range append(lo.FilterMap(campaigns, func(c adcampaign.Campaign, _ int) (*CampaignRow, bool) {
			row, ok := r.campaigns[c]
			return row, ok
		}), ofName) {
			row.NameShared = true
			unsure[row] = unsure[row] || ofName.Orders > 0
		}
	}
	return unsure
}

// report is the page of the rows, with the total of them all.
func (r *campaignRows) report(p pagination.Params) *Campaigns {
	unsure := r.tellShared()
	campaigns := lo.Values(r.campaigns)
	slices.SortFunc(campaigns, func(a, b *CampaignRow) int {
		return cmp.Or(
			r.spentOf(b).Cmp(r.spentOf(a)), cmp.Compare(len(b.Spend), len(a.Spend)), b.Revenue.Decimal().Cmp(a.Revenue.Decimal()),
			cmp.Compare(b.NewContacts, a.NewContacts), cmp.Compare(lo.FromPtr(a.CampaignName), lo.FromPtr(b.CampaignName)),
			cmp.Compare(lo.FromPtr(a.CampaignID), lo.FromPtr(b.CampaignID)),
		)
	})
	without := lo.Filter([]*CampaignRow{r.withoutCampaign, r.withoutSource}, func(row *CampaignRow, _ int) bool { return row.NewContacts > 0 || row.Orders > 0 })
	rows := lo.Map(slices.Concat(without, campaigns), func(row *CampaignRow, _ int) CampaignRow {
		if unsure[row] {
			return *row
		}
		return row.settled()
	})
	return &Campaigns{
		Rows: pagination.NewPage(lo.Slice(rows, p.Offset(), p.Offset()+p.PageSize), p, len(rows)),
		Total: lo.Reduce(rows, func(sum CampaignFigures, row CampaignRow, _ int) CampaignFigures {
			return sum.plus(row.CampaignFigures)
		},
			CampaignFigures{Revenue: r.zero}),
		OverlappingCampaigns: lo.CountBy(rows, func(row CampaignRow) bool { return row.Overlap != nil }),
	}
}

// spentOf is what the row spent in the Reporting currency, which the rows are put in order by.
func (r *campaignRows) spentOf(row *CampaignRow) decimal.Decimal {
	spent, _ := lo.Find(row.Spend, func(a money.Amount) bool { return a.Currency() == r.zero.Currency() })
	return spent.Decimal()
}

// settled is the row with the figures that follow from the others.
func (row CampaignRow) settled() CampaignRow {
	spent, ok := row.spentIn()
	if !ok {
		return row
	}
	if row.NewBuyers > 0 {
		row.CostOfNewBuyer = new(spent.Per(row.NewBuyers))
	}
	if spent.Decimal().IsPositive() {
		row.ReturnOnAdSpend = new(row.Revenue.Decimal().Div(spent.Decimal()).InexactFloat64())
	}
	return row
}

// runsOf puts days, in order, into runs without a gap.
func runsOf(days []time.Time) []Days {
	var runs []Days
	for i, day := range days {
		if i > 0 && day.Equal(days[i-1].AddDate(0, 0, 1)) {
			runs[len(runs)-1].To = day.Format(time.DateOnly)
			continue
		}
		runs = append(runs, Days{From: day.Format(time.DateOnly), To: day.Format(time.DateOnly)})
	}
	return runs
}
