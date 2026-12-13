package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/visitor"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An anonymous Segment or RudderStack Visitor is erased by its anonymousId once the request names the
// namespace; the tracker's Visitor of the same text is another Visitor and stays (ADR 0236).
func TestExternalContactErasureByAVisitorIDNamesTheNamespaceOfThePlatform(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scoped := env.DB.Scoped(fixtures.VisitorNamespacesID)
	rudder := int64(fixtures.EventSourceVisitorNamespacesRudderStackID)
	const sameID = fixtures.EventVisitorNamespacesPlatformViewedVisitorID
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VisitorNamespacesID, apitokens.ScopeContactsErase))
	erase := func(in externalapi.ContactErasureInput) error {
		err := client.ContactErasuresCreate(ctx, &in, externalapi.ContactErasuresCreateParams{})
		return err
	}
	namespacesLeft := func() []*int64 {
		rows, err := scoped.Visitor().Query().Where(visitor.VisitorID(sameID)).All(ctx)
		require.NoError(t, err)
		return lo.Map(rows, func(v *ent.Visitor, _ int) *int64 { return v.EventSourceID })
	}

	segment := erase(externalapi.ContactErasureInput{
		VisitorId: externalapi.NewOptString(sameID), VisitorNamespace: externalapi.NewOptVisitorNamespace(externalapi.VisitorNamespaceSegment)})
	testhelper.ExternalRefusal(t, segment, http.StatusNotFound)
	assert.ElementsMatch(t, []*int64{nil, &rudder}, namespacesLeft(), "the Workspace has no Segment Event source: nothing found, nothing erased")

	require.NoError(t, erase(externalapi.ContactErasureInput{
		VisitorId: externalapi.NewOptString(sameID), VisitorNamespace: externalapi.NewOptVisitorNamespace(externalapi.VisitorNamespaceRudderstack)}))
	assert.Equal(t, []*int64{nil}, namespacesLeft(), "only the RudderStack Visitor is erased")
	actions, err := scoped.Event().Query().Select("action").Strings(ctx)
	require.NoError(t, err)
	assert.Contains(t, actions, "Tracker Viewed")
	assert.NotContains(t, actions, "Platform Viewed")

	require.NoError(t, erase(externalapi.ContactErasureInput{VisitorId: externalapi.NewOptString(sameID)}), "the namespace defaults to the tracker's")
	assert.Empty(t, namespacesLeft())
}
