package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteContactsExportShowsTheEventSourceContactSource(t *testing.T) {
	env := testhelper.Setup(t)
	var id int64
	env.Feed(t, func(tx *ent.Client) error {
		c, err := tx.Contact.Create().SetWorkspaceID(fixtures.AcmeID).SetSource(contact.SourceEventSource).SetSubjectID("platform-user").Save(t.Context())
		id = c.ID
		return err
	})

	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteContactsExport(t.Context(), siteapi.SiteContactsExportParams{
		WorkspaceId: fixtures.AcmeID,
		ID:          siteapi.NewOptEntityId(siteapi.EntityId(id)),
	})
	require.NoError(t, err)
	doc := readSiteExport(t, res)

	assert.Equal(t, siteapi.ContactExportSourceEventSource, doc.Contact.Source)
}
