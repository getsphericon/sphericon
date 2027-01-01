package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// ADR 0072: the upsert overwrites a core attribute it is given and clears one it is given null for.
func TestExternalUpsertOverwritesCoreAttributes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		Email:     externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
		FirstName: externalapi.NewOptNilContactName("Alicia"),
		LastName:  externalapi.OptNilContactName{Set: true, Null: true},
		Locale:    externalapi.NewOptNilLocaleTag("pt-br"),
		Birthday:  externalapi.NewOptNilDate(time.Date(1990, time.May, 1, 0, 0, 0, 0, time.UTC)),
		City:      externalapi.NewOptNilContactCity("Lisbon"),
		Avatar:    externalapi.NewOptNilImageURL("https://example.com/alice.png"),
	}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	stored, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, "Alicia", lo.FromPtr(stored.FirstName), "a given attribute replaces the stored one")
	assert.Nil(t, stored.LastName, "null clears")
	assert.Equal(t, "pt-BR", lo.FromPtr(stored.Locale), "a locale is stored canonical")
	assert.Equal(t, "1990-05-01", stored.Birthday.Format(time.DateOnly))
	assert.Equal(t, "Lisbon", lo.FromPtr(stored.City))
	assert.Equal(t, "https://example.com/alice.png", lo.FromPtr(stored.Avatar))
}

func TestExternalContactRefusesACustomFieldNamedAfterACoreAttribute(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email:        externalapi.NewOptNilEmailAddress("reserved.key@example.com"),
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"city": jx.Raw(`"Berlin"`)}),
	}, externalapi.ContactsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored, err := env.Unscoped.Contact.Query().Where(contact.Email("reserved.key@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, stored)
}

func TestExternalContactRefusesAPhotoThatIsNotHTTPS(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email:  externalapi.NewOptNilEmailAddress("plain.http@example.com"),
		Avatar: externalapi.NewOptNilImageURL("http://example.com/a.png"),
	}, externalapi.ContactsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "the contract's pattern refuses it")
	stored, err := env.Unscoped.Contact.Query().Where(contact.Email("plain.http@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, stored)
}

// ADR 0265: the batch upsert's item replaces the email and phone of a Contact found by its
// subjectId; an address another Contact holds is left out and the item warns; null clears nothing.
func TestExternalUpsertReplacesTheKeysOfAContactFoundBySubjectID(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := relocationClient(t, env)

	out, err := c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{
			SubjectID: externalapi.NewOptNilString("replace-1"),
			Email:     externalapi.NewOptNilEmailAddress("new.replace1@example.com"),
			Phone:     externalapi.NewOptNilString("+14155572852"),
		},
		{
			SubjectID: externalapi.NewOptNilString("replace-1"),
			Email:     externalapi.NewOptNilEmailAddress(fixtures.ContactAddress2OtherEmail),
		},
		{
			SubjectID: externalapi.NewOptNilString("replace-1"),
			Email:     externalapi.OptNilEmailAddress{Set: true, Null: true},
		},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	stored, err := env.Unscoped.Contact.Query().Where(contact.SubjectID("replace-1")).Only(ctx)
	require.NoError(t, err)
	holder, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactAddress2OtherID)
	require.NoError(t, err)

	assert.Equal(t, []externalapi.ContactBatchWarning{externalapi.ContactBatchWarningEmailNotVerified}, out.Results[0].Warnings)
	assert.Equal(t, []externalapi.ContactBatchWarning{externalapi.ContactBatchWarningKeysNameTwoContacts}, out.Results[1].Warnings)
	assert.Equal(t, "new.replace1@example.com", stored.Email.String(), "a taken address and a null leave the replaced one")
	assert.Equal(t, "+14155572852", lo.FromPtr(stored.Phone))
	assert.Equal(t, fixtures.ContactAddress2OtherEmail, holder.Email.String())
}

// relocationClient is the client of Stark's token, which reads and writes Contacts.
func relocationClient(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.StarkID, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))
}

// ADR 0265: the Unsubscribes of the address a batch upsert replaces follow the new one, and keep how
// the person stopped, as the old address's did (ADR 0270).
func TestExternalUpsertCarriesTheUnsubscribesOfAReplacedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		SubjectID: externalapi.NewOptNilString("carry-1"),
		Email:     externalapi.NewOptNilEmailAddress("new.carry1@example.com"),
	}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	optOuts, err := env.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.WorkspaceID(fixtures.StarkID), unsubscribe.Destination("new.carry1@example.com")).All(t.Context())
	require.NoError(t, err)
	vias := lo.Map(optOuts, func(o *ent.Unsubscribe, _ int) string { return string(lo.FromPtr(o.Via)) })
	assert.Equal(t, []string{string(externalapi.OptOutViaLink)}, vias)
}

// ADR 0274, ADR 0428: a batch upsert that replaces the address of a Contact who confirmed, in a Workspace
// that sends marketing email only to a Verified address, moves the consent to the new address, which gets
// marketing once it is verified.
func TestExternalUpsertThatReplacesAConfirmedAddressCarriesTheConsentAndNotTheVerification(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SqConfirmerID, apitokens.ScopeContactsWrite))
	s := scoped.New(env.DB, fixtures.SqConfirmerID)
	check := eligibility.CheckInput{Channel: channels.Email, Destination: "moved@sqconfirmer.test", Mode: eligibility.Marketing(sendingsource.Broadcasts())}
	before, err := eligibility.New().Check(t.Context(), s, check)
	require.NoError(t, err)
	require.Equal(t, skipreason.AddressNotVerified, before.Reason)

	_, err = c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		SubjectID: externalapi.NewOptNilString("sq-confirmed"),
		Email:     externalapi.NewOptNilEmailAddress("moved@sqconfirmer.test"),
	}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	after, err := eligibility.New().Check(t.Context(), s, check)
	require.NoError(t, err)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.AddressNotVerified}, after)
	carried, err := s.Confirmation().Query().Where(confirmation.Destination("moved@sqconfirmer.test")).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, carried, "the consent follows the person")
}

// ADR 0274: a batch upsert item that replaces a confirmed phone is written and warns that the new
// number has no consent; the same item with `smsConsent` for the new number does not.
func TestExternalUpsertWarnsWhenItReplacesAConfirmedPhoneAndNotWhenItSendsItsConsent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := relocationClient(t, env)
	out, err := c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{SubjectID: externalapi.NewOptNilString("vouch-1"), Phone: externalapi.NewOptNilString("+14155572951")},
		{
			SubjectID: externalapi.NewOptNilString("vouch-1"), Phone: externalapi.NewOptNilString("+14155572952"),
			SMSConsent: externalapi.NewOptImportedConsentEvidence(externalapi.ImportedConsentEvidence{Wording: "I agree", Source: "form", Brand: "Stark"}),
		},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	assert.Equal(t, []externalapi.ContactBatchWarning{externalapi.ContactBatchWarningPhoneConsentNotCarried}, out.Results[0].Warnings)
	assert.Empty(t, out.Results[1].Warnings, "consent sent with the new number is the new number's own")
	stored, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactVouched1ID)
	require.NoError(t, err)
	assert.Equal(t, "+14155572952", lo.FromPtr(stored.Phone), "the item is written")
}
