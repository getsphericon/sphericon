package testhelper

import (
	"context"
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteContactEdit is the update body of a site API Contact as its form writes it (ADR 0203): the
// Contact as the API reads it, at the revision read, changed by edit. A test changes only the
// fields it is about; an update keeps the subject id and the custom fields, which it cannot write.
func SiteContactEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateContactInput)) *siteapi.SiteUpdateContactInput {
	tb.Helper()
	r, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceId: siteapi.EntityId(workspaceID), ID: siteapi.EntityId(id)})
	if err != nil {
		tb.Fatalf("read contact %d: %v", id, err)
	}
	in := &siteapi.SiteUpdateContactInput{
		Revision: siteapi.NewOptRevision(r.Revision), Email: r.Email, Phone: r.Phone, FirstName: r.FirstName, LastName: r.LastName,
		TimeZone: r.TimeZone, Country: r.Country, Locale: r.Locale, Birthday: r.Birthday, City: r.City,
		Avatar: r.Avatar, Tags: r.Tags,
	}
	edit(in)
	return in
}
