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

// A Contact's Revision is its ETag (ADR 0222): a read answers it.
func TestExternalContactReadAnswersItsRevisionAsETag(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead)
	id := int64(fixtures.ContactAliceID)

	read := send(t, env, bearer, http.MethodGet, apilinks.ContactsGet(testhelper.ID(id)).String(), "", nil)

	require.Equal(t, http.StatusOK, read.Code, read.Body.String())
	revision := env.ContactRevision(t.Context(), t, id)
	assert.Equal(t, `"`+strconv.FormatInt(revision, 10)+`"`, read.Header().Get("ETag"))
}

// A PATCH made on the Revision answers the next one (ADR 0222), so a second edit needs no read between.
func TestExternalContactPatchAnswersTheNextRevisionAsETag(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)
	id := int64(fixtures.ContactAliceID)
	revision := env.ContactRevision(t.Context(), t, id)

	patched := send(t, env, bearer, http.MethodPatch, apilinks.ContactsGet(testhelper.ID(id)).String(), `{"firstName":"Alicia"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": testhelper.ETag(revision)})

	require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
	next := env.ContactRevision(t.Context(), t, id)
	assert.Greater(t, next, revision)
	assert.Equal(t, `"`+strconv.FormatInt(next, 10)+`"`, patched.Header().Get("ETag"))
}

// A merge patch keeps the field it leaves out and clears the one it sets to null (RFC 7396).
func TestExternalContactMergePatchKeepsAbsentAndClearsNull(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)
	id := int64(fixtures.ContactAliceID)
	before := env.Unscoped.Contact.GetX(t.Context(), id)
	require.NotNil(t, before.FirstName)
	require.NotNil(t, before.LastName)

	patched := send(t, env, bearer, http.MethodPatch, apilinks.ContactsGet(testhelper.ID(id)).String(), `{"lastName":null}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": testhelper.ETag(before.Revision)})

	require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
	after := bodyOf(t, patched)
	assert.Equal(t, *before.FirstName, after["firstName"], "an absent field is kept")
	assert.Nil(t, after["lastName"], "null clears")
	assert.Contains(t, after, "lastName", "a cleared field is still present, null")
}
