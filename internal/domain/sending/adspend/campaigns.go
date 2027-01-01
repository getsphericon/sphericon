package adspend

import (
	"cmp"
	"context"
	"iter"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendoverlap"
)

// A campaign goes by its id, and an origin that knows no id gives its name. So of the rows of one
// origin, account and day, one with only a name and one with an id and the same name are the same
// campaign, and only one of them is kept: this file finds the pair, among the rows given together and
// between them and the rows held.

const (
	// maxElsewhere is how many places a preview names.
	maxElsewhere = 50
	// maxElsewhereCampaigns is how many campaigns it names in each.
	maxElsewhereCampaigns = 10
)

// campaignDay is a campaign, by its id or by its name, on a day in an account. Ids and names are kept
// in maps of their own.
type campaignDay struct{ account, campaign, day string }

func byID(account, id string, day time.Time) campaignDay {
	return campaignDay{account: account, campaign: id, day: day.Format(time.DateOnly)}
}

func byName(account, name string, day time.Time) campaignDay {
	return campaignDay{account: account, campaign: name, day: day.Format(time.DateOnly)}
}

func (r Row) byID() campaignDay   { return byID(r.AccountID, r.CampaignID, r.Day) }
func (r Row) byName() campaignDay { return byName(r.AccountID, r.CampaignName, r.Day) }

// named reports whether a row, wrong or right, says what campaign and day it is of.
func (r Row) named() bool { return !r.Day.IsZero() && (r.CampaignID != "" || r.CampaignName != "") }

// right are the rows that are not refused.
func right(items []batch.Item[checked]) []checked {
	return lo.FilterMap(items, func(i batch.Item[checked], _ int) (checked, bool) { return i.Value, i.Err == nil })
}

// saying are the rows, wrong or right, that say what campaign and day they are of: the ones whose
// campaigns settle needs to find among the rows held.
func saying(items []batch.Item[checked]) []checked {
	return lo.FilterMap(items, func(i batch.Item[checked], _ int) (checked, bool) { return i.Value, i.Value.named() })
}

// refuseRepeated refuses each right row that another row is of the same campaign, account and day as,
// also one that is wrong elsewhere: what it would have said is a part of the sum all the same.
func refuseRepeated(items []batch.Item[checked]) []batch.Item[checked] {
	ids, nameOnly, withID := map[campaignDay]int{}, map[campaignDay]int{}, map[campaignDay]int{}
	for _, i := range items {
		switch r := i.Value; {
		case !r.named():
		case r.CampaignID == "":
			nameOnly[r.byName()]++
		default:
			ids[r.byID()]++
			withID[r.byName()]++
		}
	}
	for n, i := range items {
		if i.Err != nil {
			continue
		}
		r := i.Value
		repeated := ids[r.byID()] > 1 || nameOnly[r.byName()] > 0
		if r.CampaignID == "" {
			repeated = nameOnly[r.byName()] > 1 || withID[r.byName()] > 0
		}
		if repeated {
			items[n].Err = ErrRepeated
		}
	}
	return items
}

// near are the rows held for the campaigns of rows, by their ids and their names, around their days:
// only what names each of them.
func near(ctx context.Context, s *scoped.Scoped, rows []checked, where ...predicate.AdSpend) ([]*ent.AdSpend, error) {
	rows = slices.SortedFunc(slices.Values(rows), func(a, b checked) int { return a.Day.Compare(b.Day) })
	found := map[int64]*ent.AdSpend{}
	for chunk := range slices.Chunk(rows, writeChunk) {
		ids := lo.Uniq(lo.FilterMap(chunk, func(r checked, _ int) (string, bool) { return r.CampaignID, r.CampaignID != "" }))
		names := lo.Uniq(lo.FilterMap(chunk, func(r checked, _ int) (string, bool) { return r.CampaignName, r.CampaignName != "" }))
		held, err := s.AdSpend().Query().
			Where(where...).
			Where(entadspend.DayGTE(chunk[0].Day), entadspend.DayLTE(chunk[len(chunk)-1].Day),
				entadspend.Or(entadspend.CampaignIDIn(ids...), entadspend.CampaignNameIn(names...))).
			Select(entadspend.FieldID, entadspend.FieldOrigin, entadspend.FieldAccountID, entadspend.FieldCampaignID,
				entadspend.FieldCampaignName, entadspend.FieldDay, entadspend.FieldAdSpendEntryID).
			All(ctx)
		if err != nil {
			return nil, err
		}
		for _, h := range held {
			found[h.ID] = h
		}
	}
	return slices.Collect(maps.Values(found)), nil
}

// held is what an origin holds of the campaigns of some rows.
type held struct {
	// nameOfID is the name of each campaign with an id that has a row, empty for none.
	nameOfID map[campaignDay]string
	// idsOfName are the ids of the campaigns of a name.
	idsOfName map[campaignDay][]string
	// nameOnly are the rows of a name with no id.
	nameOnly map[campaignDay]int64
}

func heldOf(rows []*ent.AdSpend, origin adspendorigin.Origin) held {
	h := held{nameOfID: map[campaignDay]string{}, idsOfName: map[campaignDay][]string{}, nameOnly: map[campaignDay]int64{}}
	for _, r := range rows {
		name := byName(r.AccountID, r.CampaignName, r.Day)
		switch {
		case r.Origin != origin:
		case r.CampaignID == "":
			h.nameOnly[name] = r.ID
		default:
			h.nameOfID[byID(r.AccountID, r.CampaignID, r.Day)] = r.CampaignName
			h.idsOfName[name] = append(h.idsOfName[name], r.CampaignID)
		}
	}
	return h
}

// settle gives a row with only an id the name held under it, which a later row may give alone. It gives
// a row with only a name the id of the one campaign held under it, so that it replaces
// that campaign's row, and refuses it as ErrAmbiguous when several are. A wrong row gets them too, so
// that it counts as a row of its campaign, and keeps its own refusal.
func (h held) settle(items []batch.Item[checked]) []batch.Item[checked] {
	for n, i := range items {
		if !i.Value.named() {
			continue
		}
		if i.Value.CampaignID != "" {
			items[n].Value.CampaignName = cmp.Or(i.Value.CampaignName, h.nameOfID[i.Value.byID()])
			continue
		}
		switch ids := h.idsOfName[i.Value.byName()]; {
		case len(ids) == 1:
			items[n].Value.CampaignID = ids[0]
		case len(ids) > 1 && i.Err == nil:
			items[n].Err = ErrAmbiguous
		}
	}
	// A row given by that id under another name is then of the same campaign.
	return refuseRepeated(items)
}

// adopt makes the rows held under a name alone those of the campaign that comes with an id and that
// name. Such a row takes the id and keeps its own, for the rows to be written over it; it goes when the
// campaign has a row of the day already.
func (h held) adopt(ctx context.Context, ts *scoped.Scoped, rows []checked) error {
	taking, doubled := map[string][]int64{}, []int64{}
	for i := range rows {
		r := &rows[i]
		id, ok := h.nameOnly[r.byName()]
		if !ok || r.CampaignID == "" {
			continue
		}
		// Two campaigns may come with one name: the first takes the row.
		delete(h.nameOnly, r.byName())
		if _, ok := h.nameOfID[r.byID()]; ok {
			doubled = append(doubled, id)
		} else {
			taking[r.CampaignID] = append(taking[r.CampaignID], id)
		}
	}
	for chunk := range slices.Chunk(doubled, writeChunk) {
		if _, err := ts.AdSpend().Delete().Where(entadspend.IDIn(chunk...)).Exec(ctx); err != nil {
			return err
		}
	}
	for _, campaign := range slices.Sorted(maps.Keys(taking)) {
		for chunk := range slices.Chunk(taking[campaign], writeChunk) {
			if err := ts.AdSpend().Update().Where(entadspend.IDIn(chunk...)).SetCampaignID(campaign).Exec(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

// Elsewhere is adspendoverlap.Elsewhere. A preview names the first maxElsewhereCampaigns campaigns of each.
type Elsewhere = adspendoverlap.Elsewhere

// accounts are rows of one campaign and day, of two accounts at most: enough to tell whether one of
// them is of another account than a row held.
type accounts []checked

func (a accounts) with(r checked) accounts {
	if len(a) == 0 || len(a) == 1 && a[0].AccountID != r.AccountID {
		return append(a, r)
	}
	return a
}

// pairs are the rows of near that are of the campaign and the day of some of rows, each with those rows.
func pairs(rows []checked, near []*ent.AdSpend) iter.Seq2[*ent.AdSpend, []checked] {
	ids, nameOnly, withID := map[campaignDay]accounts{}, map[campaignDay]accounts{}, map[campaignDay]accounts{}
	for i := range rows {
		r := &rows[i]
		id, name := byID("", r.CampaignID, r.Day), byName("", r.CampaignName, r.Day)
		if r.CampaignID == "" {
			nameOnly[name] = nameOnly[name].with(*r)
			continue
		}
		ids[id] = ids[id].with(*r)
		if r.CampaignName != "" {
			withID[name] = withID[name].with(*r)
		}
	}
	return func(yield func(*ent.AdSpend, []checked) bool) {
		for _, h := range near {
			id, name := byID("", h.CampaignID, h.Day), byName("", h.CampaignName, h.Day)
			same := slices.Concat(ids[id], nameOnly[name])
			if h.CampaignID == "" {
				same = slices.Concat(withID[name], nameOnly[name])
			}
			if len(same) > 0 && !yield(h, same) {
				return
			}
		}
	}
}

func placeOf(h *ent.AdSpend) adspendoverlap.Place {
	return adspendoverlap.Place{Origin: h.Origin, AccountID: h.AccountID}
}

// elsewhereOf are the places other than their own that hold spend of the campaigns of rows on their
// days, by their names: the first maxElsewhere of them. The rows are of origin.
func elsewhereOf(origin adspendorigin.Origin, rows []checked, near []*ent.AdSpend) []Elsewhere {
	places := map[adspendoverlap.Place]map[string]bool{}
	for h, same := range pairs(rows, near) {
		at := placeOf(h)
		for i := range same {
			r := &same[i]
			if at == (adspendoverlap.Place{Origin: origin, AccountID: r.AccountID}) {
				continue
			}
			if places[at] == nil {
				places[at] = map[string]bool{}
			}
			places[at][cmp.Or(r.CampaignName, r.CampaignID)] = true
		}
	}
	out := lo.MapToSlice(places, func(at adspendoverlap.Place, campaigns map[string]bool) Elsewhere {
		named := slices.Sorted(maps.Keys(campaigns))
		told := named[:min(len(named), maxElsewhereCampaigns)]
		return Elsewhere{Origin: at.Origin, AccountID: at.AccountID, Campaigns: told, MoreCampaigns: len(named) - len(told)}
	})
	slices.SortFunc(out, func(a, b Elsewhere) int {
		return strings.Compare(string(a.Origin)+"\x00"+a.AccountID, string(b.Origin)+"\x00"+b.AccountID)
	})
	return out[:min(len(out), maxElsewhere)]
}
