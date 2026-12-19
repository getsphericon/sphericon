package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

func TestAContactCreatedByHandInTheSiteCarriesTheManualSource(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("source-hand@example.com")}, siteapi.SiteContactsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	created, err := env.Unscoped.Contact.Query().Where(contact.Email("source-hand@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, contactsource.Manual, created.Source)
}
