package problem

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

func usedBy(users []liveuse.User) []siteapi.UsedBy {
	var usedBy []siteapi.UsedBy
	for _, u := range users {
		by := siteapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: convert.ID[siteapi.EntityID](u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = siteapi.NewOptInt32(narrow.Int32(u.Count))
		}
		usedBy = append(usedBy, by)
	}
	return usedBy
}

// ReviewRefusal is the refusal as a Broadcast review lists it (ADR 0272).
func ReviewRefusal(err error) siteapi.ReviewRefusal {
	f, _ := response.Refusal(err)
	out := siteapi.ReviewRefusal{Code: mapper.Code(f.Code), Message: *f.Detail}
	if len(f.Fields) > 0 {
		out.Field = siteapi.NewOptString(f.Fields[0].Path.Pointer())
	}
	return out
}
