package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// ADR 0075: a phone is stored in E.164 whatever format a door is given it in; a number without a
// country code is read with the Contact's country.
func TestExternalContactsCreateStoresThePhoneInE164(t *testing.T) {
	cases := []struct {
		name, phone string
		country     externalapi.OptNilCountryCode
		want        string
	}{
		{"international with punctuation", "+1 (415) 555-0100", externalapi.OptNilCountryCode{}, "+14155550100"},
		{"the 00 international prefix", "0049 30 1234567", externalapi.OptNilCountryCode{}, "+49301234567"},
		{"local, read with the country", "030 1234567", externalapi.NewOptNilCountryCode("DE"), "+49301234567"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			got, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
				Phone:   externalapi.NewOptNilString(tc.phone),
				Country: tc.country,
			}, externalapi.ContactsCreateParams{})
			require.NoError(t, err)
			assert.Equal(t, tc.want, got.Response.Phone.Value)
		})
	}
}

func TestExternalContactsUpdateReadsALocalPhoneWithTheStoredCountry(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	id := entityIDString(fixtures.ContactLiamID) // stored with the country US

	got, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{Phone: externalapi.NewOptNilString("(415) 555-0101")},
		externalapi.ContactsUpdateParams{ContactID: id, IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err)
	assert.Equal(t, "+14155550101", got.Response.Phone.Value)
}

func TestExternalContactsUpdateReadsALocalPhoneWithTheCountryItSets(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	got, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		Phone:   externalapi.NewOptNilString("8 999 123-45-67"),
		Country: externalapi.NewOptNilCountryCode("RU"),
	}, externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactAliceID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(entityIDString(fixtures.ContactAliceID))))})
	require.NoError(t, err)
	assert.Equal(t, "+79991234567", got.Response.Phone.Value)
}

// unusablePhones are texts that are no phone number a Contact can store.
var unusablePhones = []struct{ name, phone string }{
	{"not a number", "call me maybe"},
	{"local, and the Contact has no country", "415 555 0100"},
	{"with an extension", "+1 415 555 0100 ext. 12"},
}

func TestExternalContactsCreateRefusesAPhoneThatIsNoNumber(t *testing.T) {
	for _, tc := range unusablePhones {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
				Email: externalapi.NewOptNilEmailAddress("bad.phone@example.com"),
				Phone: externalapi.NewOptNilString(tc.phone),
			}, externalapi.ContactsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/phone")
			stored, err := env.Unscoped.Contact.Query().Where(contact.Email("bad.phone@example.com")).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, stored)
		})
	}
}

func TestExternalContactsUpdateRefusesAPhoneThatIsNoNumber(t *testing.T) {
	for _, tc := range unusablePhones {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			before := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)

			_, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{Phone: externalapi.NewOptNilString(tc.phone)},
				externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactAliceID), IfMatch: testhelper.ETag(before.Revision)})

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			stored := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
			assert.Equal(t, before.Phone, stored.Phone)
		})
	}
}

// An import reports the row whose phone is no number and still writes the others.
func TestExternalContactsBatchUpsertReportsARowWithABadPhone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	got, err := c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress("good.row@example.com"), Phone: externalapi.NewOptNilString("+1 415 555 0102")},
		{Email: externalapi.NewOptNilEmailAddress("bad.row@example.com"), Phone: externalapi.NewOptNilString("555-0103")},
		{Email: externalapi.NewOptNilEmailAddress("local.row@example.com"), Phone: externalapi.NewOptNilString("020 7946 0958"),
			Country: externalapi.NewOptNilCountryCode("GB")},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	indexes := lo.Map(got.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2}, indexes)

	assert.Equal(t, externalapi.ContactBatchStatusCreated, got.Results[0].Status)
	assert.Equal(t, externalapi.ContactBatchStatusFailed, got.Results[1].Status)
	assert.Contains(t, got.Results[1].Error.Value.Detail.Or(""), "phone")
	assert.Equal(t, externalapi.ContactBatchStatusCreated, got.Results[2].Status)

	good, err := env.Unscoped.Contact.Get(ctx, testhelper.Key(got.Results[0].ContactID.Value))
	require.NoError(t, err)
	assert.Equal(t, "+14155550102", lo.FromPtr(good.Phone))
	local, err := env.Unscoped.Contact.Get(ctx, testhelper.Key(got.Results[2].ContactID.Value))
	require.NoError(t, err)
	assert.Equal(t, "+442079460958", lo.FromPtr(local.Phone))
}

// One number in two formats is one Contact: the upsert resolves the stored E.164 phone.
func TestExternalContactsBatchUpsertResolvesAPhoneInAnotherFormat(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	// ContactTexter's phone, +14155550810, written as a US local number.
	got, err := c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		Phone:   externalapi.NewOptNilString("(415) 555-0810"),
		Country: externalapi.NewOptNilCountryCode("US"),
	}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.ContactBatchStatusUpdated, got.Results[0].Status)
	assert.Equal(t, entityIDString(fixtures.ContactTexterID), got.Results[0].ContactID.Value)
}
