package collect_test

import (
	"maps"
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// The Verified address of an Identify (ADR 0428): an Identity token says it, a browser cannot.

// starkToken is an Identity token Stark's server signs, good for an hour.
func starkToken(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	if _, ok := claims["exp"]; !ok {
		claims["exp"] = time.Now().Add(time.Hour).Unix()
	}
	return signed(t, fixtures.IdentitySecretStarkSecret, claims)
}

// identifyStark sends an Identify with Stark's collect key, proven when token is given.
func identifyStark(t *testing.T, env *testhelper.TestEnv, token string, in collectapi.CollectIdentifyInput) error {
	t.Helper()
	in.VisitorID = "dev-verified"
	if token != "" {
		in.IdentityToken = collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token))
	}
	// test writes: the Identify is the operation under test of every caller: they assert what it says of the address
	return env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), &in)
}

// identifiedStark is identifyStark of an Identify that is stored.
func identifiedStark(t *testing.T, env *testhelper.TestEnv, token string, in collectapi.CollectIdentifyInput) {
	t.Helper()
	err := identifyStark(t, env, token, in)
	require.NoError(t, err)
}

// saysVerified is the traits of an Identify that say the address is verified, or is not.
func saysVerified(said string) collectapi.OptNilJSONObject {
	return collectapi.NewOptNilJSONObject(collectapi.JSONObject{"emailVerified": jx.Raw(said)})
}

func starkByEmail(t *testing.T, env *testhelper.TestEnv, address string) *ent.Contact {
	t.Helper()
	c, err := env.DB.Scoped(fixtures.StarkID).Contact().Query().Where(contact.Email(emailaddress.Address(address))).Only(t.Context())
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

			identifiedStark(t, env, starkToken(t, tc.claims), collectapi.CollectIdentifyInput{})

			assertVerifiedByServer(t, env, tc.address)
		})
	}
}

func TestAnIdentityTokenTakesTheWordBackAndOtherwiseLeavesTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	claims := jwt.MapClaims{"sub": "verified-1", "email": fixtures.ContactVerified1Email}

	identifiedStark(t, env, starkToken(t, claims), collectapi.CollectIdentifyInput{})
	assertVerifiedByServer(t, env, fixtures.ContactVerified1Email)

	claims["emailVerified"] = false
	identifiedStark(t, env, starkToken(t, claims), collectapi.CollectIdentifyInput{})
	assertNotVerified(t, env, fixtures.ContactVerified1Email)
}

// The token's word is about the address the token carries: one that carries none says nothing of
// the address the Contact holds.
func TestAnIdentityTokenWithoutAnEmailSaysNothingOfTheAddress(t *testing.T) {
	env := testhelper.Setup(t)

	for subject, said := range map[string]bool{"mover-1": true, "verified-1": false} {
		token := starkToken(t, jwt.MapClaims{"sub": subject, "emailVerified": said})
		identifiedStark(t, env, token, collectapi.CollectIdentifyInput{})
	}

	assertNotVerified(t, env, fixtures.ContactStarkMoverEmail)
	assertVerifiedByServer(t, env, fixtures.ContactVerified1Email)
}

// A trait sent beside an Identity token, outside it, is still a browser's word.
func TestATraitBesideAnIdentityTokenVerifiesNothingAndTakesNothingBack(t *testing.T) {
	env := testhelper.Setup(t)

	mover := starkToken(t, jwt.MapClaims{"sub": "mover-1", "email": fixtures.ContactStarkMoverEmail})
	identifiedStark(t, env, mover, collectapi.CollectIdentifyInput{Traits: saysVerified("true")})
	verified := starkToken(t, jwt.MapClaims{"sub": "verified-1", "email": fixtures.ContactVerified1Email})
	identifiedStark(t, env, verified, collectapi.CollectIdentifyInput{Traits: saysVerified("false")})

	assertNotVerified(t, env, fixtures.ContactStarkMoverEmail)
	assertVerifiedByServer(t, env, fixtures.ContactVerified1Email)
}

func TestTheTokensWordIsAboutTheTokensAddressNotTheTraits(t *testing.T) {
	env := testhelper.Setup(t)
	token := starkToken(t, jwt.MapClaims{"sub": "mover-1", "email": fixtures.ContactStarkMoverEmail, "emailVerified": true})

	identifiedStark(t, env, token, collectapi.CollectIdentifyInput{
		Traits: collectapi.NewOptNilJSONObject(collectapi.JSONObject{"email": jx.Raw(`"other@verified.example.com"`)}),
	})

	assertVerifiedByServer(t, env, fixtures.ContactStarkMoverEmail)
}

func TestAnIdentityTokenThatDoesNotVerifyVerifiesNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	claims := func(extra jwt.MapClaims) jwt.MapClaims {
		out := jwt.MapClaims{"email": fixtures.ContactStarkMoverEmail, "emailVerified": true, "exp": time.Now().Add(time.Hour).Unix()}
		maps.Copy(out, extra)
		return out
	}

	for name, token := range map[string]string{
		"expired":        starkToken(t, claims(jwt.MapClaims{"exp": time.Now().Add(-time.Hour).Unix()})),
		"another secret": signed(t, "idsec_another", claims(nil)),
		// A claim of another type refuses the token, as an email that is no text does.
		"a text":   starkToken(t, claims(jwt.MapClaims{"emailVerified": "true"})),
		"a number": starkToken(t, claims(jwt.MapClaims{"emailVerified": 1})),
	} {
		err := identifyStark(t, env, token, collectapi.CollectIdentifyInput{})
		testhelper.CollectRefusal(t, err, http.StatusBadRequest, name)
	}

	assertNotVerified(t, env, fixtures.ContactStarkMoverEmail)
}

// The collect key is public: a claim's word of the address is ignored, true or false.
func TestAClaimSaysNothingOfTheAddress(t *testing.T) {
	env := testhelper.Setup(t)

	for address, said := range map[string]string{
		"claimed@verified.example.com":  "true", // a new Contact
		fixtures.ContactStarkMoverEmail: "true",
		fixtures.ContactVerified1Email:  "false",
	} {
		identifiedStark(t, env, "", collectapi.CollectIdentifyInput{
			Email: collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(address)), Traits: saysVerified(said),
		})
	}

	assertNotVerified(t, env, "claimed@verified.example.com")
	claimed := starkByEmail(t, env, "claimed@verified.example.com")
	assert.NotContains(t, claimed.CustomFields, "emailVerified")
	assertNotVerified(t, env, fixtures.ContactStarkMoverEmail)
	assertVerifiedByServer(t, env, fixtures.ContactVerified1Email)
}

// Whichever of a claim and the server's word comes first, the address ends as the server said.
func TestTheOrderOfAClaimAndTheServersWordDoesNotChangeTheAddress(t *testing.T) {
	const address = "order@verified.example.com"
	claim := collectapi.CollectIdentifyInput{Email: collectapi.NewOptNilEmailAddress(address), Traits: saysVerified("false")}
	for name, serverAt := range map[string]int{"the claim first": 1, "the server first": 0} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			// The server's Identify carries a token and nothing else; the other one is the claim.
			tokens := []string{"", ""}
			inputs := []collectapi.CollectIdentifyInput{claim, claim}
			tokens[serverAt] = starkToken(t, jwt.MapClaims{"email": address, "emailVerified": true})
			inputs[serverAt] = collectapi.CollectIdentifyInput{}

			for i := range inputs {
				identifiedStark(t, env, tokens[i], inputs[i])
			}

			assertVerifiedByServer(t, env, address)
		})
	}
}
