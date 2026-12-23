package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// One address typed with a Unicode domain and with its ASCII form is one Contact (ADR 0244).
func TestExternalAContactOnAnInternationalizedDomainIsOneContactWhicheverFormIsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("Anna@bücher.de")}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	_, err = c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		Email:     externalapi.NewOptNilEmailAddress("anna@xn--bcher-kva.de"),
		FirstName: externalapi.NewOptNilContactName("Anna"),
	}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	rows, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.EmailContains("anna@")).All(ctx)
	require.NoError(t, err)
	emails := lo.Map(rows, func(c *ent.Contact, _ int) string { return lo.FromPtr(c.Email).String() })
	firstNames := lo.Map(rows, func(c *ent.Contact, _ int) string { return lo.FromPtr(c.FirstName) })
	assert.Equal(t, []string{"anna@xn--bcher-kva.de"}, emails)
	assert.Equal(t, []string{"Anna"}, firstNames)
}

// An opt-out recorded for one form of an address holds for a send to the other (ADR 0244).
func TestExternalAnOptOutHoldsWhicheverFormOfTheAddressIsSentTo(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeSuppressionsWrite)

	_, err := c.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{Destination: "Anna@bücher.de", SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts())}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)

	verdict, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{Channel: channels.Email, Destination: "anna@xn--bcher-kva.de", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.False(t, verdict.Eligible)
}
