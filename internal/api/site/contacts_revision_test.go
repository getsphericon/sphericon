package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Contact form loaded before an Automation's Tag step added a Tag: the revision it was read at is not
// compared with the one the step moved, so it is written, and the Tags it sends, which lack the one the
// step applied, are the Contact's (ADR 0205: the last write wins). The fixture Contact is at revision 2
// with the step's Tag from-automation.
func TestSiteContactsUpdateOfAStaleFormWinsAndDropsTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.StagedID), ContactID: eid(fixtures.ContactStagedTaggedID)}
	form := fakeContactForm(gofakeit.New(1))
	form.Tags = []string{fixtures.TagStagedNewsletterName, fixtures.TagStagedVipName}
	form.Revision = jx.Raw(`1`)

	contact, err := owner.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.FirstName, contact.FirstName)
	assert.Equal(t, form.Tags, contact.Tags)
}
