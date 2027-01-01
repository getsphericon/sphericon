package site_test

import (
	"context"
	"net/http"
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An id outside the EntityID pattern of the site contract is refused with a 400 problem before a handler runs, in a path
// and in a query: no number at all, and what parses as an int64 but is zero, negative, led by zeros or nineteen digits
// long. The typed client cannot spell one, so each call carries a sentinel that is swapped on the wire.
func TestSiteEntityIDOutsideItsPatternIsABadRequest(t *testing.T) {
	const sentinel = 123456789
	for place, send := range map[string]func(ctx context.Context, john *siteapi.Client) error{
		"path": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(sentinel)})
			return err
		},
		"query": func(ctx context.Context, john *siteapi.Client) error {
			params := siteapi.SiteEventsListParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: siteapi.NewOptEntityID(eid(sentinel))}
			_, err := john.SiteEventsList(ctx, params)
			return err
		},
	} {
		for _, bad := range []string{"abc", "0", "-1", "007", "1000000000000000000"} {
			t.Run(place+"/"+bad, func(t *testing.T) {
				env := testhelper.Setup(t)
				john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.RewriteURL(testhelper.ID(sentinel), bad)))

				err := send(t.Context(), john)

				testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			})
		}
	}
}
