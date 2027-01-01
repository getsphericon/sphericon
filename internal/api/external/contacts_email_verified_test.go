package external_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The Verified address of the external API (ADR 0428): what a write says of a Contact's email
// address, and what the next read answers.

// fixtureVerifiedAt is when the address of the fixture Contacts with a Verified address was verified.
var fixtureVerifiedAt = time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)

// storedContact is the Contact's row.
func storedContact(t *testing.T, env *testhelper.TestEnv, id int64) *ent.Contact {
	t.Helper()
	row, err := env.Unscoped.Contact.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// starkAddresses are Stark's Contacts: which address each holds and when it was verified.
func starkAddresses(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	rows, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.StarkID)).Order(contact.ByID()).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(c *ent.Contact, _ int) string {
		return fmt.Sprint(c.ID, " ", lo.FromPtr(c.Email), " ", lo.FromPtr(c.EmailVerifiedAt).UTC())
	})
}

// updateContact patches the Contact at its present revision.
func updateContact(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client, id int64, in *externalapi.UpdateContactInput) (*externalapi.ContactResourceHeaders, error) {
	t.Helper()
	revision := env.ContactRevision(t.Context(), t, id)
	// test writes: the update is the operation under test: every caller asserts what it answers
	return c.ContactsUpdate(t.Context(), in, externalapi.ContactsUpdateParams{ContactID: entityIDString(id), IfMatch: testhelper.ETag(revision)})
}

// starkExport is the data export of the Contact of Stark that holds address.
func starkExport(t *testing.T, env *testhelper.TestEnv, address string) externalapi.ContactExportContact {
	t.Helper()
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.StarkID, apitokens.ScopeContactsExport))
	return exportWith(t, reader, address).Contact
}

func namedAddress(address string, verified bool) (externalapi.OptNilEmailAddress, externalapi.OptBool) {
	return externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(address)), externalapi.NewOptBool(verified)
}

func TestExternalCreateVerifiesTheAddressOnlyWhenItSaysSo(t *testing.T) {
	for name, tc := range map[string]struct {
		said externalapi.OptBool
		want bool
	}{
		"silent":   {externalapi.OptBool{}, false},
		"denied":   {externalapi.NewOptBool(false), false},
		"verified": {externalapi.NewOptBool(true), true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)
			form := &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("new@verified.example.com"), EmailVerified: tc.said}

			created, err := c.ContactsCreate(t.Context(), form, externalapi.ContactsCreateParams{})

			require.NoError(t, err)
			assert.Equal(t, tc.want, created.Response.EmailVerified)
			stored := storedContact(t, env, testhelper.Key(created.Response.ID))
			assert.Equal(t, tc.want, stored.EmailVerifiedAt != nil)
		})
	}
}

func TestExternalUpdateVerifiesTakesBackAndOtherwiseLeavesTheAddress(t *testing.T) {
	email, yes := namedAddress(fixtures.ContactStarkMoverEmail, true)
	for name, tc := range map[string]struct {
		id   int64
		form externalapi.UpdateContactInput
		want bool
	}{
		"verifies":                  {fixtures.ContactStarkMoverID, externalapi.UpdateContactInput{Email: email, EmailVerified: yes}, true},
		"leaving it out keeps it":   {fixtures.ContactVerified1ID, externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Moved")}, true},
		"false takes the word back": {fixtures.ContactVerified2ID, externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(false)}, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)

			updated, err := updateContact(t, env, c, tc.id, &tc.form)

			require.NoError(t, err)
			assert.Equal(t, tc.want, updated.Response.EmailVerified)
			stored := storedContact(t, env, tc.id)
			assert.Equal(t, tc.want, stored.EmailVerifiedAt != nil)
		})
	}
}

func TestExternalBatchVerifiesTakesBackAndOtherwiseLeavesTheAddress(t *testing.T) {
	for name, tc := range map[string]struct {
		item externalapi.UpsertContactInput
		want bool
	}{
		"verifies": {externalapi.UpsertContactInput{
			SubjectID: externalapi.NewOptNilString("replace-1"), Email: externalapi.NewOptNilEmailAddress(fixtures.ContactReplace1Email),
			EmailVerified: externalapi.NewOptBool(true),
		}, true},
		"leaving it out keeps it": {externalapi.UpsertContactInput{
			SubjectID: externalapi.NewOptNilString("verified-1"), FirstName: externalapi.NewOptNilContactName("One"),
		}, true},
		"false takes the word back": {externalapi.UpsertContactInput{
			Email: externalapi.NewOptNilEmailAddress(fixtures.ContactVerified2Email), EmailVerified: externalapi.NewOptBool(false),
		}, false},
		"a silent new Contact": {externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress("silent@verified.example.com")}, false},
		"a verified new Contact": {externalapi.UpsertContactInput{
			Email: externalapi.NewOptNilEmailAddress("said@verified.example.com"), EmailVerified: externalapi.NewOptBool(true),
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)

			result := upsertOne(t, c, &tc.item)

			stored := storedContact(t, env, testhelper.Key(result.ContactID.Value))
			assert.Equal(t, tc.want, stored.EmailVerifiedAt != nil)
		})
	}
}

// Saying it again is no news: the Contact keeps how and when its address was first verified, and an
// item that says nothing else leaves the row alone.
func TestExternalVerifyingAVerifiedAddressAgainKeepsWhenItWasVerified(t *testing.T) {
	t.Run("an upsert item", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := relocationClient(t, env)
		before := storedContact(t, env, fixtures.ContactVerified1ID)

		upsertOne(t, c, &externalapi.UpsertContactInput{
			SubjectID: externalapi.NewOptNilString("verified-1"), Email: externalapi.NewOptNilEmailAddress(fixtures.ContactVerified1Email),
			EmailVerified: externalapi.NewOptBool(true),
		})

		stored := storedContact(t, env, fixtures.ContactVerified1ID)
		assert.Equal(t, before.Revision, stored.Revision)
		assert.Equal(t, fixtureVerifiedAt, stored.EmailVerifiedAt.UTC())
	})
	t.Run("an update", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := relocationClient(t, env)
		email, yes := namedAddress(fixtures.ContactVerified1Email, true)

		_, err := updateContact(t, env, c, fixtures.ContactVerified1ID, &externalapi.UpdateContactInput{Email: email, EmailVerified: yes})

		require.NoError(t, err)
		stored := storedContact(t, env, fixtures.ContactVerified1ID)
		assert.Equal(t, fixtureVerifiedAt, stored.EmailVerifiedAt.UTC())
	})
}

// updateRefusal sends the update and returns the refused fields.
func updateRefusal(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client, id int64, in externalapi.UpdateContactInput) map[string][]string {
	t.Helper()
	_, err := updateContact(t, env, c, id, &in)
	return testhelper.FieldDetails(testhelper.ExternalRefusal(t, err, http.StatusBadRequest).Errors)
}

// itemRefusal upserts the item, which must fail, and returns its refused fields.
func itemRefusal(t *testing.T, c *externalapi.Client, in *externalapi.UpsertContactInput) map[string][]string {
	t.Helper()
	result := upsertOne(t, c, in)
	require.Equal(t, externalapi.ContactBatchStatusFailed, result.Status)
	return testhelper.FieldDetails(result.Error.Value.Errors)
}

// A write verifies only the address it names: `true` alone is refused, also for a Contact that holds
// one, and a Contact without an address has none to take the word back of.
func TestExternalEmailVerifiedWithoutAnAddressIsRefusedOnTheField(t *testing.T) {
	const noAddress = "the contact has no email"
	const unnamed = "send the email address it verifies beside it"
	yes := externalapi.NewOptBool(true)
	for name, tc := range map[string]struct {
		send          func(*testing.T, *testhelper.TestEnv, *externalapi.Client) map[string][]string
		field, detail string
	}{
		"a create": {func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) map[string][]string {
			t.Helper()
			_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
				SubjectID: externalapi.NewOptNilString("no-address"), EmailVerified: yes,
			}, externalapi.ContactsCreateParams{})
			return testhelper.FieldDetails(testhelper.ExternalRefusal(t, err, http.StatusBadRequest).Errors)
		}, "/emailVerified", unnamed},
		"an update of a Contact without one": {func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) map[string][]string {
			t.Helper()
			return updateRefusal(t, env, c, fixtures.ContactStarkPhoneOnlyID, externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(false)})
		}, "/emailVerified", noAddress,
		},
		"an update that clears it": {func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) map[string][]string {
			t.Helper()
			return updateRefusal(t, env, c, fixtures.ContactVerified1ID, externalapi.UpdateContactInput{Email: externalapi.OptNilEmailAddress{Set: true, Null: true}, EmailVerified: yes})
		}, "/emailVerified", unnamed,
		},
		"an update of a Contact that holds one": {func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) map[string][]string {
			t.Helper()
			return updateRefusal(t, env, c, fixtures.ContactStarkMoverID, externalapi.UpdateContactInput{EmailVerified: yes})
		}, "/emailVerified", unnamed,
		},
		"an item found by phone": {func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) map[string][]string {
			t.Helper()
			return itemRefusal(t, c, &externalapi.UpsertContactInput{Phone: externalapi.NewOptNilString(fixtures.ContactStarkPhoneOnlyPhone), EmailVerified: yes})
		}, "/contacts/0/emailVerified", unnamed,
		},
		"an item of a new Contact": {func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) map[string][]string {
			t.Helper()
			return itemRefusal(t, c, &externalapi.UpsertContactInput{SubjectID: externalapi.NewOptNilString("no-address"), EmailVerified: yes})
		}, "/contacts/0/emailVerified", unnamed,
		},
		"an item of a Contact that holds one": {func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) map[string][]string {
			t.Helper()
			return itemRefusal(t, c, &externalapi.UpsertContactInput{SubjectID: externalapi.NewOptNilString("mover-1"), EmailVerified: yes})
		}, "/contacts/0/emailVerified", unnamed,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)
			before := starkAddresses(t, env)

			refused := tc.send(t, env, c)

			assert.Equal(t, map[string][]string{tc.field: {tc.detail}}, refused)
			after := starkAddresses(t, env)
			assert.Equal(t, before, after, "nothing stored")
		})
	}
}

// Taking the word back only makes things stricter, so it needs no address.
func TestExternalFalseWithoutAnAddressTakesTheWordBack(t *testing.T) {
	t.Run("an update", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := relocationClient(t, env)

		updated, err := updateContact(t, env, c, fixtures.ContactVerified1ID, &externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(false)})

		require.NoError(t, err)
		assert.False(t, updated.Response.EmailVerified)
		stored := storedContact(t, env, fixtures.ContactVerified1ID)
		assert.Nil(t, stored.EmailVerifiedAt)
	})
	t.Run("an upsert item", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := relocationClient(t, env)

		upsertOne(t, c, &externalapi.UpsertContactInput{SubjectID: externalapi.NewOptNilString("verified-2"), EmailVerified: externalapi.NewOptBool(false)})

		stored := storedContact(t, env, fixtures.ContactVerified2ID)
		assert.Nil(t, stored.EmailVerifiedAt)
	})
}

// peopleDeskContacts writes PeopleDesk's Contacts, whose claimed and unclaimed subjects are fixtures.
func peopleDeskContacts(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, peopleDeskWriter(t, env))
}

// Whichever of a claim and a write of the server that names no address comes first, the claimed address
// is not verified: here the claim has come, and the server's upsert item names no address.
func TestExternalBatchNamingNoAddressVerifiesNoClaimedOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := peopleDeskContacts(t, env)

	server := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("claimed-kept"), EmailVerified: externalapi.NewOptBool(true),
	})

	assert.Equal(t, externalapi.ContactBatchStatusFailed, server.Status)
	claimed := storedContact(t, env, fixtures.ContactPeopleDeskClaimedID)
	assert.Nil(t, claimed.EmailVerifiedAt)
}

// The same in the other order: the server made the Contact without an address, and the claim comes.
func TestExternalAClaimOfAContactTheServerMadeIsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.CollectWithKey(t, fixtures.PeopleDeskCollectKey)

	// test writes: the claim is the operation under test
	err := browser.CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: "dev-claim", SubjectID: collectapi.NewOptNilIdentifySubjectID("claimed-later"),
		Email: collectapi.NewOptNilEmailAddress("later@peopledesk.test"),
	})

	require.NoError(t, err)
	claimed := storedContact(t, env, fixtures.ContactPeopleDeskNoAddressID)
	assert.Nil(t, claimed.Email, "a claimed address is not written onto a Contact that exists (ADR 0171)")
	assert.Nil(t, claimed.EmailVerifiedAt)
}

// The same of an update, on a Contact with a claimed address.
func TestExternalUpdateAfterAClaimNamingNoAddressVerifiesNoClaimedOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := peopleDeskContacts(t, env)

	_, err := updateContact(t, env, c, fixtures.ContactPeopleDeskClaimedID, &externalapi.UpdateContactInput{EmailVerified: externalapi.NewOptBool(true)})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored := storedContact(t, env, fixtures.ContactPeopleDeskClaimedID)
	assert.Nil(t, stored.EmailVerifiedAt)
}

func TestExternalUpdateToANewAddressLeavesItUnverifiedUnlessItSaysSo(t *testing.T) {
	for name, tc := range map[string]struct {
		id   int64
		said externalapi.OptBool
		want bool
	}{
		"silent":   {fixtures.ContactVerified1ID, externalapi.OptBool{}, false},
		"verified": {fixtures.ContactVerified2ID, externalapi.NewOptBool(true), true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)

			updated, err := updateContact(t, env, c, tc.id, &externalapi.UpdateContactInput{
				Email: externalapi.NewOptNilEmailAddress("moved@verified.example.com"), EmailVerified: tc.said,
			})

			require.NoError(t, err)
			assert.Equal(t, tc.want, updated.Response.EmailVerified)
			stored := storedContact(t, env, tc.id)
			// A new address that is verified was verified now, not when the old one was.
			assert.Equal(t, tc.want, lo.FromPtr(stored.EmailVerifiedAt).After(fixtureVerifiedAt))
			assert.Equal(t, tc.want, stored.EmailVerifiedAt != nil)
		})
	}
}

// An address in another letter case is the same address, so the fact stays as it is.
func TestExternalTheSameAddressInAnotherLetterCaseStaysVerified(t *testing.T) {
	t.Run("an update", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := relocationClient(t, env)

		updated, err := updateContact(t, env, c, fixtures.ContactVerified1ID, &externalapi.UpdateContactInput{
			Email: externalapi.NewOptNilEmailAddress("One@Verified.Example.com"),
		})

		require.NoError(t, err)
		assert.True(t, updated.Response.EmailVerified)
		stored := storedContact(t, env, fixtures.ContactVerified1ID)
		assert.Equal(t, fixtureVerifiedAt, stored.EmailVerifiedAt.UTC())
	})
	t.Run("an upsert item", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := relocationClient(t, env)

		upsertOne(t, c, &externalapi.UpsertContactInput{
			SubjectID: externalapi.NewOptNilString("verified-2"), Email: externalapi.NewOptNilEmailAddress("TWO@verified.example.com"),
		})

		stored := storedContact(t, env, fixtures.ContactVerified2ID)
		assert.Equal(t, fixtureVerifiedAt, stored.EmailVerifiedAt.UTC())
	})
}

func TestExternalUpsertToANewAddressLeavesItUnverifiedUnlessItSaysSo(t *testing.T) {
	for name, tc := range map[string]struct {
		subject string
		id      int64
		said    externalapi.OptBool
		want    bool
	}{
		"silent":   {"verified-1", fixtures.ContactVerified1ID, externalapi.OptBool{}, false},
		"verified": {"verified-2", fixtures.ContactVerified2ID, externalapi.NewOptBool(true), true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)

			upsertOne(t, c, &externalapi.UpsertContactInput{
				SubjectID: externalapi.NewOptNilString(tc.subject), Email: externalapi.NewOptNilEmailAddress("moved@verified.example.com"),
				EmailVerified: tc.said,
			})

			stored := storedContact(t, env, tc.id)
			assert.Equal(t, "moved@verified.example.com", stored.Email.String())
			assert.Equal(t, tc.want, stored.EmailVerifiedAt != nil)
		})
	}
}

// What an item says is about the address it names. When the Contact keeps another one, because the
// item found it by its phone or another Contact holds the address, the word touches neither fact.
func TestExternalUpsertSaysNothingOfAnAddressTheContactDoesNotTake(t *testing.T) {
	for name, tc := range map[string]struct {
		item     externalapi.UpsertContactInput
		warnings []externalapi.ContactBatchWarning
	}{
		"found by its phone": {
			externalapi.UpsertContactInput{Phone: externalapi.NewOptNilString(fixtures.ContactReplace1Phone), Email: externalapi.NewOptNilEmailAddress("another@verified.example.com")},
			nil,
		},
		"another Contact holds the address": {
			externalapi.UpsertContactInput{SubjectID: externalapi.NewOptNilString("address-1"), Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAddress2OtherEmail)},
			[]externalapi.ContactBatchWarning{externalapi.ContactBatchWarningKeysNameTwoContacts},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)
			before := starkAddresses(t, env)
			item := tc.item
			item.EmailVerified = externalapi.NewOptBool(true)

			result := upsertOne(t, c, &item)

			assert.Equal(t, externalapi.ContactBatchStatusUpdated, result.Status)
			assert.ElementsMatch(t, tc.warnings, result.Warnings)
			after := starkAddresses(t, env)
			assert.Equal(t, before, after, "no address changed and none was verified")
		})
	}
}

// addressFacts are whether the Contact of address in Acme is verified, and the provenances of the
// Confirmations of it.
func addressFacts(t *testing.T, env *testhelper.TestEnv, address string) []any {
	t.Helper()
	row, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email(emailaddress.Address(address))).Only(t.Context())
	require.NoError(t, err)
	confirmations, err := env.Unscoped.Confirmation.Query().
		Where(confirmation.WorkspaceID(fixtures.AcmeID), confirmation.Destination(address)).Order(confirmation.ByID()).All(t.Context())
	require.NoError(t, err)
	return append([]any{row.EmailVerifiedAt != nil},
		lo.Map(confirmations, func(c *ent.Confirmation, _ int) any { return string(c.Provenance) })...)
}

// Consent and a Verified address are two facts: neither records the other, and one item may carry both.
func TestExternalConsentVerifiesNoAddressAndAVerifiedAddressIsNoConsent(t *testing.T) {
	for name, tc := range map[string]struct {
		send    func(*testing.T, *externalapi.Client)
		address string
		want    []any
	}{
		"a recorded Confirmation": {func(t *testing.T, c *externalapi.Client) {
			t.Helper()
			_, err := c.ConfirmationsCreate(t.Context(), &externalapi.CreateConfirmationInput{
				Channel: externalapi.ConsentChannelEmail, Destination: fixtures.ContactTexterEmail,
				Wording: "Send me the newsletter", Source: "old platform", Brand: "Acme",
			}, externalapi.ConfirmationsCreateParams{})
			require.NoError(t, err)
		}, fixtures.ContactTexterEmail, []any{false, "imported"}},
		"an item's consent": {func(t *testing.T, c *externalapi.Client) {
			t.Helper()
			upsertOne(t, c, &externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress("consented@example.com"), EmailConsent: emailConsentAt(time.Time{})})
		}, "consented@example.com", []any{false, "imported"},
		},
		"an item's verified address": {func(t *testing.T, c *externalapi.Client) {
			t.Helper()
			upsertOne(t, c, &externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress("verified@example.com"), EmailVerified: externalapi.NewOptBool(true)})
		}, "verified@example.com", []any{true},
		},
		"an item with both": {func(t *testing.T, c *externalapi.Client) {
			t.Helper()
			upsertOne(t, c, &externalapi.UpsertContactInput{
				Email: externalapi.NewOptNilEmailAddress("both@example.com"), EmailVerified: externalapi.NewOptBool(true), EmailConsent: emailConsentAt(time.Time{}),
			})
		}, "both@example.com", []any{true, "imported"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			tc.send(t, c)

			facts := addressFacts(t, env, tc.address)
			assert.Equal(t, tc.want, facts)
		})
	}
}

func TestExternalDataExportSaysHowAndWhenTheAddressWasVerified(t *testing.T) {
	for name, tc := range map[string]struct {
		address string
		at      externalapi.NilTimestamp
		via     externalapi.NilEmailVerifiedVia
	}{
		"verified": {
			fixtures.ContactVerified1Email, externalapi.NewNilTimestamp(externalapi.Timestamp(fixtureVerifiedAt)),
			externalapi.NewNilEmailVerifiedVia(externalapi.EmailVerifiedViaServer),
		},
		"not verified": {fixtures.ContactStarkMoverEmail, externalapi.NilTimestamp{Null: true}, externalapi.NilEmailVerifiedVia{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			exported := starkExport(t, env, tc.address)

			assert.Equal(t, tc.at.Null, exported.EmailVerifiedAt.Null)
			assert.Equal(t, time.Time(tc.at.Value).UTC(), time.Time(exported.EmailVerifiedAt.Value).UTC())
			assert.Equal(t, tc.via, exported.EmailVerifiedVia)
		})
	}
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
	const address = "captured@peopledesk.test"
	const id = int64(fixtures.ContactPeopleDeskCapturedID)
	client := func(t *testing.T, env *testhelper.TestEnv, scope apitokens.Scope) *externalapi.Client {
		t.Helper()
		return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, scope))
	}
	t.Run("a read", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := client(t, env, apitokens.ScopeContactsRead)

		got, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ContactID: entityIDString(id)})

		require.NoError(t, err)
		assert.False(t, got.Response.EmailVerified)
	})
	t.Run("the data export", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := client(t, env, apitokens.ScopeContactsExport)

		exported := exportWith(t, c, address).Contact

		assert.Equal(t, externalapi.EmailVerifiedViaPerson, exported.EmailVerifiedVia.Value)
		assert.True(t, exported.EmailVerifiedCaptured)
	})
	t.Run("the server's word", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := client(t, env, apitokens.ScopeContactsWrite)
		email, yes := namedAddress(address, true)

		updated, err := updateContact(t, env, c, id, &externalapi.UpdateContactInput{Email: email, EmailVerified: yes})

		require.NoError(t, err)
		assert.True(t, updated.Response.EmailVerified)
		stored := storedContact(t, env, id)
		assert.Equal(t, "server", string(lo.FromPtr(stored.EmailVerifiedVia)))
		assert.False(t, stored.EmailVerifiedCaptured)
	})
}
