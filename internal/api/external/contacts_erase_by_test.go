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

	_, err := initechClient(t, env, "contacts:erase").ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
		Email: externalapi.NewOptEmailAddress(fixtures.ContactErasableEmail),
	}, externalapi.ContactErasuresCreateParams{})
	require.NoError(t, err)

	gone, err := env.DB.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}

func TestExternalContactsEraseByNeedsExactlyOneKnownIdentifier(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := initechClient(t, env, "contacts:erase")

	_, err := c.ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{}, externalapi.ContactErasuresCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
		Email:     externalapi.NewOptEmailAddress(fixtures.ContactErasableEmail),
		VisitorId: externalapi.NewOptString("vis-anonymous-301"),
	}, externalapi.ContactErasuresCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
		Email: externalapi.NewOptEmailAddress("nobody@initech.test"),
	}, externalapi.ContactErasuresCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = initechClient(t, env, "contacts:write").ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
		Email: externalapi.NewOptEmailAddress(fixtures.ContactErasableEmail),
	}, externalapi.ContactErasuresCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	_, err = env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
		Email: externalapi.NewOptEmailAddress(fixtures.ContactErasableEmail),
	}, externalapi.ContactErasuresCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// A visitor bound to a Contact erases that Contact, by the same rules as by id.
func TestExternalContactsEraseByVisitorOfAContactErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := initechClient(t, env, "contacts:erase").ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
		VisitorId: externalapi.NewOptString("vis-erasable-laptop"),
	}, externalapi.ContactErasuresCreateParams{})
	require.NoError(t, err)
	gone, err := env.DB.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}

// The id in the body names the Contact like the id in a path did.
func TestExternalContactErasuresByIDErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := initechClient(t, env, "contacts:erase").ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
		ID: externalapi.NewOptEntityId(entityIDString(fixtures.ContactErasableID)),
	}, externalapi.ContactErasuresCreateParams{})
	require.NoError(t, err)
	gone, err := env.DB.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}
