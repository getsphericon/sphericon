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

func TestSiteContactsExportShowsTheEventSourceCreatedVia(t *testing.T) {
	env := testhelper.Setup(t)
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteContactDataExportsCreateParams{WorkspaceID: eid(fixtures.GothamID), ContactID: eid(fixtures.ContactGothamEventSourceID)}

	res, err := gus.SiteContactDataExportsCreate(t.Context(), params)

	require.NoError(t, err)
	doc := readSiteExport(t, res)

	assert.Equal(t, siteapi.ContactCreatedViaEventSource, doc.Contact.CreatedVia)
}

// An Event source's anonymousId is a Visitor apart from the tracker's of the same text, and the export
// names the namespace of each in its own words (ADR 0236), never the Event source's id.
func TestSiteContactsExportNamesTheNamespaceOfEachVisitorAndOfItsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	// SqExportSource's Contact holds both Visitors of this anonymousId and an Event on each (fixtures).
	const sameID = "same-anonymous-id"
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteContactDataExportsCreateParams{WorkspaceID: eid(fixtures.SqExportSourceID), ContactID: eid(fixtures.ContactSqExportSourceSubjectID)}

	res, err := owner.SiteContactDataExportsCreate(t.Context(), params)

	require.NoError(t, err)
	doc := readSiteExport(t, res)
	ofSameID := lo.Filter(doc.Visitors, func(v siteapi.ContactExportVisitor, _ int) bool { return v.VisitorID == sameID })
	namespaces := lo.Map(ofSameID, func(v siteapi.ContactExportVisitor, _ int) string { return v.Namespace })
	assert.ElementsMatch(t, []string{"tracker", "rudderstack"}, namespaces)
	ofTheTest := lo.Filter(doc.Events, func(e siteapi.ContactExportEvent, _ int) bool {
		return e.Action == "Tracker Viewed" || e.Action == "Platform Viewed"
	})
	byAction := lo.SliceToMap(ofTheTest, func(e siteapi.ContactExportEvent) (string, string) {
		return e.Action, e.VisitorNamespace.Value
	})
	assert.Equal(t, map[string]string{"Tracker Viewed": "tracker", "Platform Viewed": "rudderstack"}, byAction)
}
