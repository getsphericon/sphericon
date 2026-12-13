package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// One address typed with a Unicode domain and with its ASCII form is one Contact (ADR 0244).
func TestExternalAContactOnAnInternationalizedDomainIsOneContactWhicheverFormIsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("Anna@пример.рф")}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	_, err = c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		Email:     externalapi.NewOptNilEmailAddress("anna@xn--e1afmkfd.xn--p1ai"),
		FirstName: externalapi.NewOptNilString("Anna"),
	}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	rows, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.EmailContains("anna@")).All(ctx)
	require.NoError(t, err)
	emails := lo.Map(rows, func(c *ent.Contact, _ int) string { return lo.FromPtr(c.Email) })
	firstNames := lo.Map(rows, func(c *ent.Contact, _ int) string { return lo.FromPtr(c.FirstName) })
	assert.Equal(t, []string{"anna@xn--e1afmkfd.xn--p1ai"}, emails)
	assert.Equal(t, []string{"Anna"}, firstNames)
}
