package external_test

import (
	"net/http"
	"testing"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// outsideEntityID are strings the EntityID schema (`^[1-9][0-9]{0,17}$`) does not admit although
// they parse as an int64: zero, a negative, a sign or leading zeros, and a nineteenth digit.
var outsideEntityID = []string{"0", "-1", "+7", "007", "1000000000000000000"}

// An id outside the EntityID pattern is refused with a 400 problem before a handler runs: in a
// path, in a query and in a request body. The typed client cannot spell one, so each call carries a
// sentinel that is swapped on the wire.
func TestExternalEntityIDOutsideItsPatternIsABadRequest(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bearer := env.ScopedBearer(t, apitokens.Scopes...)
	for _, bad := range outsideEntityID {
		t.Run("path/"+bad, func(t *testing.T) {
			c := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(testhelper.RewriteURL(testhelper.ID(123456789), bad)))
			_, err := c.ContactsGet(ctx, externalapi.ContactsGetParams{ContactID: entityIDString(123456789)})
			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		})
		t.Run("query/"+bad, func(t *testing.T) {
			c := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(testhelper.RewriteURL(testhelper.ID(123456789), bad)))
			_, err := c.SkippedEntriesList(ctx, externalapi.SkippedEntriesListParams{
				AutomationID: entityIDString(1),
				ContactID:    externalapi.NewOptEntityID(entityIDString(123456789)),
			})
			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		})
		t.Run("body/"+bad, func(t *testing.T) {
			c := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) { body["segmentId"] = bad })))
			_, err := c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(1)},
				externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(1)), BroadcastID: entityIDString(1)})
			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		})
	}
}
