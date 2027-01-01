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

	err := initechClient(t, env, "contacts:erase").PrivacyErasuresCreate(ctx, &externalapi.PrivacyErasureInput{Address: fixtures.ContactErasableEmail}, externalapi.PrivacyErasuresCreateParams{})
	require.NoError(t, err)

	gone, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, gone)
}

// The scope is needed, and an address nothing holds, or only another Workspace, succeeds.
func TestExternalPrivacyErasureNeedsTheScopeAndNoKnownAddress(t *testing.T) {
	for name, tc := range map[string]struct {
		client   func(*testing.T, *testhelper.TestEnv) *externalapi.Client
		address  string
		answered func(*testing.T, error)
	}{
		"an address nothing holds succeeds": {
			func(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
				t.Helper()
				return initechClient(t, env, "contacts:erase")
			}, "nobody@initech.test", acceptedEvent,
		},
		"a token without the erase scope is refused": {
			func(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
				t.Helper()
				return initechClient(t, env, "contacts:write")
			}, fixtures.ContactErasableEmail, forbidden,
		},
		"another Workspace's token succeeds and the Contact stays": {
			func(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
				t.Helper()
				return env.ExternalScoped(t, apitokens.ScopeContactsErase)
			}, fixtures.ContactErasableEmail, acceptedEvent,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := tc.client(t, env)

			err := c.PrivacyErasuresCreate(t.Context(), &externalapi.PrivacyErasureInput{Address: tc.address}, externalapi.PrivacyErasuresCreateParams{})

			tc.answered(t, err)
			kept := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactErasableID)).ExistX(t.Context())
			assert.True(t, kept)
		})
	}
}

// forbidden requires the refusal of a token without the scope.
func forbidden(t *testing.T, err error) {
	t.Helper()
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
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
