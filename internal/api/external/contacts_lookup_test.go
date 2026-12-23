package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Each alias key finds the Contact, the address and the number however they are written.
func TestExternalContactLookupFindsAContactByEachAliasKey(t *testing.T) {
	cases := []struct {
		name  string
		input externalapi.LookupContactInput
		want  int64
	}{
		{"email in another letter case", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyEmail, Value: "Texter@EXAMPLE.com"}, fixtures.ContactTexterID},
		{"phone with punctuation", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyPhone, Value: "+1 (415) 555-0810"}, fixtures.ContactTexterID},
		{"subject id", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeySubjectID, Value: "user:export-subject"}, fixtures.ContactExportSubjectID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			got, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).ContactLookupsCreate(t.Context(), &tc.input)
			require.NoError(t, err)
			assert.Equal(t, entityIDString(tc.want), got.Contact.Value.ID)
		})
	}
}

// A key the Workspace holds no Contact with, one another Workspace's Contact holds among them,
// answers no Contact.
func TestExternalContactLookupAnswersNullForAKeyTheWorkspaceDoesNotHold(t *testing.T) {
	cases := []struct {
		name  string
		input externalapi.LookupContactInput
	}{
		{"unknown address", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyEmail, Value: "nobody@example.com"}},
		{"another Workspace's address", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyEmail, Value: fixtures.ContactErasableEmail}},
		{"another Workspace's number", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyPhone, Value: fixtures.ContactErasablePhone}},
		{"another Workspace's subject id", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeySubjectID, Value: "user-erin-300"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			got, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).ContactLookupsCreate(t.Context(), &tc.input)
			require.NoError(t, err)
			assert.True(t, got.Contact.Null)
		})
	}
}

func TestExternalContactLookupRefusesAValueItCannotLookUp(t *testing.T) {
	cases := []struct {
		name  string
		input externalapi.LookupContactInput
		want  []string
	}{
		{"a blank value", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeySubjectID, Value: "  "}, []string{"/value"}},
		{"a phone that is no number", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyPhone, Value: "call me maybe"}, []string{"/value"}},
		{"a phone without its country code", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyPhone, Value: "415 555 0810"}, []string{"/value"}},
		{"an email that is no address", externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyEmail, Value: "not an address"}, []string{"/value"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)

			_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).ContactLookupsCreate(t.Context(), &tc.input)
			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			pointers := lo.Map(problem.Errors, func(e externalapi.FieldProblem, _ int) string { return e.Pointer })
			assert.Equal(t, tc.want, pointers)
		})
	}
}

// A lookup has no country to set, so its refusal asks for the country code alone.
func TestExternalContactLookupAsksForThePhonesCountryCode(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).ContactLookupsCreate(t.Context(),
		&externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyPhone, Value: "415 555 0810"})
	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	details := lo.Map(problem.Errors, func(e externalapi.FieldProblem, _ int) string { return e.Detail })
	assert.Equal(t, []string{"phone is not a phone number, enter it like +1 415 555 0100"}, details)
}

func TestExternalContactLookupNeedsContactsRead(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactLookupsCreate(t.Context(),
		&externalapi.LookupContactInput{Key: externalapi.ContactAliasKeyEmail, Value: fixtures.ContactTexterEmail})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
