package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Contact form loaded before an Automation's Tag step added a Tag: the revision it was read at is not
// compared with the one the step moved, so it is written, and the Tags it sends, which lack the one the
// step applied, are the Contact's (ADR 0205: the last write wins). The step applies the Tag with
// ApplyTagIn, which ApplyTag runs in a transaction of its own.
func TestSiteContactsUpdateOfAStaleFormWinsAndDropsTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}
	form := fakeContactForm(gofakeit.New(1))
	form.Tags = []string{fixtures.TagNewsletterName, fixtures.TagVipName}
	form.Revision = jx.Raw(`1`)
	// test writes: the tag applied by an automation is the concurrent change the stale Contact save must win over
	_, err := testhelper.Module[*contacts.Module](env).ApplyTag(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.ContactAliceID, "from-automation")
	require.NoError(t, err)

	contact, err := john.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.FirstName, contact.FirstName)
	assert.Equal(t, form.Tags, contact.Tags)
}
