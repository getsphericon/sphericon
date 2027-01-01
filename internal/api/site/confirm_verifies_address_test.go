package site_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	entgo "entgo.io/ent"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/emailverification"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// The person's click verifies the address (ADR 0428): what is stored of the address and of the consent
// after Confirm is pressed, or after a return on the Preference page. Every link here is minted by the test.

// linkedContact is a Contact with an address a link was sent to, and the Member who reads its page.
type linkedContact struct {
	member               string
	workspaceID, contact int64
	address              string
}

var (
	alice = linkedContact{fixtures.SqOwnerEmail, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerAliceID, fixtures.ContactSqConfirmerAliceEmail}
	lee   = linkedContact{fixtures.SqOwnerEmail, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerLeftID, fixtures.ContactSqConfirmerLeftEmail}
	// uri consented before, through the API, and nothing verified the address.
	uri = linkedContact{fixtures.SqOwnerEmail, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerUnverifiedID, fixtures.ContactSqConfirmerUnverifiedEmail}
	// cora pressed Confirm in a delivered email before.
	cora = linkedContact{fixtures.SqOwnerEmail, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerConfirmedID, fixtures.ContactSqConfirmerConfirmedEmail}
	// eva's address was verified by the server.
	eva = linkedContact{fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ContactExportSubjectID, fixtures.ContactExportSubjectEmail}
	// capturedReader pressed Confirm in a Captured message before.
	capturedReader = linkedContact{fixtures.ConfirmingOwnerEmail, fixtures.ConfirmingID, fixtures.ConfirmingVerifiedCapturedID, fixtures.ConfirmingVerifiedCapturedEmail}
)

// confirmToken is the token of a confirmation link sent to the address, captured when a Test inbox
// kept the message that carried it.
func (c linkedContact) confirmToken(t *testing.T, env *testhelper.TestEnv, captured bool) string {
	t.Helper()
	link, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: c.address, WorkspaceID: c.workspaceID, ContactID: c.contact, Captured: captured,
	})
	require.NoError(t, err)
	return tokenAfter(t, link, "/e/confirm/")
}

// confirms presses Confirm on the page of a link sent to the address.
func (c linkedContact) confirms(t *testing.T, env *testhelper.TestEnv, captured bool) {
	t.Helper()
	// test writes: the press of Confirm is the operation under test
	err := env.SiteAnonymous(t).SitePublicConfirmationsPerform(t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: c.confirmToken(t, env, captured)})
	require.NoError(t, err)
}

// verification is how the address of the Contact was verified, nil when nothing verified it.
func (c linkedContact) verification(t *testing.T, env *testhelper.TestEnv) *emailverification.Verification {
	t.Helper()
	row, err := env.Unscoped.Contact.Get(t.Context(), c.contact)
	require.NoError(t, err)
	return contacts.VerificationOf(row)
}

// provenances are how the consents were given.
func provenances(consents []*ent.Confirmation) []provenance.Confirmation {
	return lo.Map(consents, func(c *ent.Confirmation, _ int) provenance.Confirmation { return c.Provenance })
}

func TestConfirmVerifiesTheAddressAndRecordsTheConsent(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: alice.confirmToken(t, env, false)}

	err := person.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	verified := alice.verification(t, env)
	require.NotNil(t, verified)
	assert.Equal(t, emailverifiedvia.Person, verified.Via)
	assert.False(t, verified.Captured)
	consents := provenances(confirmationsOf(t, env, alice.workspaceID, alice.address))
	assert.Equal(t, []provenance.Confirmation{provenance.DoubleOptIn}, consents)
}

func TestOpeningTheConfirmationLinkVerifiesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsReadParams{Token: alice.confirmToken(t, env, false)}

	_, err := person.SitePublicConfirmationsRead(t.Context(), params)

	require.NoError(t, err)
	verified := alice.verification(t, env)
	assert.Nil(t, verified)
	consents := provenances(confirmationsOf(t, env, alice.workspaceID, alice.address))
	assert.Empty(t, consents)
}

// failContactWrites makes every write of a Contact fail.
func failContactWrites(next entgo.Mutator) entgo.Mutator {
	return entgo.MutateFunc(func(ctx context.Context, m entgo.Mutation) (entgo.Value, error) {
		if m.Type() == ent.TypeContact {
			return nil, errors.New("injected failure")
		}
		return next.Mutate(ctx, m)
	})
}

// The two facts are one transaction.
func TestConfirmRecordsNoConsentWhenTheAddressCannotBeVerified(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: alice.confirmToken(t, env, false)}
	env.DB.Use(failContactWrites)

	err := person.SitePublicConfirmationsPerform(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
	consents := provenances(confirmationsOf(t, env, alice.workspaceID, alice.address))
	assert.Empty(t, consents)
}

func TestALinkForAnAddressTheContactNoLongerHasVerifiesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	former := alice
	former.address = "former@sqconfirmer.test"
	params := siteapi.SitePublicConfirmationsPerformParams{Token: former.confirmToken(t, env, false)}

	err := person.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	verified := alice.verification(t, env)
	assert.Nil(t, verified)
}

// A Contact who consented before, through the API here, is verified by the press all the same.
func TestConfirmVerifiesAnAddressThatHeldAConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: uri.confirmToken(t, env, false)}

	err := person.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	verified := uri.verification(t, env)
	require.NotNil(t, verified)
	assert.Equal(t, emailverifiedvia.Person, verified.Via)
}

func TestAReturnFromEverythingOnFreshProofVerifiesTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	link, err := env.Tracker.PreferenceURL(linktarget.Preference{WorkspaceID: lee.workspaceID, Channel: channels.Email, Destination: lee.address})
	require.NoError(t, err)
	params := siteapi.SitePublicPreferencesCreateReturnParams{Token: tokenAfter(t, link, "/e/u/")}
	form := &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindEverything}}

	_, err = person.SitePublicPreferencesCreateReturn(t.Context(), form, params)

	require.NoError(t, err)
	verified := lee.verification(t, env)
	require.NotNil(t, verified)
	assert.Equal(t, emailverifiedvia.Person, verified.Via)
	consents := provenances(confirmationsOf(t, env, lee.workspaceID, lee.address))
	assert.Equal(t, []provenance.Confirmation{provenance.DoubleOptIn}, consents)
}

// A return from an older link goes through the confirmation email (ADR 0121): asking for it verifies
// nothing, and the press of Confirm in it does.
func TestAskingForAFreshLinkMailsItAndVerifiesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateConfirmationRequestParams{Token: env.UnsubscribeToken(t, linktarget.Unsubscribe{
		WorkspaceID: lee.workspaceID, Channel: channels.Email, Destination: lee.address, Source: sendingsource.Broadcasts(), ContactID: lee.contact,
	})}

	_, err := person.SitePublicPreferencesCreateConfirmationRequest(t.Context(), params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{lee.address}, recipients)
	assert.Regexp(t, confirmLinkToken, mail[0].HTML)
	verified := lee.verification(t, env)
	assert.Nil(t, verified)
}

func TestConfirmVerifiesAnAddressThatLeftEverything(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: lee.confirmToken(t, env, false)}

	err := person.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	verified := lee.verification(t, env)
	require.NotNil(t, verified)
	assert.Equal(t, emailverifiedvia.Person, verified.Via)
}

// A link of a Captured message verifies for captured sends alone (ADR 0058, ADR 0428): no other send counts
// it.
func TestAPressInACapturedMessageVerifiesForCapturedSendsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: alice.confirmToken(t, env, true)}

	err := person.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	verified := alice.verification(t, env)
	require.NotNil(t, verified)
	assert.True(t, verified.Captured)
	forDelivered, forCaptured := verified.CountsFor(false), verified.CountsFor(true)
	assert.False(t, forDelivered)
	assert.True(t, forCaptured)
}

// The press in a delivered email takes the place of the captured one.
func TestAPressInADeliveredMessageReplacesACapturedVerification(t *testing.T) {
	env := testhelper.Setup(t)
	person := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: capturedReader.confirmToken(t, env, false)}

	err := person.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	verified := capturedReader.verification(t, env)
	require.NotNil(t, verified)
	assert.Equal(t, emailverifiedvia.Person, verified.Via)
	assert.False(t, verified.Captured)
}

// A press never rewrites a verification that counts for delivered messages: a repeated one in a delivered
// email, and one in a Captured message.
func TestAPressLeavesAVerifiedAddressAsItWas(t *testing.T) {
	for name, tc := range map[string]struct {
		contact  linkedContact
		captured bool
		via      emailverifiedvia.Via
	}{
		"a repeated press":                             {cora, false, emailverifiedvia.Person},
		"a captured press after the person's own":      {cora, true, emailverifiedvia.Person},
		"a captured press after the server's own word": {eva, true, emailverifiedvia.Server},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			person := env.SiteAnonymous(t)
			params := siteapi.SitePublicConfirmationsPerformParams{Token: tc.contact.confirmToken(t, env, tc.captured)}
			standing := tc.contact.verification(t, env)

			err := person.SitePublicConfirmationsPerform(t.Context(), params)

			require.NoError(t, err)
			verified := tc.contact.verification(t, env)
			assert.Equal(t, standing, verified)
			assert.Equal(t, tc.via, verified.Via)
		})
	}
}

// The Contact's page says that the verification was captured.
func TestTheContactsPageSaysItsVerificationWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, capturedReader.member)
	params := siteapi.SiteContactsGetParams{WorkspaceID: eid(capturedReader.workspaceID), ContactID: eid(capturedReader.contact)}

	contact, err := owner.SiteContactsGet(t.Context(), params)

	require.NoError(t, err)
	require.False(t, contact.EmailVerification.Null)
	assert.Equal(t, siteapi.EmailVerifiedViaPerson, contact.EmailVerification.Value.Via)
	assert.True(t, contact.EmailVerification.Value.Captured)
}
