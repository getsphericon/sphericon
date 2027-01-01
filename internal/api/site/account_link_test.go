package site_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	josejwt "github.com/go-jose/go-jose/v4/jwt"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const accountLinkAddress = "https://accounts.example.test/open"

// initechOrganizationID is Initech Group (fixtures/organizations), where Owen owns a Workspace and
// has no role.
const initechOrganizationID = 3

var accountLinkNow = time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

// receiver is the other side of the link: it knows only the address it was given
// and the key set the app publishes, never a shared secret.
type receiver struct{ keys jose.JSONWebKeySet }

// linkClaims is every claim of the token, by name.
type linkClaims map[string]any

// verify checks the token the way a receiver would: signature against the
// published key set, then audience and expiry at the given time.
func (r receiver) verify(token, audience string, at time.Time) (linkClaims, error) {
	parsed, err := josejwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.EdDSA})
	if err != nil {
		return linkClaims{}, err
	}
	keys := r.keys.Key(parsed.Headers[0].KeyID)
	if len(keys) == 0 {
		return linkClaims{}, jose.ErrUnsupportedKeyType
	}
	var std josejwt.Claims
	custom := linkClaims{}
	if err := parsed.Claims(keys[0], &std, &custom); err != nil {
		return linkClaims{}, err
	}
	if err := std.ValidateWithLeeway(josejwt.Expected{AnyAudience: josejwt.Audience{audience}, Time: at}, 0); err != nil {
		return linkClaims{}, err
	}
	return custom, nil
}

// accountLinkSeed is the signing key the Instance is configured with.
var accountLinkSeed = bytes.Repeat([]byte{7}, ed25519.SeedSize)

func accountLinkEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t,
		testhelper.WithClock(func() time.Time { return accountLinkNow }),
		testhelper.WithConfig(func(c *config.Config) {
			c.AccountLinkURL = accountLinkAddress
			c.AccountLinkSigningKey = base64.StdEncoding.EncodeToString(accountLinkSeed)
		}))
}

// accountLinkReceiver knows the public half of the configured key, as the published set gives it
// (TestAccountLinkPublishesThePublicKeyOfItsTokens).
func accountLinkReceiver(t *testing.T) receiver {
	t.Helper()
	public, ok := ed25519.NewKeyFromSeed(accountLinkSeed).Public().(ed25519.PublicKey)
	require.True(t, ok)
	sum := sha256.Sum256(public)
	return receiver{keys: jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
		Key: public, KeyID: hex.EncodeToString(sum[:8]), Algorithm: string(jose.EdDSA), Use: "sig",
	}}}}
}

func mintAccountLink(t *testing.T, env *testhelper.TestEnv, email string, organizationID int64) (*siteapi.SiteAccountLinkResource, error) {
	t.Helper()
	// test writes: minting the account link is the operation under test: every caller asserts the token it carries or its refusal
	return env.SiteActor(t, email).SiteOrganizationsCreateAccountLinkToken(t.Context(), siteapi.SiteOrganizationsCreateAccountLinkTokenParams{OrganizationID: testhelper.EID[siteapi.EntityID](organizationID)})
}

func TestAccountLinkOpensForARoleInTheOrganizationWithAVerifiableToken(t *testing.T) {
	env := accountLinkEnv(t)
	for name, person := range map[string]struct {
		email  string
		userID int
		role   string
	}{
		"an Organization Owner":                    {fixtures.OwnerJohnEmail, fixtures.OwnerJohnID, "owner"},
		"an Organization Owner with no Membership": {fixtures.ProviderOnlyPaxEmail, fixtures.ProviderOnlyPaxID, "owner"},
		"a Billing member":                         {fixtures.ProviderOnlyPiaEmail, fixtures.ProviderOnlyPiaID, "billing_member"},
	} {
		t.Run(name, func(t *testing.T) {
			link, err := mintAccountLink(t, env, person.email, fixtures.AcmeOrganizationID)

			require.NoError(t, err)
			assert.Equal(t, accountLinkAddress, link.URL)
			assert.Equal(t, siteapi.Timestamp(accountLinkNow.Add(2*time.Minute)), link.ExpiresAt)
			claims, err := accountLinkReceiver(t).verify(link.Token, accountLinkAddress, accountLinkNow.Add(time.Minute))
			require.NoError(t, err)
			assert.ElementsMatch(t, []string{"iss", "sub", "aud", "iat", "exp", "jti", "organization_id", "role"}, lo.Keys(claims))
			assert.Equal(t, strconv.Itoa(person.userID), claims["sub"])
			assert.Equal(t, strconv.Itoa(fixtures.AcmeOrganizationID), claims["organization_id"])
			assert.Equal(t, person.role, claims["role"])
		})
	}
}

func TestAccountLinkTokenExpiresAndIsBoundToAudience(t *testing.T) {
	env := accountLinkEnv(t)

	link, err := mintAccountLink(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeOrganizationID)

	require.NoError(t, err)
	_, err = accountLinkReceiver(t).verify(link.Token, accountLinkAddress, accountLinkNow.Add(3*time.Minute))
	require.ErrorIs(t, err, josejwt.ErrExpired)
	_, err = accountLinkReceiver(t).verify(link.Token, "https://other.example.test", accountLinkNow)
	require.ErrorIs(t, err, josejwt.ErrInvalidAudience)
}

// publishedKey is what a receiver reads of a published key: Key holds an ed25519.PublicKey, never a
// private one.
type publishedKey struct {
	Key       any
	ID        string
	Algorithm string
	Use       string
}

// The published set is the receiver's whole knowledge: one public key, under the id the tokens name.
func TestAccountLinkPublishesThePublicKeyOfItsTokens(t *testing.T) {
	env := accountLinkEnv(t)

	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/.well-known/jwks.json", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	var published jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &published))
	keys := lo.Map(published.Keys, func(key jose.JSONWebKey, _ int) publishedKey {
		return publishedKey{Key: key.Key, ID: key.KeyID, Algorithm: key.Algorithm, Use: key.Use}
	})
	receiver := accountLinkReceiver(t).keys.Keys[0]
	assert.Equal(t, []publishedKey{{Key: receiver.Key, ID: receiver.KeyID, Algorithm: "EdDSA", Use: "sig"}}, keys)
}

func TestAccountLinkRefusesAWorkspaceOwnerWithNoOrganizationRole(t *testing.T) {
	env := accountLinkEnv(t)
	for name, organizationID := range map[string]int64{
		"of the Organization of their Workspace": initechOrganizationID,
		"of another Organization":                fixtures.AcmeOrganizationID,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := mintAccountLink(t, env, fixtures.InitechCoOwnerOwenEmail, organizationID)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

// Without the configuration there is no page to open and no key to publish.
func TestAccountLinkIsAbsentWhenNotConfigured(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := mintAccountLink(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeOrganizationID)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestAccountLinkPublishesNoKeyWhenNotConfigured(t *testing.T) {
	env := testhelper.Setup(t)

	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/.well-known/jwks.json", nil))

	assert.NotEqual(t, http.StatusOK, rec.Code)
}

// The User's own answer says, for each Organization they have a role in, whether it has a Billing page.
func TestAccountLinkIsOfferedInTheUsersOwnAnswer(t *testing.T) {
	configured := func(t *testing.T) *testhelper.TestEnv { t.Helper(); return accountLinkEnv(t) }
	absent := func(t *testing.T) *testhelper.TestEnv { t.Helper(); return testhelper.Setup(t) }
	acme := func(available bool) map[string]bool {
		return map[string]bool{testhelper.ID(fixtures.AcmeOrganizationID): available}
	}
	for name, person := range map[string]struct {
		setup   func(*testing.T) *testhelper.TestEnv
		email   string
		offered map[string]bool
	}{
		"to an Organization Owner":                       {configured, fixtures.OwnerJohnEmail, acme(true)},
		"to an Organization Owner with no Membership":    {configured, fixtures.ProviderOnlyPaxEmail, acme(true)},
		"to a Billing member":                            {configured, fixtures.ProviderOnlyPiaEmail, acme(true)},
		"never to a Workspace Owner with no role in one": {configured, fixtures.InitechCoOwnerOwenEmail, map[string]bool{}},
		"never when it is not configured":                {absent, fixtures.OwnerJohnEmail, acme(false)},
	} {
		t.Run(name, func(t *testing.T) {
			env := person.setup(t)

			me, err := env.SiteActor(t, person.email).SiteUserGetMe(t.Context())

			require.NoError(t, err)
			offered := lo.SliceToMap(me.Organizations, func(o siteapi.SiteUserOrganization) (string, bool) {
				return testhelper.ID(testhelper.Key(o.ID)), o.AccountLinkAvailable
			})
			assert.Equal(t, person.offered, offered)
		})
	}
}
