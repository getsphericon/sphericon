package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalContactsExportShowsTheEventSourceContactSource(t *testing.T) {
	env := testhelper.Setup(t)
	var id int64
	env.Feed(t, func(tx *ent.Client) error {
		c, err := tx.Contact.Create().SetWorkspaceID(fixtures.AcmeID).SetSource(contact.SourceEventSource).SetSubjectID("platform-user").Save(t.Context())
		id = c.ID
		return err
	})

	res, err := env.ExternalScoped(t, apitokens.ScopeContactsExport).ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{
		ID: externalapi.NewOptEntityId(entityIDString(id)),
	}, externalapi.ContactExportsCreateParams{})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)

	assert.Equal(t, externalapi.ContactExportSourceEventSource, doc.Contact.Source)
}
