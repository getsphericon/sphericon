package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteContactsExportShowsTheEventSourceContactSource(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.SiteActor(t, fixtures.GothamOwnerGusEmail).SiteContactsExport(t.Context(), siteapi.SiteContactsExportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GothamID),
		ID:          siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.ContactGothamEventSourceID)),
	})
	require.NoError(t, err)
	doc := readSiteExport(t, res)

	assert.Equal(t, siteapi.ContactExportSourceEventSource, doc.Contact.Source)
}

// An Event source's anonymousId is a Visitor apart from the tracker's of the same text, and the export
// names the namespace of each in its own words (ADR 0236), never the Event source's id.
func TestSiteContactsExportNamesTheNamespaceOfEachVisitorAndOfItsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	scoped := env.DB.Scoped(fixtures.AcmeID)
	rudder := int64(fixtures.EventSourceAcmeRudderStackID)
	const sameID = "same-anonymous-id"
	shop := testhelper.Module[*visitors.Module](env)
	for _, ref := range []visitors.Ref{{VisitorID: sameID}, {EventSourceID: &rudder, VisitorID: sameID}} {
		_, err := shop.BindIn(t.Context(), scoped, visitors.BindInput{Visitor: ref, ContactID: fixtures.ContactExportSubjectID})
		require.NoError(t, err)
	}
	require.NoError(t, shop.Collect(t.Context(), scoped, []visitors.CollectEventInput{{VisitorID: sameID, Action: "Tracker Viewed"}}))
	require.NoError(t, testhelper.Module[*eventrecording.Module](env).RecordAnonymous(t.Context(), scoped, eventrecording.AnonymousInput{
		EventSourceID: rudder, VisitorID: sameID, Action: "Platform Viewed"}))

	doc := func() siteapi.ContactExportDocument {
		res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteContactsExport(t.Context(), siteapi.SiteContactsExportParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
			ID:          siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.ContactExportSubjectID))})
		require.NoError(t, err)
		return readSiteExport(t, res)
	}()
	ofSameID := lo.Filter(doc.Visitors, func(v siteapi.ContactExportVisitor, _ int) bool { return v.VisitorId == sameID })
	namespaces := lo.Map(ofSameID, func(v siteapi.ContactExportVisitor, _ int) string { return string(v.Namespace) })
	assert.ElementsMatch(t, []string{"tracker", "rudderstack"}, namespaces)
	ofTheTest := lo.Filter(doc.Events, func(e siteapi.ContactExportEvent, _ int) bool {
		return e.Action == "Tracker Viewed" || e.Action == "Platform Viewed"
	})
	byAction := lo.SliceToMap(ofTheTest, func(e siteapi.ContactExportEvent) (string, string) {
		return e.Action, string(e.VisitorNamespace.Value)
	})
	assert.Equal(t, map[string]string{"Tracker Viewed": "tracker", "Platform Viewed": "rudderstack"}, byAction)
}
