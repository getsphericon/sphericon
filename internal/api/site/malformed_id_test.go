package site_test

import (
	"net/http"
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An id that is no public id of this Instance is refused (a 400 problem) before any handler runs,
// in a path and in a query: of the wrong form, or of the right form and not sealed under the
// Instance's id key (a forged or another Instance's id). The typed client cannot spell one, so
// each call carries a sentinel id whose public form is swapped on the wire.
func TestSiteMalformedIDIsABadRequest(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	for _, bad := range []string{"abc", "99999999999999999999", "1.5", "AAAAAAAAAAAAAAAAAAAAAA"} {
		t.Run(bad, func(t *testing.T) {
			c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.RewriteURL(testhelper.ID(123456789), bad)))

			_, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](123456789)})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest, bad)

			_, err = c.SiteEventsList(ctx, siteapi.SiteEventsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](123456789))})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a malformed contactId query is refused: %s", bad)
		})
	}
}

// An id the EntityID pattern does not admit, though it parses as an int64, is refused the same way:
// zero, a negative, a sign, leading zeros and a nineteenth digit.
func TestSiteEntityIDOutsideItsPatternIsABadRequest(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	for _, bad := range []string{"0", "-1", "+7", "007", "1000000000000000000"} {
		t.Run(bad, func(t *testing.T) {
			c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.RewriteURL(testhelper.ID(123456789), bad)))

			_, err := c.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](123456789)})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest, bad)

			_, err = c.SiteEventsList(ctx, siteapi.SiteEventsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](123456789))})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a contactId query outside the pattern is refused: %s", bad)
		})
	}
}
