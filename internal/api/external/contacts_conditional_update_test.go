package external_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// contactAt is a Contact request of the external API at /api/v1/contacts/{id}, as an integrator
// sends it: a bearer token, a body and the headers given.
func contactAt(t *testing.T, env *testhelper.TestEnv, bearer, method string, id int64, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1/contacts/"+strconv.FormatInt(id, 10), strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+bearer)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return env.Serve(req)
}

func contactBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return body
}

const mergePatch = "application/merge-patch+json"

// A Contact's Revision is its ETag (ADR 0222): a read answers it, and a PATCH made on it answers
// the next one, so a second edit needs no read between.
func TestExternalContactCarriesItsRevisionAsETag(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	id := int64(fixtures.ContactAliceID)

	read := contactAt(t, env, bearer, http.MethodGet, id, "", nil)
	require.Equal(t, http.StatusOK, read.Code, read.Body.String())
	revision := env.ContactRevision(t.Context(), t, id)
	assert.Equal(t, `"`+strconv.FormatInt(revision, 10)+`"`, read.Header().Get("ETag"))

	patched := contactAt(t, env, bearer, http.MethodPatch, id, `{"firstName":"Alicia"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
	next := env.ContactRevision(t.Context(), t, id)
	assert.Greater(t, next, revision)
	assert.Equal(t, `"`+strconv.FormatInt(next, 10)+`"`, patched.Header().Get("ETag"))

	again := contactAt(t, env, bearer, http.MethodPatch, id, `{"lastName":"Smythe"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": patched.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, again.Code, again.Body.String())
}

// An update without If-Match is a 428 and one with a stale If-Match a 412; neither changes the
// Contact (ADR 0222).
func TestExternalContactUpdateIsConditionalOnIfMatch(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	id := int64(fixtures.ContactAliceID)
	read := contactAt(t, env, bearer, http.MethodGet, id, "", nil)
	stale := read.Header().Get("ETag")
	// Another writer moves the Contact after the read.
	moved := contactAt(t, env, bearer, http.MethodPatch, id, `{"firstName":"Alicia"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": stale})
	require.Equal(t, http.StatusOK, moved.Code, moved.Body.String())
	before := contactBody(t, contactAt(t, env, bearer, http.MethodGet, id, "", nil))

	missing := contactAt(t, env, bearer, http.MethodPatch, id, `{"firstName":"Nope"}`, map[string]string{"Content-Type": mergePatch})
	assert.Equal(t, http.StatusPreconditionRequired, missing.Code, missing.Body.String())
	missingBody := contactBody(t, missing)
	assert.Equal(t, "precondition_required", missingBody["code"])

	old := contactAt(t, env, bearer, http.MethodPatch, id, `{"firstName":"Nope"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": stale})
	assert.Equal(t, http.StatusPreconditionFailed, old.Code, old.Body.String())
	oldBody := contactBody(t, old)
	assert.Equal(t, "revision_changed", oldBody["code"])

	after := contactBody(t, contactAt(t, env, bearer, http.MethodGet, id, "", nil))
	assert.Equal(t, before, after, "a refused update changes nothing")
}

// A merge patch keeps the field it leaves out and clears the one it sets to null (RFC 7396).
func TestExternalContactMergePatchKeepsAbsentAndClearsNull(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	id := int64(fixtures.ContactAliceID)
	read := contactAt(t, env, bearer, http.MethodGet, id, "", nil)
	before := contactBody(t, read)
	require.NotNil(t, before["firstName"])
	require.NotNil(t, before["lastName"])

	patched := contactAt(t, env, bearer, http.MethodPatch, id, `{"lastName":null}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())

	after := contactBody(t, patched)
	assert.Equal(t, before["firstName"], after["firstName"], "an absent field is kept")
	assert.Nil(t, after["lastName"], "null clears")
	assert.Contains(t, after, "lastName", "a cleared field is still present, null")
}

// A Contact has no PUT in the external API (ADR 0222): update is PATCH.
func TestExternalContactHasNoPut(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	rec := contactAt(t, env, bearer, http.MethodPut, int64(fixtures.ContactAliceID), `{"firstName":"Alicia"}`,
		map[string]string{"Content-Type": "application/json", "If-Match": `"1"`})

	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, rec.Body.String())
}
