// Package adcampaign tells which campaign a row of ad spend, a visit or a lead is of (ADR 0427).
package adcampaign

import "github.com/samber/lo"

// Campaign tells one campaign from the others in a report: by its id, or by its exact name where no one
// id goes by that name. One of the two is set.
type Campaign struct{ ID, Name string }

// Names are what a row of ad spend, or a visit, calls its campaign: an id, a name or both.
type Names struct {
	ID   string `sql:"campaign_id"`
	Name string `sql:"campaign_name"`
}

// Campaigns are the campaigns some rows name. A name given alone is the campaign of the one id given
// with the same name, and a campaign of its own when none or several are.
type Campaigns struct {
	ids       map[string]bool
	idsOfName map[string][]string
	alone     map[string]bool
}

// CampaignsOf are the campaigns the rows name.
func CampaignsOf(rows []Names) Campaigns {
	c := Campaigns{ids: map[string]bool{}, idsOfName: map[string][]string{}, alone: map[string]bool{}}
	for _, r := range rows {
		switch {
		case r.ID == "":
			c.alone[r.Name] = true
		case r.Name == "":
			c.ids[r.ID] = true
		default:
			c.ids[r.ID] = true
			c.idsOfName[r.Name] = lo.Uniq(append(c.idsOfName[r.Name], r.ID))
		}
	}
	return c
}

// Of is the campaign of one of the rows c is of.
func (c Campaigns) Of(row Names) Campaign {
	if row.ID != "" {
		return Campaign{ID: row.ID}
	}
	if ids := c.idsOfName[row.Name]; len(ids) == 1 {
		return Campaign{ID: ids[0]}
	}
	return Campaign{Name: row.Name}
}

// Fitting are the campaigns that somebody else, such as the address of a visit, may mean by named (ADR 0427): the
// one of its id. A name given alone is an id given as the name, or else each campaign of the exact name. The name
// beside an id that c does not know is only that of a campaign that has no id: any other has another id.
func (c Campaigns) Fitting(named Names) []Campaign {
	if c.ids[named.ID] {
		return []Campaign{{ID: named.ID}}
	}
	ids := c.idsOfName[named.Name]
	withoutID := []Campaign{}
	if c.alone[named.Name] && len(ids) != 1 {
		withoutID = append(withoutID, Campaign{Name: named.Name})
	}
	switch {
	case named.ID != "":
		return withoutID
	case c.ids[named.Name]:
		return []Campaign{{ID: named.Name}}
	}
	return append(lo.Map(ids, func(id string, _ int) Campaign { return Campaign{ID: id} }), withoutID...)
}
