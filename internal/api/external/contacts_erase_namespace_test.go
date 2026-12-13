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
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An anonymous Segment or RudderStack Visitor is erased by its anonymousId once the request names the
// namespace; the tracker's Visitor of the same text is another Visitor and stays (ADR 0236).
func TestExternalContactErasureByAVisitorIDNamesTheNamespaceOfThePlatform(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scoped := env.DB.Scoped(fixtures.AcmeID)
	rudder := int64(fixtures.EventSourceAcmeRudderStackID)
	const sameID = "same-anonymous-id"
	// test writes: the tracker Visitor of the same text as an Event source Visitor is the data the erasure is checked against
	require.NoError(t, testhelper.Module[*visitors.Module](env).Collect(ctx, scoped,
		[]visitors.CollectEventInput{{VisitorID: sameID, Action: "Tracker Viewed"}}))
	// test writes: the Event source Visitor of the same text is the data the erasure is checked against
	require.NoError(t, testhelper.Module[*eventrecording.Module](env).RecordAnonymous(ctx, scoped, eventrecording.AnonymousInput{
		EventSourceID: rudder, VisitorID: sameID, Action: "Platform Viewed"}))
	client := env.ExternalScoped(t, apitokens.ScopeContactsErase)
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
	assert.ElementsMatch(t, []*int64{nil, &rudder}, namespacesLeft(), "Acme has no Segment Event source: nothing found, nothing erased")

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
