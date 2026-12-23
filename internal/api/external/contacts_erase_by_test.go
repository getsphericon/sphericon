package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An address names the Contact that holds it; what its Erasure leaves is the use case's.
func TestExternalContactsEraseByEmailErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := initechClient(t, env, "contacts:erase").PrivacyErasuresCreate(ctx, &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(fixtures.ContactErasableEmail)}, externalapi.PrivacyErasuresCreateParams{})
	require.NoError(t, err)

	gone, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}

// The scope is needed, and an address nothing holds, or only another Workspace, succeeds.
func TestExternalPrivacyErasureNeedsTheScopeAndNoKnownAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := initechClient(t, env, "contacts:erase")

	err := c.PrivacyErasuresCreate(ctx, &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress("nobody@initech.test")}, externalapi.PrivacyErasuresCreateParams{})
	require.NoError(t, err)

	err = initechClient(t, env, "contacts:write").PrivacyErasuresCreate(ctx, &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(fixtures.ContactErasableEmail)}, externalapi.PrivacyErasuresCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	err = env.ExternalScoped(t, apitokens.ScopeContactsErase).PrivacyErasuresCreate(ctx, &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(fixtures.ContactErasableEmail)}, externalapi.PrivacyErasuresCreateParams{})
	require.NoError(t, err)
	assert.True(t, env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).ExistX(ctx), "another Workspace's Contact stays")
}

// A visitor bound to a Contact erases that Contact, by the same rules as by id.
func TestExternalContactsEraseByVisitorOfAContactErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := initechClient(t, env, "contacts:erase").VisitorsDelete(ctx, externalapi.VisitorsDeleteParams{VisitorID: "vis-erasable-laptop"})
	require.NoError(t, err)
	gone, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}

// The id in the body names the Contact like the id in a path did.
func TestExternalContactErasuresByIDErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := initechClient(t, env, "contacts:erase").ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactErasableID)})
	require.NoError(t, err)
	gone, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}
