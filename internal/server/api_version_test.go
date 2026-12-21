package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// getAt is a GET of the external API with the anchor token and, when version is not empty, the
// Sphericon-Version header.
func getAt(t *testing.T, env *testhelper.TestEnv, path string, version apiversion.Version) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+anchorBearer())
	if version != "" {
		req.Header.Set(apiversion.Header, string(version))
	}
	return env.Serve(req)
}

func TestExternalAPIAnswersUnderApiAndNamesNoVersionInThePath(t *testing.T) {
	env := testhelper.Setup(t)

	served := getAt(t, env, "/api/me", "")
	assert.Equal(t, http.StatusOK, served.Code)
	for _, old := range []string{"/api/v1/me", "/api/contacts/nope/nope", "/api/", "/api/v2/me"} {
		rec := getAt(t, env, old, "")
		assert.Equal(t, http.StatusNotFound, rec.Code, old)
		assert.NotContains(t, rec.Header().Get("Content-Type"), "text/html", "%s never falls through to the app's page", old)
	}
}

func TestAnAnswerCarriesTheVersionTheRequestNamed(t *testing.T) {
	env := testhelper.Setup(t)

	rec := getAt(t, env, "/api/me", apiversion.Current)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, string(apiversion.Current), rec.Header().Get(apiversion.Header))
}

func TestARefusedRequestStillSaysTheVersionItWasAnsweredAt(t *testing.T) {
	env := testhelper.Setup(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/me", nil)

	rec := env.Serve(req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, string(apiversion.Current), rec.Header().Get(apiversion.Header))
}

func TestAnUnknownVersionIsRefusedWithItsOwnCode(t *testing.T) {
	env := testhelper.Setup(t)
	served := lo.Map(apiversion.Versions, func(v apiversion.Version, _ int) string { return string(v) })

	for _, version := range []string{"1999-01-01", "v1", "latest"} {
		rec := getAt(t, env, "/api/me", apiversion.Version(version))

		assert.Equal(t, http.StatusBadRequest, rec.Code, version)
		var problem struct {
			Code           string   `json:"code"`
			ServedVersions []string `json:"servedVersions"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem), version)
		assert.Equal(t, "unknown_api_version", problem.Code, version)
		assert.Equal(t, served, problem.ServedVersions, version)
	}
}
