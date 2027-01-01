package external_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const mergePatch = "application/merge-patch+json"

// A Contact's Revision is its ETag (ADR 0222): a read answers it, and a PATCH made on it answers
// the next one, so a second edit needs no read between.
func TestExternalContactCarriesItsRevisionAsETag(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	id := int64(fixtures.ContactAliceID)

	read := send(t, env, bearer, http.MethodGet, apilinks.ContactsGet(testhelper.ID(id)).String(), "", nil)
	require.Equal(t, http.StatusOK, read.Code, read.Body.String())
	revision := env.ContactRevision(t.Context(), t, id)
	assert.Equal(t, `"`+strconv.FormatInt(revision, 10)+`"`, read.Header().Get("ETag"))

	patched := send(t, env, bearer, http.MethodPatch, apilinks.ContactsGet(testhelper.ID(id)).String(), `{"firstName":"Alicia"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
	next := env.ContactRevision(t.Context(), t, id)
	assert.Greater(t, next, revision)
	assert.Equal(t, `"`+strconv.FormatInt(next, 10)+`"`, patched.Header().Get("ETag"))

	again := send(t, env, bearer, http.MethodPatch, apilinks.ContactsGet(testhelper.ID(id)).String(), `{"lastName":"Smythe"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": patched.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, again.Code, again.Body.String())
}

// A merge patch keeps the field it leaves out and clears the one it sets to null (RFC 7396).
func TestExternalContactMergePatchKeepsAbsentAndClearsNull(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	id := int64(fixtures.ContactAliceID)
	read := send(t, env, bearer, http.MethodGet, apilinks.ContactsGet(testhelper.ID(id)).String(), "", nil)
	before := bodyOf(t, read)
	require.NotNil(t, before["firstName"])
	require.NotNil(t, before["lastName"])

	patched := send(t, env, bearer, http.MethodPatch, apilinks.ContactsGet(testhelper.ID(id)).String(), `{"lastName":null}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})
	require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())

	after := bodyOf(t, patched)
	assert.Equal(t, before["firstName"], after["firstName"], "an absent field is kept")
	assert.Nil(t, after["lastName"], "null clears")
	assert.Contains(t, after, "lastName", "a cleared field is still present, null")
}
