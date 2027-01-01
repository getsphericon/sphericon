package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An anonymous Segment or RudderStack Visitor is erased by its anonymousId once the request names the
// namespace; the tracker's Visitor of the same text is another Visitor and stays (ADR 0236). The
// namespace defaults to the tracker's.
func TestExternalContactErasureByAVisitorIDNamesTheNamespaceOfThePlatform(t *testing.T) {
	rudder := int64(fixtures.EventSourceVisitorNamespacesRudderStackID)
	const sameID = fixtures.EventVisitorNamespacesPlatformViewedVisitorID
	for name, tc := range map[string]struct {
		namespace externalapi.OptString
		left      []*int64
		actions   []string
	}{
		"a platform with no Event source erases nothing": {
			externalapi.NewOptString("segment"), []*int64{nil, &rudder}, []string{"Platform Viewed", "Tracker Viewed"},
		},
		"the platform's Visitor alone is erased": {
			externalapi.NewOptString("rudderstack"), []*int64{nil}, []string{"Tracker Viewed"},
		},
		"without a namespace the tracker's Visitor is erased": {
			externalapi.OptString{}, []*int64{&rudder}, []string{"Platform Viewed"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			scope := scoped.New(env.DB, fixtures.VisitorNamespacesID)
			client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VisitorNamespacesID, apitokens.ScopeContactsErase))

			err := client.VisitorsDelete(t.Context(), externalapi.VisitorsDeleteParams{VisitorID: sameID, VisitorNamespace: tc.namespace})

			require.NoError(t, err)
			rows, err := scope.Visitor().Query().Where(visitor.VisitorID(sameID)).All(t.Context())
			require.NoError(t, err)
			left := lo.Map(rows, func(v *ent.Visitor, _ int) *int64 { return v.EventSourceID })
			assert.ElementsMatch(t, tc.left, left)
			actions, err := scope.Event().Query().Where(event.ActionIn("Platform Viewed", "Tracker Viewed")).Order(event.ByAction()).Select(event.FieldAction).Strings(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tc.actions, actions)
		})
	}
}
