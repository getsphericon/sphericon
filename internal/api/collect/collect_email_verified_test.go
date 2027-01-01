package collect_test

import (
	"maps"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// The Verified address of an Identify (ADR 0428): an Identity token says it, a browser cannot.

// saysVerified is the traits of an Identify that say the address is verified, or is not.
func saysVerified(said string) collectapi.OptNilJSONObject {
	return collectapi.NewOptNilJSONObject(collectapi.JSONObject{"emailVerified": jx.Raw(said)})
}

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

func TestAnIdentityTokenThatSaysTheAddressIsVerifiedVerifiesIt(t *testing.T) {
	for name, tc := range map[string]struct {
		address string
		claims  jwt.MapClaims
	}{
		"a new Contact": {
			address: "new@verified.example.com",
			claims:  jwt.MapClaims{"sub": "new-1", "email": "new@verified.example.com", "emailVerified": true},
		},
		"a known one": {
			address: fixtures.ContactStarkMoverEmail,
			claims:  jwt.MapClaims{"sub": "mover-1", "email": fixtures.ContactStarkMoverEmail, "emailVerified": true},
		},
		"a changed address": {
			address: "moved@verified.example.com",
			claims:  jwt.MapClaims{"sub": "mover-1", "email": "moved@verified.example.com", "emailVerified": true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretStarkSecret, tc.claims)

			err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), form)

			require.NoError(t, err)
			assertVerifiedByServer(t, env, tc.address)
		})
	}
}

// ContactVerified1 is an address the server verified earlier.
func TestAnIdentityTokenLeavesAVerifiedAddressItSaysNothingOf(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretStarkSecret, jwt.MapClaims{"sub": "verified-1", "email": fixtures.ContactVerified1Email})

	err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	assertVerifiedByServer(t, env, fixtures.ContactVerified1Email)
}

func TestAnIdentityTokenTakesTheWordBack(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretStarkSecret, jwt.MapClaims{
		"sub": "verified-1", "email": fixtures.ContactVerified1Email, "emailVerified": false,
	})

	err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	assertNotVerified(t, env, fixtures.ContactVerified1Email)
}

// The token's word is about the address the token carries: one that carries none says nothing of
// the address the Contact holds.
func TestAnIdentityTokenWithoutAnEmailSaysNothingOfTheAddress(t *testing.T) {
	for name, tc := range map[string]struct {
		subject, address string
		said, verified   bool
	}{
		"said to be verified":     {subject: "mover-1", address: fixtures.ContactStarkMoverEmail, said: true},
		"said to be not verified": {subject: "verified-1", address: fixtures.ContactVerified1Email, verified: true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretStarkSecret, jwt.MapClaims{"sub": tc.subject, "emailVerified": tc.said})

			err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), form)

			require.NoError(t, err)
			got := starkByEmail(t, env, tc.address)
			assert.Equal(t, tc.verified, got.EmailVerifiedAt != nil)
		})
	}
}

// A trait sent beside an Identity token, outside it, is still a browser's word.
func TestATraitBesideAnIdentityTokenVerifiesNothingAndTakesNothingBack(t *testing.T) {
	for name, tc := range map[string]struct {
		subject, address, trait string
		verified                bool
	}{
		"saying it is verified":     {subject: "mover-1", address: fixtures.ContactStarkMoverEmail, trait: "true"},
		"saying it is not verified": {subject: "verified-1", address: fixtures.ContactVerified1Email, trait: "false", verified: true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretStarkSecret, jwt.MapClaims{"sub": tc.subject, "email": tc.address})
			form.Traits = saysVerified(tc.trait)

			err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), form)

			require.NoError(t, err)
			got := starkByEmail(t, env, tc.address)
			assert.Equal(t, tc.verified, got.EmailVerifiedAt != nil)
		})
	}
}

func TestTheTokensWordIsAboutTheTokensAddressNotTheTraits(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretStarkSecret, jwt.MapClaims{
		"sub": "mover-1", "email": fixtures.ContactStarkMoverEmail, "emailVerified": true,
	})
	form.Traits = collectapi.NewOptNilJSONObject(collectapi.JSONObject{"email": jx.Raw(`"other@verified.example.com"`)})

	err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	assertVerifiedByServer(t, env, fixtures.ContactStarkMoverEmail)
}

func TestAnIdentityTokenThatDoesNotVerifyVerifiesNoAddress(t *testing.T) {
	claims := func(extra jwt.MapClaims) jwt.MapClaims {
		out := jwt.MapClaims{"email": fixtures.ContactStarkMoverEmail, "emailVerified": true, "exp": time.Now().Add(time.Hour).Unix()}
		maps.Copy(out, extra)
		return out
	}
	secret := fixtures.IdentitySecretStarkSecret
	for name, token := range map[string]string{
		"expired":        signed(t, secret, claims(jwt.MapClaims{"exp": time.Now().Add(-time.Hour).Unix()})),
		"another secret": signed(t, "idsec_another", claims(nil)),
		// A claim of another type refuses the token, as an email that is no text does.
		"a text":   signed(t, secret, claims(jwt.MapClaims{"emailVerified": "true"})),
		"a number": signed(t, secret, claims(jwt.MapClaims{"emailVerified": 1})),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeCollectIdentifyForm(gofakeit.New(1))
			form.Email = collectapi.OptNilEmailAddress{}
			form.IdentityToken = collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token))

			err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), form)

			testhelper.CollectRefusal(t, err, http.StatusBadRequest)
			assertNotVerified(t, env, fixtures.ContactStarkMoverEmail)
		})
	}
}

// The collect key is public: a claim's word of the address is ignored, true or false.
func TestAClaimSaysNothingOfTheAddress(t *testing.T) {
	for name, tc := range map[string]struct {
		address, said string
		verified      bool
	}{
		"a new Contact":         {address: "claimed@verified.example.com", said: "true"},
		"an unverified Contact": {address: fixtures.ContactStarkMoverEmail, said: "true"},
		"a verified Contact":    {address: fixtures.ContactVerified1Email, said: "false", verified: true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeCollectIdentifyForm(gofakeit.New(1))
			form.Email = collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(tc.address))
			form.Traits = saysVerified(tc.said)

			err := env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), form)

			require.NoError(t, err)
			got := starkByEmail(t, env, tc.address)
			assert.Equal(t, tc.verified, got.EmailVerifiedAt != nil)
			assert.NotContains(t, got.CustomFields, "emailVerified")
		})
	}
}
