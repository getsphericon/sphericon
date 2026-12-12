package external_test

import (
	"testing"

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
