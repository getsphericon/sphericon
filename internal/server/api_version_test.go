package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// getAt is a GET of the external API with the anchor token and, when version is not empty, the
// Sphericon-Version header.
func getAt(t *testing.T, env *testhelper.TestEnv, path string, version apiversion.Version) *httptest.ResponseRecorder {
	t.Helper()
	return getAs(t, env, anchorBearer(), path, version)
}

// getAs is getAt with the bearer token given.
func getAs(t *testing.T, env *testhelper.TestEnv, bearer, path string, version apiversion.Version) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+bearer)
	if version != "" {
		req.Header.Set(apiversion.Header, string(version))
	}
	return env.Serve(req)
}

// An older version than the current one, served for the test.
const olderVersion apiversion.Version = "2026-01-01"

type tokenInfo struct {
	APIVersion string `json:"apiVersion"`
}

func TestExternalAPIAnswersUnderApiAndNamesNoVersionInThePath(t *testing.T) {
	env := testhelper.Setup(t)

	served := getAt(t, env, "/api/auth/me", "")
	assert.Equal(t, http.StatusOK, served.Code)
	for _, old := range []string{"/api/v1/auth/me", "/api/contacts/nope/nope", "/api/", "/api/v2/auth/me"} {
		rec := getAt(t, env, old, "")
		assert.Equal(t, http.StatusNotFound, rec.Code, old)
		assert.NotContains(t, rec.Header().Get("Content-Type"), "text/html", "%s never falls through to the app's page", old)
	}
}

func TestAnAnswerCarriesTheVersionTheRequestNamed(t *testing.T) {
	env := testhelper.Setup(t)

	rec := getAt(t, env, "/api/auth/me", apiversion.Current)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, string(apiversion.Current), rec.Header().Get(apiversion.Header))
}

func TestARequestWithoutTheHeaderIsAnsweredAtItsTokensPinnedVersion(t *testing.T) {
	env := testhelper.Setup(t)
	testhelper.WithAPIVersions(t, olderVersion, apiversion.Current)
	bearer := env.PinnedBearer(t, olderVersion)

	rec := getAs(t, env, bearer, "/api/auth/me", "")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, string(olderVersion), rec.Header().Get(apiversion.Header), "the token pins the older version")
	var me tokenInfo
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &me))
	assert.Equal(t, string(olderVersion), me.APIVersion, "the token shows the version it pins")
}

func TestAHeaderThatDiffersFromTheTokensPinWins(t *testing.T) {
	env := testhelper.Setup(t)
	testhelper.WithAPIVersions(t, olderVersion, apiversion.Current)
	bearer := env.PinnedBearer(t, olderVersion)

	rec := getAs(t, env, bearer, "/api/auth/me", apiversion.Current)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, string(apiversion.Current), rec.Header().Get(apiversion.Header))
	var me tokenInfo
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &me))
	assert.Equal(t, string(olderVersion), me.APIVersion, "the pin is the token's, whatever a request names")
}

func TestATokenPinnedToARetiredVersionIsRefusedUnlessTheRequestNamesAServedOne(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.PinnedBearer(t, "2020-01-01")

	refused := getAs(t, env, bearer, "/api/auth/me", "")

	assert.Equal(t, http.StatusBadRequest, refused.Code)
	var problem struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(refused.Body.Bytes(), &problem))
	assert.Equal(t, "unknown_api_version", problem.Code)
	assert.Equal(t, string(apiversion.Current), refused.Header().Get(apiversion.Header), "the refusal is answered at the current version")

	named := getAs(t, env, bearer, "/api/auth/me", apiversion.Current)
	assert.Equal(t, http.StatusOK, named.Code, "a request that names a served version does not depend on the pin")
}

func TestARefusedRequestStillSaysTheVersionItWasAnsweredAt(t *testing.T) {
	env := testhelper.Setup(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/auth/me", nil)

	rec := env.Serve(req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, string(apiversion.Current), rec.Header().Get(apiversion.Header))
}

func TestAnUnknownVersionIsRefusedWithItsOwnCode(t *testing.T) {
	env := testhelper.Setup(t)

	for _, version := range []string{"1999-01-01", "v1", "latest"} {
		rec := getAt(t, env, "/api/auth/me", apiversion.Version(version))

		assert.Equal(t, http.StatusBadRequest, rec.Code, version)
		var problem struct {
			Code string `json:"code"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem), version)
		assert.Equal(t, "unknown_api_version", problem.Code, version)
	}
}
