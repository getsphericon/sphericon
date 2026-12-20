package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/tag"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Contact form loaded before an Automation's Tag step added a Tag: its Save is not compared with
// the revision the step moved, so it is written, and the Tags it sends, which lack the one the step
// applied, are the Contact's (ADR 0205: the last write wins). The step applies the Tag with
// ApplyTagIn, which ApplyTag runs in a transaction of its own.
func TestSiteContactSaveAfterATagWasAppliedWinsAndDropsTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteContactsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: idStr(fixtures.ContactAliceID)}
	// The form is read before the step, and sends the Tags it shows, which lack the one the step applies.
	form := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactAliceID, func(in *siteapi.SiteUpdateContactInput) {
		in.FirstName = "Renamed"
	})
	// test writes: the tag applied by an automation is the concurrent change the stale Contact save must win over
	_, err := testhelper.Module[*contacts.Module](env).ApplyTag(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.ContactAliceID, "from-automation")
	require.NoError(t, err)

	_, err = c.SiteContactsUpdate(ctx, form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	assert.Equal(t, "Renamed", *stored.FirstName)
	names := env.Unscoped.Contact.QueryTags(stored).Select(tag.FieldName).StringsX(ctx)
	assert.NotContains(t, names, "from-automation")
}
