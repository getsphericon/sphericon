package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Verified address of the external API (ADR 0428): what a write says of a Contact's email
// address, and what the next read answers.

// fixtureVerifiedAt is when the address of the fixture Contacts with a Verified address was verified.
var fixtureVerifiedAt = time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)

// readContact is the Contact as the API answers it.
func readContact(t *testing.T, c *externalapi.Client, id int64) externalapi.ContactResource {
	t.Helper()
	got, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ContactID: entityIDString(id)})
	require.NoError(t, err)
	return got.Response
}

// updateContact patches the Contact at its present revision.
func updateContact(t *testing.T, c *externalapi.Client, id int64, in *externalapi.UpdateContactInput) (*externalapi.ContactResourceHeaders, error) {
	t.Helper()
	revision := int64(readContact(t, c, id).Revision)
	// test writes: the update is the operation under test: every caller asserts what it answers
	return c.ContactsUpdate(t.Context(), in, externalapi.ContactsUpdateParams{ContactID: entityIDString(id), IfMatch: testhelper.ETag(revision)})
}

// starkExport is the data export of the Contact of Stark that holds address.
func starkExport(t *testing.T, env *testhelper.TestEnv, address string) externalapi.ContactExportContact {
	t.Helper()
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.StarkID, apitokens.ScopeContactsExport))
	return exportWith(t, reader, address).Contact
}

func TestExternalCreateVerifiesTheAddressOnlyWhenItSaysSo(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	silent, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("silent@verified.example.com"),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	denied, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("denied@verified.example.com"), EmailVerified: externalapi.NewOptBool(false),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	verified, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("said@verified.example.com"), EmailVerified: externalapi.NewOptBool(true),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)

	assert.False(t, silent.Response.EmailVerified)
	assert.False(t, denied.Response.EmailVerified)
	assert.True(t, verified.Response.EmailVerified)
}

func TestExternalUpdateVerifiesTakesBackAndOtherwiseLeavesTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	id := int64(fixtures.ContactStarkMoverID)

	verified, err := updateContact(t, c, id, &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactStarkMoverEmail), EmailVerified: externalapi.NewOptBool(true),
	})
	require.NoError(t, err)
	renamed, err := updateContact(t, c, id, &externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Moved")})
	require.NoError(t, err)
	takenBack, err := updateContact(t, c, id, &externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(false)})
	require.NoError(t, err)

	assert.True(t, verified.Response.EmailVerified)
	assert.True(t, renamed.Response.EmailVerified, "an update that leaves it out changes nothing")
	assert.False(t, takenBack.Response.EmailVerified)
}

func TestExternalBatchVerifiesTakesBackAndOtherwiseLeavesTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	verified := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("replace-1"), Email: externalapi.NewOptNilEmailAddress(fixtures.ContactReplace1Email),
		EmailVerified: externalapi.NewOptBool(true),
	})
	renamed := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("verified-1"), FirstName: externalapi.NewOptNilContactName("One"),
	})
	takenBack := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactVerified2Email), EmailVerified: externalapi.NewOptBool(false),
	})
	created := upsertOne(t, c, &externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress("silent@verified.example.com")})
	createdVerified := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("said@verified.example.com"), EmailVerified: externalapi.NewOptBool(true),
	})
	read := func(r externalapi.ContactBatchItemResult) bool {
		return readContact(t, c, testhelper.Key(r.ContactID.Value)).EmailVerified
	}

	assert.True(t, read(verified))
	assert.True(t, read(renamed), "an item that leaves it out changes nothing")
	assert.False(t, read(takenBack))
	assert.False(t, read(created))
	assert.True(t, read(createdVerified))
}

// Saying it again is no news: the Contact keeps how and when its address was first verified, and an
// item that says nothing else leaves the row alone.
func TestExternalVerifyingAVerifiedAddressAgainKeepsWhenItWasVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	before := readContact(t, c, fixtures.ContactVerified1ID)

	upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("verified-1"), Email: externalapi.NewOptNilEmailAddress(fixtures.ContactVerified1Email),
		EmailVerified: externalapi.NewOptBool(true),
	})
	repeated := readContact(t, c, fixtures.ContactVerified1ID)
	_, err := updateContact(t, c, fixtures.ContactVerified1ID, &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactVerified1Email), EmailVerified: externalapi.NewOptBool(true),
	})
	require.NoError(t, err)
	exported := starkExport(t, env, fixtures.ContactVerified1Email)

	assert.Equal(t, before.Revision, repeated.Revision)
	assert.Equal(t, fixtureVerifiedAt, time.Time(exported.EmailVerifiedAt.Value).UTC())
}

func TestExternalEmailVerifiedWithoutAnAddressIsRefusedOnTheField(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		SubjectID: externalapi.NewOptNilString("no-address"), EmailVerified: externalapi.NewOptBool(true),
	}, externalapi.ContactsCreateParams{})
	created := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	_, err = updateContact(t, c, fixtures.ContactStarkPhoneOnlyID, &externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(false)})
	updated := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	_, err = updateContact(t, c, fixtures.ContactVerified1ID, &externalapi.UpdateContactInput{
		Email: externalapi.OptNilEmailAddress{Set: true, Null: true}, EmailVerified: externalapi.NewOptBool(true),
	})
	cleared := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	upserted := upsertOne(t, c, &externalapi.UpsertContactInput{
		Phone: externalapi.NewOptNilString(fixtures.ContactStarkPhoneOnlyPhone), EmailVerified: externalapi.NewOptBool(true),
	})
	upsertedNew := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("no-address"), EmailVerified: externalapi.NewOptBool(true),
	})

	noAddress := []string{"the contact has no email"}
	unnamed := []string{"send the email address it verifies beside it"}
	assert.Equal(t, map[string][]string{"/emailVerified": unnamed}, testhelper.FieldDetails(created.Errors))
	assert.Equal(t, map[string][]string{"/emailVerified": noAddress}, testhelper.FieldDetails(updated.Errors))
	assert.Equal(t, map[string][]string{"/emailVerified": unnamed}, testhelper.FieldDetails(cleared.Errors))
	assert.Equal(t, externalapi.ContactBatchStatusFailed, upserted.Status)
	assert.Equal(t, map[string][]string{"/contacts/0/emailVerified": unnamed}, testhelper.FieldDetails(upserted.Error.Value.Errors))
	assert.Equal(t, externalapi.ContactBatchStatusFailed, upsertedNew.Status)
	assert.Equal(t, map[string][]string{"/contacts/0/emailVerified": unnamed}, testhelper.FieldDetails(upsertedNew.Error.Value.Errors))
}

// A write verifies only the address it names: `true` alone is refused for a Contact that holds one.
func TestExternalTrueWithoutAnAddressIsRefusedForAContactThatHoldsOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	_, err := updateContact(t, c, fixtures.ContactStarkMoverID, &externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(true)})
	updated := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	upserted := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("mover-1"), EmailVerified: externalapi.NewOptBool(true),
	})
	read := readContact(t, c, fixtures.ContactStarkMoverID)

	unnamed := []string{"send the email address it verifies beside it"}
	assert.Equal(t, map[string][]string{"/emailVerified": unnamed}, testhelper.FieldDetails(updated.Errors))
	assert.Equal(t, externalapi.ContactBatchStatusFailed, upserted.Status)
	assert.Equal(t, map[string][]string{"/contacts/0/emailVerified": unnamed}, testhelper.FieldDetails(upserted.Error.Value.Errors))
	assert.False(t, read.EmailVerified)
}

// Taking the word back only makes things stricter, so it needs no address.
func TestExternalFalseWithoutAnAddressTakesTheWordBack(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	updated, err := updateContact(t, c, fixtures.ContactVerified1ID, &externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(false)})
	require.NoError(t, err)
	upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("verified-2"), EmailVerified: externalapi.NewOptBool(false),
	})
	upserted := readContact(t, c, fixtures.ContactVerified2ID)

	assert.False(t, updated.Response.EmailVerified)
	assert.False(t, upserted.EmailVerified)
}

// claimOf is a browser's Identify with Stark's public key that claims the address is subject's.
func claimOf(t *testing.T, env *testhelper.TestEnv, subject, address string) {
	t.Helper()
	// test writes: the claim is one of the two writes whose order is under test
	err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: "dev-claim", SubjectID: collectapi.NewOptNilIdentifySubjectID(collectapi.IdentifySubjectID(subject)),
		Email: collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(address)),
	})
	require.NoError(t, err)
}

// Whichever of a claim and the batch upsert that names no address comes first, the claimed address is
// not verified.
func TestExternalBatchNamingNoAddressVerifiesNoClaimedOne(t *testing.T) {
	const address = "claimed@verified.example.com"
	for name, claimAt := range map[string]int{"the claim first": 0, "the server first": 1} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)
			var server externalapi.ContactBatchItemResult
			writes := []func(){nil, nil}
			writes[claimAt] = func() { claimOf(t, env, "claimed-1", address) }
			writes[1-claimAt] = func() {
				server = upsertOne(t, c, &externalapi.UpsertContactInput{
					SubjectID: externalapi.NewOptNilString("claimed-1"), EmailVerified: externalapi.NewOptBool(true),
				})
			}

			for _, write := range writes {
				write()
			}

			claimed := starkExport(t, env, address)
			assert.Equal(t, externalapi.ContactBatchStatusFailed, server.Status)
			assert.True(t, claimed.EmailVerifiedAt.Null)
		})
	}
}

// The same of an update, made on a Contact the claim creates or one the server made without an address.
func TestExternalUpdateNamingNoAddressVerifiesNoClaimedOne(t *testing.T) {
	const address = "claimed@verified.example.com"

	t.Run("the claim first", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := relocationClient(t, env)
		claimOf(t, env, "claimed-1", address)
		id := testhelper.Key(starkExport(t, env, address).ID)

		_, err := updateContact(t, c, id, &externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(true)})

		testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		read := readContact(t, c, id)
		assert.False(t, read.EmailVerified)
	})
	t.Run("the server first", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := relocationClient(t, env)
		created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
			SubjectID: externalapi.NewOptNilString("claimed-1"),
		}, externalapi.ContactsCreateParams{})
		require.NoError(t, err)
		id := testhelper.Key(created.Response.ID)

		_, err = updateContact(t, c, id, &externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(true)})

		testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		claimOf(t, env, "claimed-1", address)
		read := readContact(t, c, id)
		assert.False(t, read.EmailVerified)
	})
}

func TestExternalUpdateToANewAddressLeavesItUnverifiedUnlessItSaysSo(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	silent, err := updateContact(t, c, fixtures.ContactVerified1ID, &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress("moved.one@verified.example.com"),
	})
	require.NoError(t, err)
	said, err := updateContact(t, c, fixtures.ContactVerified2ID, &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress("moved.two@verified.example.com"), EmailVerified: externalapi.NewOptBool(true),
	})
	require.NoError(t, err)
	exported := starkExport(t, env, "moved.two@verified.example.com")

	assert.False(t, silent.Response.EmailVerified)
	assert.True(t, said.Response.EmailVerified)
	assert.True(t, time.Time(exported.EmailVerifiedAt.Value).After(fixtureVerifiedAt), "the new address was verified now, not when the old one was")
}

// An address in another letter case is the same address, so the fact stays as it is.
func TestExternalTheSameAddressInAnotherLetterCaseStaysVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	updated, err := updateContact(t, c, fixtures.ContactVerified1ID, &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress("One@Verified.Example.com"),
	})
	require.NoError(t, err)
	upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("verified-2"), Email: externalapi.NewOptNilEmailAddress("TWO@verified.example.com"),
	})
	upserted := readContact(t, c, fixtures.ContactVerified2ID)
	exported := starkExport(t, env, fixtures.ContactVerified1Email)

	assert.True(t, updated.Response.EmailVerified)
	assert.True(t, upserted.EmailVerified)
	assert.Equal(t, fixtureVerifiedAt, time.Time(exported.EmailVerifiedAt.Value).UTC())
}

func TestExternalUpsertToANewAddressLeavesItUnverifiedUnlessItSaysSo(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("verified-1"), Email: externalapi.NewOptNilEmailAddress("moved.one@verified.example.com"),
	})
	upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("verified-2"), Email: externalapi.NewOptNilEmailAddress("moved.two@verified.example.com"),
		EmailVerified: externalapi.NewOptBool(true),
	})
	silent := readContact(t, c, fixtures.ContactVerified1ID)
	said := readContact(t, c, fixtures.ContactVerified2ID)

	assert.Equal(t, "moved.one@verified.example.com", string(silent.Email.Value))
	assert.False(t, silent.EmailVerified)
	assert.Equal(t, "moved.two@verified.example.com", string(said.Email.Value))
	assert.True(t, said.EmailVerified)
}

// What an item says is about the address it names. When the Contact keeps another one, because the
// item found it by its phone or another Contact holds the address, the word touches neither fact.
func TestExternalUpsertSaysNothingOfAnAddressTheContactDoesNotTake(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	byPhone := upsertOne(t, c, &externalapi.UpsertContactInput{
		Phone: externalapi.NewOptNilString(fixtures.ContactReplace1Phone), Email: externalapi.NewOptNilEmailAddress("another@verified.example.com"),
		EmailVerified: externalapi.NewOptBool(true),
	})
	taken := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("address-1"), Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAddress2OtherEmail),
		EmailVerified: externalapi.NewOptBool(true),
	})
	foundByPhone := readContact(t, c, fixtures.ContactReplace1ID)
	refusedKey := readContact(t, c, fixtures.ContactAddress1ID)
	holder := readContact(t, c, fixtures.ContactAddress2OtherID)

	assert.Equal(t, externalapi.ContactBatchStatusUpdated, byPhone.Status)
	assert.Equal(t, fixtures.ContactReplace1Email, string(foundByPhone.Email.Value))
	assert.False(t, foundByPhone.EmailVerified)
	assert.Equal(t, []externalapi.ContactBatchWarning{externalapi.ContactBatchWarningKeysNameTwoContacts}, taken.Warnings)
	assert.Equal(t, fixtures.ContactAddress1Email, string(refusedKey.Email.Value))
	assert.False(t, refusedKey.EmailVerified)
	assert.False(t, holder.EmailVerified)
}

// Consent and a Verified address are two facts: neither records the other, and one item may carry both.
func TestExternalConsentVerifiesNoAddressAndAVerifiedAddressIsNoConsent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ConfirmationsCreate(t.Context(), &externalapi.CreateConfirmationInput{
		Channel: externalapi.ConsentChannelEmail, Destination: fixtures.ContactAliceEmail,
		Wording: "Send me the newsletter", Source: "old platform", Brand: "Acme",
	}, externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactBobEmail), EmailConsent: emailConsentAt(time.Time{}),
	})
	upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactCarolEmail), EmailVerified: externalapi.NewOptBool(true),
	})
	upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("both@example.com"), EmailVerified: externalapi.NewOptBool(true), EmailConsent: emailConsentAt(time.Time{}),
	})
	facts := func(address string) []any {
		doc := exportOf(t, env, address)
		return append([]any{!doc.Contact.EmailVerifiedAt.Null}, lo.Map(doc.Confirmations, func(c externalapi.ContactExportConfirmation, _ int) any { return c.Provenance })...)
	}

	confirmed, consented, verified, both := facts(fixtures.ContactAliceEmail), facts(fixtures.ContactBobEmail), facts(fixtures.ContactCarolEmail), facts("both@example.com")
	assert.Equal(t, []any{false, "imported"}, confirmed)
	assert.Equal(t, []any{false, "imported"}, consented)
	assert.Equal(t, []any{true}, verified)
	assert.Equal(t, []any{true, "imported"}, both)
}

func TestExternalDataExportSaysHowAndWhenTheAddressWasVerified(t *testing.T) {
	env := testhelper.Setup(t)

	verified := starkExport(t, env, fixtures.ContactVerified1Email)
	unverified := starkExport(t, env, fixtures.ContactStarkMoverEmail)

	assert.Equal(t, fixtureVerifiedAt, time.Time(verified.EmailVerifiedAt.Value).UTC())
	assert.Equal(t, externalapi.NewNilEmailVerifiedVia(externalapi.EmailVerifiedViaServer), verified.EmailVerifiedVia)
	assert.True(t, unverified.EmailVerifiedAt.Null)
	assert.True(t, unverified.EmailVerifiedVia.Null)
}

// pressConfirm is the person's press of Confirm on the page of a confirmation link.
func pressConfirm(t *testing.T, env *testhelper.TestEnv, link linktarget.Confirmation) {
	t.Helper()
	url, err := env.Tracker.ConfirmURL(link)
	require.NoError(t, err)
	token, err := lo.Nth(confirmToken.FindStringSubmatch(url), 1)
	require.NoError(t, err)
	// test writes: the press of Confirm is the operation under test
	err = env.SiteAnonymous(t).SitePublicConfirmationsPerform(t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: token})
	require.NoError(t, err)
}

// An address the person confirmed in a Captured message is a Verified address for captured sends alone
// (ADR 0058, ADR 0428): the API answers that it is not verified, the data export says how it was, and
// the word of the customer's server takes its place.
func TestExternalReadsAnAddressConfirmedInACapturedMessageAsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	id := int64(fixtures.ContactStarkMoverID)
	address := string(readContact(t, c, id).Email.Value)

	pressConfirm(t, env, linktarget.Confirmation{Destination: address, WorkspaceID: fixtures.StarkID, ContactID: id, Captured: true})
	captured, exported := readContact(t, c, id), starkExport(t, env, address)
	// test writes: the server's word is what takes the captured one's place
	verified, err := updateContact(t, c, id, &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(address)), EmailVerified: externalapi.NewOptBool(true),
	})
	require.NoError(t, err)
	exportedAfter := starkExport(t, env, address)

	assert.False(t, captured.EmailVerified)
	assert.Equal(t, externalapi.EmailVerifiedViaPerson, exported.EmailVerifiedVia.Value)
	assert.True(t, exported.EmailVerifiedCaptured)
	assert.True(t, verified.Response.EmailVerified)
	assert.Equal(t, externalapi.EmailVerifiedViaServer, exportedAfter.EmailVerifiedVia.Value)
	assert.False(t, exportedAfter.EmailVerifiedCaptured)
}
