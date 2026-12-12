package site_test

import (
	"testing"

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
