package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalContactsExportShowsTheEventSourceContactSource(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GothamID, apitokens.ScopeContactsExport)).ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactGothamEventSourceID)),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)

	assert.Equal(t, externalapi.ContactExportSourceEventSource, doc.Contact.Source)
}

// An Event source's anonymousId is a Visitor apart from the tracker's of the same text, and the export
// names the namespace of each in its own words (ADR 0236), never the Event source's id.
func TestExternalContactsExportNamesTheNamespaceOfEachVisitorAndOfItsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	// SqExportSource's Contact holds both Visitors of this anonymousId and an Event on each (fixtures).
	const sameID = "same-anonymous-id"

	res, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SqExportSourceID, apitokens.ScopeContactsExport)).ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactSqExportSourceSubjectID))}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)
	ofSameID := lo.Filter(doc.Visitors, func(v externalapi.ContactExportVisitor, _ int) bool { return v.VisitorId == sameID })
	namespaces := lo.Map(ofSameID, func(v externalapi.ContactExportVisitor, _ int) string { return string(v.Namespace) })
	assert.ElementsMatch(t, []string{"tracker", "rudderstack"}, namespaces)
	ofTheTest := lo.Filter(doc.Events, func(e externalapi.ContactExportEvent, _ int) bool {
		return e.Action == "Tracker Viewed" || e.Action == "Platform Viewed"
	})
	byAction := lo.SliceToMap(ofTheTest, func(e externalapi.ContactExportEvent) (string, string) {
		return e.Action, string(e.VisitorNamespace.Value)
	})
	assert.Equal(t, map[string]string{"Tracker Viewed": "tracker", "Platform Viewed": "rudderstack"}, byAction)
}
