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
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// The person's click verifies the address (ADR 0428): what the Contact's page reads of the address
// and of the consent after Confirm is pressed, or after a return on the Preference page.

// linkedContact is a Contact with an address a link was sent to, and the Member who reads its page.
type linkedContact struct {
	member               string
	workspaceID, contact int64
	address              string
}

var (
	alice = linkedContact{fixtures.SqOwnerEmail, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerAliceID, fixtures.ContactSqConfirmerAliceEmail}
	lee   = linkedContact{fixtures.SqOwnerEmail, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerLeftID, fixtures.ContactSqConfirmerLeftEmail}
	eva   = linkedContact{fixtures.OwnerJohnEmail, fixtures.AcmeID, fixtures.ContactExportSubjectID, fixtures.ContactExportSubjectEmail}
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

// confirm presses Confirm on the page of the link.
func confirm(t *testing.T, env *testhelper.TestEnv, token string) error {
	t.Helper()
	// test writes: the press of Confirm is the operation under test
	return env.SiteAnonymous(t).SitePublicConfirmationsPerform(t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: token})
}

// confirms presses Confirm on the page of a link sent to the address.
func (c linkedContact) confirms(t *testing.T, env *testhelper.TestEnv, captured bool) {
	t.Helper()
	err := confirm(t, env, c.confirmToken(t, env, captured))
	require.NoError(t, err)
}

// verification is how the address was verified, as the Contact's page reads it.
func (c linkedContact) verification(t *testing.T, env *testhelper.TestEnv) siteapi.NilSiteEmailVerification {
	t.Helper()
	got, err := env.SiteActor(t, c.member).SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](c.workspaceID), ContactID: idStr(c.contact),
	})
	require.NoError(t, err)
	return got.EmailVerification
}

// consented reports whether the address holds a Confirmation, as the Contact's page reads it.
func (c linkedContact) consented(t *testing.T, env *testhelper.TestEnv) bool {
	t.Helper()
	read := siteChannelOf(t, env.SiteActor(t, c.member), siteapi.SiteContactConsentsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](c.workspaceID), ContactID: testhelper.EID[siteapi.EntityID](c.contact),
	}, siteapi.ChannelStateChannelEmail)
	return !read.Confirmation.Null
}

func TestConfirmVerifiesTheAddressAndOpeningTheLinkDoesNot(t *testing.T) {
	env := testhelper.Setup(t)
	token := alice.confirmToken(t, env, false)

	_, err := env.SiteAnonymous(t).SitePublicConfirmationsRead(t.Context(), siteapi.SitePublicConfirmationsReadParams{Token: token})
	require.NoError(t, err)
	opened, openedConsent := alice.verification(t, env), alice.consented(t, env)
	err = confirm(t, env, token)
	require.NoError(t, err)
	confirmed, confirmedConsent := alice.verification(t, env), alice.consented(t, env)
	err = confirm(t, env, token)
	require.NoError(t, err)
	again := alice.verification(t, env)

	assert.True(t, opened.Null, "opening the link verifies nothing")
	assert.False(t, openedConsent)
	require.False(t, confirmed.Null)
	assert.Equal(t, siteapi.EmailVerifiedViaPerson, confirmed.Value.Via)
	assert.True(t, confirmedConsent)
	assert.Equal(t, confirmed, again, "a repeated press changes nothing")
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

func TestConfirmRecordsNoConsentWhenTheAddressCannotBeVerified(t *testing.T) {
	env := testhelper.Setup(t)
	token := alice.confirmToken(t, env, false)
	env.DB.Use(failContactWrites)

	err := confirm(t, env, token)
	consented := alice.consented(t, env)

	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
	assert.False(t, consented, "the two facts are one transaction")
}

func TestALinkForAnAddressTheContactNoLongerHasVerifiesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	former := alice
	former.address = "former@sqconfirmer.test"

	former.confirms(t, env, false)
	got := alice.verification(t, env)

	assert.True(t, got.Null)
}

// A Contact who consented before, through the API here, is verified by the press all the same.
func TestConfirmVerifiesAnAddressThatHeldAConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	uri := linkedContact{fixtures.SqOwnerEmail, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerUnverifiedID, fixtures.ContactSqConfirmerUnverifiedEmail}
	before := uri.verification(t, env)

	uri.confirms(t, env, false)
	after := uri.verification(t, env)

	assert.True(t, before.Null)
	assert.Equal(t, siteapi.EmailVerifiedViaPerson, after.Value.Via)
}

func TestAReturnFromEverythingOnFreshProofVerifiesTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	link, err := env.Tracker.PreferenceURL(linktarget.Preference{WorkspaceID: lee.workspaceID, Channel: channels.Email, Destination: lee.address})
	require.NoError(t, err)

	// test writes: the return on the Preference page is the operation under test
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateReturn(t.Context(),
		&siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindEverything}},
		siteapi.SitePublicPreferencesCreateReturnParams{Token: tokenAfter(t, link, "/e/u/")})
	require.NoError(t, err)
	verified, consented := lee.verification(t, env), lee.consented(t, env)

	assert.Equal(t, siteapi.EmailVerifiedViaPerson, verified.Value.Via)
	assert.True(t, consented)
}

// A return from an older link goes through the confirmation email (ADR 0121): asking for it verifies
// nothing, and the press of Confirm in it does.
func TestAReturnThatNeedsAFreshLinkVerifiesTheAddressOnceItIsUsed(t *testing.T) {
	env := testhelper.Setup(t)
	old := preferenceToken(t, env, linktarget.Unsubscribe{
		WorkspaceID: lee.workspaceID, Channel: channels.Email, Destination: lee.address, Source: sendingsource.Broadcasts(), ContactID: lee.contact,
	})

	// test writes: the request for the fresh link is the first half of the return under test
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateConfirmationRequest(t.Context(),
		siteapi.SitePublicPreferencesCreateConfirmationRequestParams{Token: old})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	asked := lee.verification(t, env)
	mail := env.CustomerMail.Messages()
	require.Equal(t, []string{lee.address}, testhelper.MailRecipients(mail))
	token, err := lo.Nth(confirmLinkToken.FindStringSubmatch(mail[0].HTML), 1)
	require.NoError(t, err)
	err = confirm(t, env, token)
	require.NoError(t, err)
	used := lee.verification(t, env)

	assert.True(t, asked.Null)
	assert.Equal(t, siteapi.EmailVerifiedViaPerson, used.Value.Via)
}

// A link of a Captured message verifies for captured sends alone (ADR 0058, ADR 0428): the page says
// so, no other send counts it, and the press in a delivered email takes its place.
func TestAPressInACapturedMessageVerifiesForCapturedSendsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	countsFor := func(captured bool) bool {
		return contacts.VerificationOf(env.Unscoped.Contact.GetX(t.Context(), alice.contact)).CountsFor(captured)
	}

	alice.confirms(t, env, true)
	first, forDelivered, forCaptured := alice.verification(t, env), countsFor(false), countsFor(true)
	alice.confirms(t, env, false)
	second := alice.verification(t, env)
	alice.confirms(t, env, true)
	third := alice.verification(t, env)

	assert.True(t, first.Value.Captured)
	assert.False(t, forDelivered)
	assert.True(t, forCaptured)
	require.False(t, second.Null)
	assert.False(t, second.Value.Captured, "the delivered proof replaces the captured one")
	assert.Equal(t, second, third, "a captured one never replaces a real one")
}

func TestAPressInACapturedMessageLeavesAVerifiedAddressAsItWas(t *testing.T) {
	env := testhelper.Setup(t)
	before := eva.verification(t, env)

	eva.confirms(t, env, true)
	after := eva.verification(t, env)

	assert.Equal(t, siteapi.EmailVerifiedViaServer, before.Value.Via)
	assert.Equal(t, before, after)
}
