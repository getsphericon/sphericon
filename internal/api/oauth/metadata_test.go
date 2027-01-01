package oauth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/oauthclient"
	"github.com/getsphericon/sphericon/ent/oauthcode"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const metadataRedirectURI = "https://claude.example/callback"

// metadataServer serves a Client ID Metadata Document over TLS. document receives the
// client_id URL and returns the body.
type metadataServer struct {
	*httptest.Server

	ClientID string
}

func newMetadataServer(t *testing.T, cacheControl string, document func(clientID string) string) *metadataServer {
	t.Helper()
	m := &metadataServer{}
	m.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if cacheControl != "" {
			w.Header().Set("Cache-Control", cacheControl)
		}
		_, _ = w.Write([]byte(document(m.ClientID)))
	}))
	t.Cleanup(m.Close)
	m.ClientID = applink.At("", "client.json").On(origin.Origin(m.URL))
	return m
}

func goodDocument(t *testing.T) func(clientID string) string {
	t.Helper()
	return func(clientID string) string {
		t.Helper()
		body, err := json.Marshal(map[string]any{
			"client_id": clientID, "client_name": "Claude", "redirect_uris": []string{metadataRedirectURI},
		})
		require.NoError(t, err)
		return string(body)
	}
}

func setupWithFetcher(t *testing.T, m *metadataServer) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithOAuthFetcher(m.Client()))
}

func metadataAuthorize(t *testing.T, env *testhelper.TestEnv, clientID, redirectURI string) *httptest.ResponseRecorder {
	t.Helper()
	return authorize(t, env, authorizeQuery(url.Values{"client_id": {clientID}, "redirect_uri": {redirectURI}}))
}

func TestAuthorizationServerAdvertisesMetadataDocumentSupport(t *testing.T) {
	env := testhelper.Setup(t)

	as := getJSON(t, env, "/.well-known/oauth-authorization-server")

	assert.Equal(t, true, as["client_id_metadata_document_supported"])
	assert.NotEmpty(t, as["registration_endpoint"], "dynamic client registration keeps working")
}

func TestMetadataDocumentClientCompletesTheAuthorizationCodeFlow(t *testing.T) {
	m := newMetadataServer(t, "", goodDocument(t))
	env := setupWithFetcher(t, m)

	rec := metadataAuthorize(t, env, m.ClientID, metadataRedirectURI)
	require.Equal(t, http.StatusFound, rec.Code, rec.Body.String())

	decision := consentInput("contacts:read", false)
	decision.ClientID, decision.RedirectURI = m.ClientID, metadataRedirectURI
	code := consent(t, env, decision).Query().Get("code")
	require.NotEmpty(t, code)

	form := tokenForm(code)
	form.Set("client_id", m.ClientID)
	form.Set("redirect_uri", metadataRedirectURI)
	tok := exchange(t, env, form)
	require.Equal(t, http.StatusOK, tok.Code, tok.Body.String())

	stored, err := env.DB.OAuthClient.Query().Where(oauthclient.ClientID(m.ClientID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "Claude", stored.Name)
	assert.Equal(t, []string{metadataRedirectURI}, stored.RedirectUris)
	assert.NotNil(t, stored.MetadataExpiresAt)
	minted, err := env.DB.Scoped(fixtures.AcmeID).APIToken().Query().Where(apitoken.Name("Claude"), apitoken.MembershipIDNotNil()).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, &stored.ID, minted.OauthClientID, "the Agent connection is the metadata client's")
}

func TestMetadataDocumentClientIsRefusedWhenTheDocumentIsWrong(t *testing.T) {
	for name, doc := range map[string]func(string) string{
		"client_id differs from the URL": func(string) string {
			return goodDocument(t)("https://other.example/client.json")
		},
		"no redirect uris": func(id string) string { return testhelper.Document(t, map[string]any{"client_id": id}) },
		"unsafe redirect uri": func(id string) string {
			return testhelper.Document(t, map[string]any{"client_id": id, "redirect_uris": []string{"http://evil.example/cb"}})
		},
		"confidential client": func(id string) string {
			return testhelper.Document(t, map[string]any{
				"client_id": id, "redirect_uris": []string{metadataRedirectURI}, "token_endpoint_auth_method": "client_secret_basic",
			})
		},
		"supported methods without none": func(id string) string {
			return testhelper.Document(t, map[string]any{
				"client_id": id, "redirect_uris": []string{metadataRedirectURI}, "token_endpoint_auth_methods_supported": []string{"private_key_jwt"},
			})
		},
		"not json": func(string) string { return "nope" },
		"too large": func(id string) string {
			return testhelper.Document(t, map[string]any{"client_id": id, "client_name": strings.Repeat("x", 20<<10)})
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMetadataServer(t, "", doc)
			env := setupWithFetcher(t, m)

			rec := metadataAuthorize(t, env, m.ClientID, metadataRedirectURI)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.Empty(t, rec.Header().Get("Location"))
			storedIDs, err := env.DB.OAuthClient.Query().Where(oauthclient.ClientID(m.ClientID)).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, storedIDs, "a refused document is not stored")
		})
	}
}

// A document may prefer an authentication this server does not offer and still take none: the list
// of the methods it supports says so.
func TestMetadataDocumentClientThatAlsoSupportsNoAuthenticationIsAccepted(t *testing.T) {
	m := newMetadataServer(t, "", func(id string) string {
		return testhelper.Document(t, map[string]any{
			"client_id": id, "redirect_uris": []string{metadataRedirectURI},
			"token_endpoint_auth_method": "private_key_jwt", "token_endpoint_auth_methods_supported": []string{"none", "private_key_jwt"},
		})
	})
	env := setupWithFetcher(t, m)

	rec := metadataAuthorize(t, env, m.ClientID, metadataRedirectURI)

	assert.Equal(t, http.StatusFound, rec.Code, rec.Body.String())
}

func TestMetadataDocumentClientKeepsTheAcceptableRedirectURIs(t *testing.T) {
	const custom = "cursor://anysphere.cursor-mcp/oauth/callback"
	m := newMetadataServer(t, "", func(id string) string {
		return testhelper.Document(t, map[string]any{"client_id": id, "redirect_uris": []string{custom, metadataRedirectURI}})
	})
	env := setupWithFetcher(t, m)

	kept := metadataAuthorize(t, env, m.ClientID, metadataRedirectURI)
	dropped := metadataAuthorize(t, env, m.ClientID, custom)

	assert.Equal(t, http.StatusFound, kept.Code, kept.Body.String())
	assert.Equal(t, http.StatusBadRequest, dropped.Code, dropped.Body.String())
	stored, err := env.DB.OAuthClient.Query().Where(oauthclient.ClientID(m.ClientID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{metadataRedirectURI}, stored.RedirectUris)
}

func TestMetadataDocumentClientIsRefusedForAnUnlistedRedirectURI(t *testing.T) {
	m := newMetadataServer(t, "", goodDocument(t))
	env := setupWithFetcher(t, m)

	rec := metadataAuthorize(t, env, m.ClientID, "https://evil.example/cb")

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Empty(t, rec.Header().Get("Location"))
}

func TestMetadataDocumentClientIsRefusedForUnsafeURLs(t *testing.T) {
	m := newMetadataServer(t, "", goodDocument(t))
	// The production fetcher: the document lives on a loopback address.
	env := testhelper.Setup(t)

	refused := map[string]string{
		"private address":  m.ClientID,
		"plain http":       strings.Replace(m.ClientID, "https://", "http://", 1),
		"no path":          m.URL,
		"fragment":         m.ClientID + "#frag",
		"embedded user":    strings.Replace(m.ClientID, "https://", "https://user:pw@", 1),
		"unreachable host": "https://metadata.invalid/client.json",
	}
	for name, clientID := range refused {
		t.Run(name, func(t *testing.T) {
			rec := metadataAuthorize(t, env, clientID, metadataRedirectURI)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			assert.Empty(t, rec.Header().Get("Location"))
		})
	}

	stored, err := env.DB.OAuthClient.Query().Where(oauthclient.ClientIDIn(lo.Values(refused)...)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, stored, "no refused URL was stored")
}

func TestConsentScreenRefusesAMetadataClientWithAWrongDocument(t *testing.T) {
	m := newMetadataServer(t, "", func(string) string { return goodDocument(t)("https://other.example/client.json") })
	env := setupWithFetcher(t, m)
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := actor.SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{ClientID: m.ClientID, RedirectURI: metadataRedirectURI})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	decision := consentInput("contacts:read", false)
	decision.ClientID, decision.RedirectURI = m.ClientID, metadataRedirectURI
	// test writes: the consent decision for a metadata client with a wrong document is the operation whose refusal is asserted
	_, err = actor.SiteOAuthConsent(t.Context(), &decision)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	codes, err := env.Unscoped.OAuthCode.Query().Where(oauthcode.HasClientWith(oauthclient.ClientID(m.ClientID))).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, codes, "no authorization code is minted for a refused client")
}

func TestMetadataDocumentIsCachedByHTTPHeaders(t *testing.T) {
	for name, tc := range map[string]struct {
		cacheControl string
		min, max     time.Duration
	}{
		"max-age":  {"max-age=600", 9 * time.Minute, 10 * time.Minute},
		"default":  {"", 59 * time.Minute, time.Hour},
		"capped":   {"max-age=864000", 23 * time.Hour, 24 * time.Hour},
		"no-store": {"no-store", -time.Minute, time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMetadataServer(t, tc.cacheControl, goodDocument(t))
			env := setupWithFetcher(t, m)

			rec := metadataAuthorize(t, env, m.ClientID, metadataRedirectURI)
			require.Equal(t, http.StatusFound, rec.Code, rec.Body.String())

			stored, err := env.DB.OAuthClient.Query().Where(oauthclient.ClientID(m.ClientID)).Only(t.Context())
			require.NoError(t, err)
			require.NotNil(t, stored.MetadataExpiresAt)
			fresh := time.Until(*stored.MetadataExpiresAt)
			assert.Greater(t, fresh, tc.min, "Cache-Control %q", tc.cacheControl)
			assert.LessOrEqual(t, fresh, tc.max, "Cache-Control %q", tc.cacheControl)
		})
	}
}

func TestMetadataDocumentIsFetchedAgainOnceStale(t *testing.T) {
	var renamed atomic.Bool
	m := newMetadataServer(t, "max-age=0", func(id string) string {
		name := "Claude"
		if renamed.Load() {
			name = "Claude v2"
		}
		body, err := json.Marshal(map[string]any{"client_id": id, "client_name": name, "redirect_uris": []string{metadataRedirectURI}})
		require.NoError(t, err)
		return string(body)
	})
	env := setupWithFetcher(t, m)
	first := metadataAuthorize(t, env, m.ClientID, metadataRedirectURI)
	require.Equal(t, http.StatusFound, first.Code)

	renamed.Store(true)
	second := metadataAuthorize(t, env, m.ClientID, metadataRedirectURI)
	require.Equal(t, http.StatusFound, second.Code)

	row, err := env.DB.OAuthClient.Query().Where(oauthclient.ClientID(m.ClientID)).Only(t.Context())
	require.NoError(t, err, "the refresh updates the row")
	assert.Equal(t, "Claude v2", row.Name)
}

func TestConsentScreenNamesTheMetadataClientHostAndWarnsAboutLocalhost(t *testing.T) {
	doc := func(id string) string {
		return testhelper.Document(t, map[string]any{
			"client_id": id, "client_name": "Local tool", "redirect_uris": []string{"http://localhost:3000/cb", metadataRedirectURI},
		})
	}
	m := newMetadataServer(t, "", doc)
	env := setupWithFetcher(t, m)
	host, err := url.Parse(m.ClientID)
	require.NoError(t, err)

	for redirect, local := range map[string]bool{"http://localhost:3000/cb": true, metadataRedirectURI: false} {
		got, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{
			ClientID: m.ClientID, RedirectURI: redirect,
		})
		require.NoError(t, err)
		assert.Equal(t, "Local tool", got.ClientName)
		assert.Equal(t, siteapi.NewOptString(host.Host), got.ClientHost)
		assert.Equal(t, local, got.LocalRedirect, redirect)
	}

	registered, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{
		ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI,
	})
	require.NoError(t, err)
	assert.False(t, registered.ClientHost.Set, "a registered client has no host to show")
	assert.False(t, registered.LocalRedirect)
}
