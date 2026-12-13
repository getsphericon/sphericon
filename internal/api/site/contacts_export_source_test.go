package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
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
	// SqExportSource's Contact holds both Visitors of this anonymousId and an Event on each (fixtures).
	const sameID = "same-anonymous-id"

	res, err := env.SiteActor(t, fixtures.SqOwnerEmail).SiteContactsExport(t.Context(), siteapi.SiteContactsExportParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqExportSourceID),
		ID:          siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.ContactSqExportSourceSubjectID))})
	require.NoError(t, err)
	doc := readSiteExport(t, res)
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
