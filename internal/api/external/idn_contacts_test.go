package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// One address typed with a Unicode domain and with its ASCII form is one Contact (ADR 0244).
func TestExternalAContactOnAnInternationalizedDomainIsStoredInItsASCIIForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("Anna@bücher.de")}, externalapi.ContactsCreateParams{})

	require.NoError(t, err)
	emails := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.EmailContains("anna@")).Select(contact.FieldEmail).StringsX(t.Context())
	assert.Equal(t, []string{"anna@xn--bcher-kva.de"}, emails)
}

// PeopleDesk holds anna@xn--bcher-kva.de: the Unicode form names that Contact.
func TestExternalAContactOnAnInternationalizedDomainIsOneContactWhicheverFormIsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeContactsWrite))

	res, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		Email:     externalapi.NewOptNilEmailAddress("Anna@bücher.de"),
		FirstName: externalapi.NewOptNilContactName("Anna"),
	}}}, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	statuses := contactStatuses(res)
	assert.Equal(t, []externalapi.ContactBatchStatus{externalapi.ContactBatchStatusUpdated}, statuses)
	assert.Equal(t, entityIDString(fixtures.ContactPeopleDeskAnnaID), res.Results[0].ContactID.Value)
	stored := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactPeopleDeskAnnaID)
	assert.Equal(t, "Anna", lo.FromPtr(stored.FirstName))
}

// An opt-out recorded for one form of an address holds for a send to the other (ADR 0244).
func TestExternalAnOptOutHoldsWhicheverFormOfTheAddressIsSentTo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeSuppressionsWrite)

	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{Destination: "Anna@bücher.de", SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts())}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)

	verdict, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.AcmeID), eligibility.CheckInput{Channel: channels.Email, Destination: "anna@xn--bcher-kva.de", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.False(t, verdict.Eligible)
}
