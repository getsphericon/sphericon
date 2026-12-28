package site_test

import (
	"crypto/rand"
	"encoding/base64"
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

func accountLinkEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	seed := make([]byte, 32)
	_, err := rand.Read(seed)
	require.NoError(t, err)
	return testhelper.Setup(t,
		testhelper.WithClock(func() time.Time { return accountLinkNow }),
		testhelper.WithConfig(func(c *config.Config) {
			c.AccountLinkURL = accountLinkAddress
			c.AccountLinkSigningKey = base64.StdEncoding.EncodeToString(seed)
		}))
}

func publishedKeys(t *testing.T, env *testhelper.TestEnv) receiver {
	t.Helper()
	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/.well-known/jwks.json", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var set jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &set))
	described := lo.Map(set.Keys, func(key jose.JSONWebKey, _ int) string { return key.Algorithm + " " + key.Use })
	require.Equal(t, []string{string(jose.EdDSA) + " sig"}, described)
	assert.True(t, set.Keys[0].IsPublic(), "the key set must carry no private key")
	return receiver{keys: set}
}

func mintAccountLink(t *testing.T, env *testhelper.TestEnv, email string, organizationID int64) (*siteapi.SiteAccountLinkResource, error) {
	t.Helper()
	// test writes: minting the account link is the operation under test: every caller asserts the token it carries or its refusal
	return env.SiteActor(t, email).SiteOrganizationsCreateAccountLinkToken(t.Context(), siteapi.SiteOrganizationsCreateAccountLinkTokenParams{OrganizationID: testhelper.EID[siteapi.EntityID](organizationID)})
}

// billingOfferedToMe is, for each Organization the User's own answer lists, whether it has a
// Billing page.
func billingOfferedToMe(t *testing.T, env *testhelper.TestEnv, email string) []bool {
	t.Helper()
	me, err := env.SiteActor(t, email).SiteUserGetMe(t.Context())
	require.NoError(t, err)
	return lo.Map(me.Organizations, func(o siteapi.SiteUserOrganization, _ int) bool { return o.AccountLinkAvailable })
}

func TestARoleInTheOrganizationOpensAccountLinkWithVerifiableToken(t *testing.T) {
	env := accountLinkEnv(t)

	for name, want := range map[string]struct {
		email  string
		userID int
		role   string
	}{
		"an Organization Owner":                    {fixtures.OwnerJohnEmail, fixtures.OwnerJohnID, "owner"},
		"an Organization Owner with no Membership": {fixtures.ProviderOnlyPaxEmail, fixtures.ProviderOnlyPaxID, "owner"},
		"a Billing member":                         {fixtures.ProviderOnlyPiaEmail, fixtures.ProviderOnlyPiaID, "billing_member"},
	} {
		t.Run(name, func(t *testing.T) {
			link, err := mintAccountLink(t, env, want.email, fixtures.AcmeOrganizationID)
			require.NoError(t, err)
			assert.Equal(t, accountLinkAddress, link.URL)
			assert.True(t, time.Time(link.ExpiresAt).Equal(accountLinkNow.Add(2*time.Minute)))

			claims, err := publishedKeys(t, env).verify(link.Token, accountLinkAddress, accountLinkNow.Add(time.Minute))
			require.NoError(t, err)
			assert.ElementsMatch(t, []string{"iss", "sub", "aud", "iat", "exp", "jti", "organization_id", "role"}, lo.Keys(claims))
			assert.Equal(t, strconv.Itoa(want.userID), claims["sub"])
			assert.Equal(t, strconv.Itoa(fixtures.AcmeOrganizationID), claims["organization_id"])
			assert.Equal(t, want.role, claims["role"])
			offered := billingOfferedToMe(t, env, want.email)
			assert.Equal(t, []bool{true}, offered)
		})
	}
}

func TestAccountLinkTokenExpiresAndIsBoundToAudience(t *testing.T) {
	env := accountLinkEnv(t)
	link, err := mintAccountLink(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeOrganizationID)
	require.NoError(t, err)
	r := publishedKeys(t, env)

	_, err = r.verify(link.Token, accountLinkAddress, accountLinkNow.Add(3*time.Minute))
	require.ErrorIs(t, err, josejwt.ErrExpired)

	_, err = r.verify(link.Token, "https://other.example.test", accountLinkNow)
	require.ErrorIs(t, err, josejwt.ErrInvalidAudience)
}

func TestAWorkspaceOwnerWithNoOrganizationRoleGetsNoAccountLink(t *testing.T) {
	env := accountLinkEnv(t)

	for name, organizationID := range map[string]int64{
		"of the Organization of their Workspace": initechOrganizationID,
		"of another Organization":                fixtures.AcmeOrganizationID,
	} {
		_, err := mintAccountLink(t, env, fixtures.InitechCoOwnerOwenEmail, organizationID)
		testhelper.SiteRefusal(t, err, http.StatusNotFound, name)
	}

	offered := billingOfferedToMe(t, env, fixtures.InitechCoOwnerOwenEmail)
	assert.Empty(t, offered)
}

func TestAccountLinkIsAbsentWhenNotConfigured(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := mintAccountLink(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeOrganizationID)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	offered := billingOfferedToMe(t, env, fixtures.OwnerJohnEmail)
	assert.Equal(t, []bool{false}, offered)

	rec := httptest.NewRecorder()
	env.Server.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/.well-known/jwks.json", nil))
	assert.NotEqual(t, http.StatusOK, rec.Code, "no key set is published without the configuration")
}
