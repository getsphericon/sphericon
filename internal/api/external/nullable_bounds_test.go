package external_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// updateAlice patches Alice at her present revision.
func updateAlice(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client, in *externalapi.UpdateContactInput) error {
	t.Helper()
	revision := env.ContactRevision(t.Context(), t, fixtures.ContactAliceID)
	// test writes: the update is the operation under test: its bounds are asserted
	_, err := c.ContactsUpdate(t.Context(), in, externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactAliceID), IfMatch: testhelper.ETag(revision)})
	return err
}

// A field that may be null keeps the contract's bounds on its value: at the limit it is taken.
func TestExternalContactNamesAndCityAreTakenAtTheirLimit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	name := externalapi.NewOptNilContactName(externalapi.ContactName(strings.Repeat("é", 255)))

	_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("at-limit@example.com"), FirstName: name, LastName: name,
		City: externalapi.NewOptNilContactCity(externalapi.ContactCity(strings.Repeat("c", 255))),
	}, externalapi.ContactsCreateParams{})

	require.NoError(t, err)
}

// A first and a last name take 255 characters, not bytes, and a city as many: one more is refused on
// every write of a Contact.
func TestExternalContactNamesAndCityAreBoundedInLength(t *testing.T) {
	name := externalapi.NewOptNilContactName(externalapi.ContactName(strings.Repeat("é", 256)))
	city := externalapi.NewOptNilContactCity(externalapi.ContactCity(strings.Repeat("c", 256)))
	address := externalapi.NewOptNilEmailAddress("too-long@example.com")
	for label, send := range map[string]func(*testing.T, *testhelper.TestEnv, *externalapi.Client) error{
		"a created name": func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			return createBoundedContact(t, c, &externalapi.CreateContactInput{Email: address, FirstName: name})
		},
		"a created city": func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			return createBoundedContact(t, c, &externalapi.CreateContactInput{Email: address, City: city})
		},
		"an updated name": func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			return updateAlice(t, env, c, &externalapi.UpdateContactInput{LastName: name})
		},
		"an updated city": func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			return updateAlice(t, env, c, &externalapi.UpdateContactInput{City: city})
		},
		"an upserted name": func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			return upsertBoundedContact(t, c, &externalapi.UpsertContactInput{Email: address, FirstName: name})
		},
		"an upserted city": func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			return upsertBoundedContact(t, c, &externalapi.UpsertContactInput{Email: address, City: city})
		},
	} {
		t.Run(label, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			before := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)

			err := send(t, env, c)

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			stored := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
			assert.Equal(t, before.LastName, stored.LastName)
			assert.Equal(t, before.City, stored.City)
			created := env.Unscoped.Contact.Query().Where(contact.Email("too-long@example.com")).ExistX(t.Context())
			assert.False(t, created)
		})
	}
}

func createBoundedContact(t *testing.T, c *externalapi.Client, in *externalapi.CreateContactInput) error {
	t.Helper()
	// test writes: the create is the operation under test: its bounds are asserted
	_, err := c.ContactsCreate(t.Context(), in, externalapi.ContactsCreateParams{})
	return err
}

func upsertBoundedContact(t *testing.T, c *externalapi.Client, item *externalapi.UpsertContactInput) error {
	t.Helper()
	// test writes: the batch upsert is the operation under test: its bounds are asserted
	_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{*item}}, externalapi.ContactsBatchUpsertParams{})
	return err
}

// An Event's clientEventId, which may be null, keeps its bounds: an empty one or one past 255
// characters is refused as input.
func TestExternalClientEventIDIsBoundedInLength(t *testing.T) {
	for name, tc := range map[string]struct {
		id       string
		answered func(*testing.T, error)
	}{
		"empty":        {"", refusedEvent},
		"too long":     {strings.Repeat("e", 256), refusedEvent},
		"at the limit": {strings.Repeat("e", 255), acceptedEvent},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
			event := externalapi.EventInput{SubjectID: externalapi.NewOptNilString("crm-1"), Action: "order.viewed", ClientEventID: externalapi.NewOptNilClientEventID(externalapi.ClientEventID(tc.id))}

			err := recordOrders(t, c, event)

			tc.answered(t, err)
		})
	}
}
