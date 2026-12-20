package testhelper

import (
	"context"
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteContactEdit is the update body of a site API Contact as its form writes it (ADR 0203): the
// Contact as the API reads it, changed by edit. The update takes the read whole and ignores what it
// cannot write, the revision among it (ADR 0205, ADR 0206); a test changes only the fields it is about.
func SiteContactEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateContactInput)) *siteapi.SiteUpdateContactInput {
	tb.Helper()
	r, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceId: EID[siteapi.EntityId](workspaceID), ContactId: EID[siteapi.EntityId](id)})
	if err != nil {
		tb.Fatalf("read contact %d: %v", id, err)
	}
	in := Resend[siteapi.SiteUpdateContactInput](tb, r)
	edit(&in)
	return &in
}
