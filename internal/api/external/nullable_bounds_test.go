package external_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A field that may be null keeps the contract's bounds on its value: a city past 255 characters is
// refused as input on every write of a Contact, at the limit it is taken.
func TestExternalContactCityIsBoundedInLength(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	tooLong := externalapi.ContactCity(strings.Repeat("c", 256))

	_, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("city-limit@example.com"),
		City:  externalapi.NewOptNilContactCity(externalapi.ContactCity(strings.Repeat("c", 255))),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err, "at the limit")

	_, err = c.ContactsCreate(ctx, &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("city-too-long@example.com"),
		City:  externalapi.NewOptNilContactCity(tooLong),
	}, externalapi.ContactsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "create")

	_, err = c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{

		City: externalapi.NewOptNilContactCity(tooLong),
	}, externalapi.ContactsUpdateParams{ContactId: entityIDString(fixtures.ContactAliceID), IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(entityIDString(fixtures.ContactAliceID))))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "update")

	_, err = c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		Email: externalapi.NewOptNilEmailAddress("city-batch@example.com"),
		City:  externalapi.NewOptNilContactCity(tooLong),
	}}}, externalapi.ContactsBatchUpsertParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "batch upsert")
}

// An Event's clientEventId, which may be null, keeps its bounds: an empty one or one past 255
// characters is refused as input.
func TestExternalClientEventIDIsBoundedInLength(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	event := func(id string) externalapi.EventInput {
		return externalapi.EventInput{SubjectId: "crm-1", Action: "order.viewed", ClientEventId: externalapi.NewOptNilClientEventId(externalapi.ClientEventId(id))}
	}

	for name, id := range map[string]string{"empty": "", "too long": strings.Repeat("e", 256)} {
		// test writes: recording the Event is the operation under test: its client event id bound is asserted
		err := testhelper.RecordEvents(ctx, c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{event(id)}})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest, name)
	}
	// test writes: recording the Event is the operation under test: its client event id bound is asserted
	require.NoError(t, testhelper.RecordEvents(ctx, c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{event(strings.Repeat("e", 255))}}), "at the limit")
}
