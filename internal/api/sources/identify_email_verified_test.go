package sources_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// The Verified address of an Event source's Identify (ADR 0428): a server-only one says it in its
// traits. Stark's Segment source is not server-only and its RudderStack one is (fixtures).

func starkByEmail(t *testing.T, env *testhelper.TestEnv, address string) *ent.Contact {
	t.Helper()
	c, err := scoped.New(env.DB, fixtures.StarkID).Contact().Query().Where(contact.Email(emailaddress.Address(address))).Only(t.Context())
	require.NoError(t, err)
	return c
}

func assertVerifiedByServer(t *testing.T, env *testhelper.TestEnv, address string) {
	t.Helper()
	c := starkByEmail(t, env, address)
	assert.NotNil(t, c.EmailVerifiedAt)
	assert.Equal(t, new(emailverifiedvia.Server), c.EmailVerifiedVia)
}

func assertNotVerified(t *testing.T, env *testhelper.TestEnv, address string) {
	t.Helper()
	c := starkByEmail(t, env, address)
	assert.Nil(t, c.EmailVerifiedAt)
	assert.Nil(t, c.EmailVerifiedVia)
}

// assertNoVerifiedCustomField checks that the trait became no Custom field.
func assertNoVerifiedCustomField(t *testing.T, env *testhelper.TestEnv, c *ent.Contact) {
	t.Helper()
	assert.NotContains(t, c.CustomFields, "emailVerified")
	declared, err := scoped.New(env.DB, fixtures.StarkID).CustomField().Query().Where(customfield.Key("emailVerified")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, declared)
}

func TestAServerOnlyIdentifyVerifiesTheAddressFromItsTraits(t *testing.T) {
	for name, tc := range map[string]struct {
		userID, address string
		traits          map[string]any
	}{
		"a new Contact": {
			userID: "new-1", address: "new@stark.test",
			traits: map[string]any{"email": "new@stark.test", "emailVerified": true},
		},
		"a known one": {
			userID: "mover-1", address: fixtures.ContactStarkMoverEmail,
			traits: map[string]any{"email": fixtures.ContactStarkMoverEmail, "emailVerified": true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t, mailAt(t, "stark.test"))

			deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, tc.userID, map[string]any{"traits": tc.traits})})

			assertVerifiedByServer(t, env, tc.address)
			c := starkByEmail(t, env, tc.address)
			assertNoVerifiedCustomField(t, env, c)
		})
	}
}

func TestAServerOnlyIdentifyTakesTheWordBack(t *testing.T) {
	env := setup(t, mailAt(t, "verified.example.com"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "verified-1", map[string]any{"traits": map[string]any{"emailVerified": false}})})

	assertNotVerified(t, env, fixtures.ContactVerified1Email)
}

func TestAPublicKeyIdentifySaysNothingOfTheAddress(t *testing.T) {
	for name, tc := range map[string]struct {
		userID, address string
		said            bool
		via             *emailverifiedvia.Via
	}{
		"a new Contact":       {userID: "new-1", address: "new@stark.test", said: true},
		"a known one":         {userID: "mover-1", address: fixtures.ContactStarkMoverEmail, said: true},
		"a verified one kept": {userID: "verified-1", address: fixtures.ContactVerified1Email, said: false, via: new(emailverifiedvia.Server)},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t, mailAt(t, "stark.test", "verified.example.com"))

			deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, tc.userID, map[string]any{
				"traits": map[string]any{"email": tc.address, "emailVerified": tc.said},
			})})

			c := starkByEmail(t, env, tc.address)
			assert.Equal(t, tc.via, c.EmailVerifiedVia)
			assertNoVerifiedCustomField(t, env, c)
		})
	}
}

// A write verifies only the address it names: a word with no email trait beside it verifies nothing,
// and Live Events says so.
func TestAServerOnlyIdentifyVerifiesNoAddressItDoesNotName(t *testing.T) {
	env := setup(t)

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "mover-1", map[string]any{"traits": map[string]any{"emailVerified": true}})})

	assertNotVerified(t, env, fixtures.ContactStarkMoverEmail)
	attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("mover-1")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "Stored, with a warning: emailVerified left out: got true, expected an email trait beside it", attempt.Reason)
}

// Whichever of a claim and the server's word comes first, the address the claim brought is not the
// one the server spoke of.
//
// request sequence: the order of a claim and the server's word is the rule under test.
func TestAServerOnlyIdentifyNamingNoAddressVerifiesNoClaimedOne(t *testing.T) {
	const address = "claimed@stark.test"
	claim := delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, "claimed-1", map[string]any{"traits": map[string]any{"email": address}})}
	server := delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "claimed-1", map[string]any{"traits": map[string]any{"emailVerified": true}})}
	for name, order := range map[string][]delivery{
		"the claim first":  {claim, server},
		"the server first": {server, claim},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t, mailAt(t, "stark.test"))

			for _, d := range order {
				deliverOK(t, env, d)
			}

			c := starkContact(t, env, "claimed-1")
			assert.Nil(t, c.EmailVerifiedAt)
		})
	}
}

// A platform drops a 4xx for good: a word about no address is left out, not a refusal.
func TestAServerOnlyIdentifyOfAPersonWithoutAnAddressIsStored(t *testing.T) {
	env := setup(t)

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "no-address", map[string]any{"traits": map[string]any{"emailVerified": true, "firstName": "Nemo"}})})

	c := starkContact(t, env, "no-address")
	assert.Equal(t, new("Nemo"), c.FirstName)
	assert.Nil(t, c.EmailVerifiedAt)
}

// The word is about the address the message names: one that is left out takes it along, and the
// address the Contact holds is not verified by it.
func TestAServerOnlyIdentifyWhoseNewAddressIsLeftOutVerifiesNoOther(t *testing.T) {
	for name, address := range map[string]any{
		"a domain without mail":     "new@nowhere.test",
		"another Contact's address": fixtures.ContactStarkManualEmail,
		"no text":                   42,
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t, mailAt(t, "stark.test"))

			deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "mover-1", map[string]any{"traits": map[string]any{"email": address, "emailVerified": true}})})

			assertNotVerified(t, env, fixtures.ContactStarkMoverEmail)
		})
	}
}

func TestAnEmailVerifiedTraitThatIsNoBooleanVerifiesNothingAndLiveEventsSaysSo(t *testing.T) {
	env := setup(t, mailAt(t, "stark.test"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "mover-1", map[string]any{"traits": map[string]any{"emailVerified": "true"}})})

	assertNotVerified(t, env, fixtures.ContactStarkMoverEmail)
	c := starkByEmail(t, env, fixtures.ContactStarkMoverEmail)
	assertNoVerifiedCustomField(t, env, c)
	attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("mover-1")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, `Stored, with a warning: emailVerified left out: got "true", expected true or false`, attempt.Reason)
	assert.Equal(t, map[string]any{"emailVerified": "true"}, attempt.Payload["traits"])
}
