package external_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func keyed(key string) externalapi.ContactsCreateParams {
	return externalapi.ContactsCreateParams{IdempotencyKey: externalapi.NewOptString(key)}
}

func newContact(email string) *externalapi.CreateContactInput {
	return &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email))}
}

// contactsWith is the addresses of the Acme Contacts that have email: the address once for each.
func contactsWith(t *testing.T, env *testhelper.TestEnv, email string) []string {
	t.Helper()
	got, err := env.DB.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email(email)).Select(contact.FieldEmail).Strings(t.Context())
	require.NoError(t, err)
	return got
}

// keysNamed is the stored Idempotency-Keys with key as their value.
func keysNamed(t *testing.T, env *testhelper.TestEnv, key string) []string {
	t.Helper()
	got, err := env.DB.IdempotencyKey.Query().Where(idempotencykey.Key(key)).Select(idempotencykey.FieldKey).Strings(t.Context())
	require.NoError(t, err)
	return got
}

// postContact is a raw POST /contacts with a body and a key, for what a typed client cannot say.
func postContact(ctx context.Context, t *testing.T, env *testhelper.TestEnv, bearer, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/contacts", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	return env.Serve(req)
}

func TestARepeatedCreateWithTheSameKeyAnswersTheSameAndCreatesNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	first, err := c.ContactsCreate(t.Context(), newContact("once@example.com"), keyed("create-1"))
	require.NoError(t, err)
	second, err := c.ContactsCreate(t.Context(), newContact("once@example.com"), keyed("create-1"))
	require.NoError(t, err)

	assert.Equal(t, first.Response.ID, second.Response.ID, "the same resource")
	assert.Equal(t, first.Location, second.Location, "the same Location")
	found1 := contactsWith(t, env, "once@example.com")
	assert.Equal(t, []string{"once@example.com"}, found1, "nothing more is created")
}

func TestARepeatReplaysTheStoredAnswerByteForByteAndSaysSo(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)
	body := `{"email":"bytes@example.com"}`

	first := postContact(t.Context(), t, env, bearer, "bytes-1", body)
	second := postContact(t.Context(), t, env, bearer, "bytes-1", body)

	require.Equal(t, http.StatusCreated, first.Code)
	assert.Equal(t, first.Code, second.Code)
	assert.JSONEq(t, first.Body.String(), second.Body.String())
	assert.Equal(t, first.Header().Get("Location"), second.Header().Get("Location"))
	assert.Equal(t, first.Header().Get("Content-Type"), second.Header().Get("Content-Type"))
	assert.Empty(t, first.Header().Get("Idempotent-Replayed"))
	assert.Equal(t, "true", second.Header().Get("Idempotent-Replayed"))
}

func TestAKeyHoldsWhateverTheCaseOfTheBearerScheme(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)
	body := `{"email":"lower@example.com"}`
	send := func() *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/contacts", strings.NewReader(body))
		req.Header.Set("Authorization", "bearer "+bearer)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "lower-1")
		return env.Serve(req)
	}

	first := send()
	second := send()

	require.Equal(t, http.StatusCreated, first.Code)
	assert.Equal(t, "true", second.Header().Get("Idempotent-Replayed"))
	kept := keysNamed(t, env, "lower-1")
	assert.Equal(t, []string{"lower-1"}, kept)
}

func TestARefusalIsKeptToo(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)
	body := `{"email":"not an address"}`

	first := postContact(t.Context(), t, env, bearer, "bad-1", body)
	second := postContact(t.Context(), t, env, bearer, "bad-1", body)

	require.Equal(t, http.StatusBadRequest, first.Code)
	assert.Equal(t, http.StatusBadRequest, second.Code)
	assert.JSONEq(t, first.Body.String(), second.Body.String())
}

func TestTheSameKeyWithAnotherBodyAnswers422WithItsCode(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, err := c.ContactsCreate(t.Context(), newContact("first@example.com"), keyed("create-2"))
	require.NoError(t, err)

	_, err = c.ContactsCreate(t.Context(), newContact("second@example.com"), keyed("create-2"))

	problem := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.EqualValues(t, validation.CodeIdempotencyKeyReused, problem.Code)
	found2 := contactsWith(t, env, "second@example.com")
	assert.Empty(t, found2, "the second request did nothing")
}

func TestARepeatWhileTheFirstRequestHoldsTheKeyAnswers409(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)
	body := `{"email":"busy@example.com"}`
	keys := testhelper.Module[*idempotencykeys.Module](env)
	tokenID, err := env.DB.ApiToken.Query().Where(apitoken.Prefix(credentials.APIToken.Parse(bearer).Prefix)).OnlyID(t.Context())
	require.NoError(t, err)
	address := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/contacts", strings.NewReader(body))
	held := idempotencykeys.Request{TokenID: tokenID, Key: "busy-1", Hash: external.RequestHash(externalapi.ContactsCreateOperation, address, []byte(body))}

	// The first request has claimed the key and is still running when the repeat arrives.
	var repeat *httptest.ResponseRecorder
	_, err = keys.Run(t.Context(), env.DB.Scoped(fixtures.AcmeID), held, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		repeat = postContact(ctx, t, env, bearer, "busy-1", body)
		return idempotencykeys.Answer{Status: http.StatusCreated}, false
	})

	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, repeat.Code)
	assert.Contains(t, repeat.Body.String(), `"code":"idempotency_key_in_use"`)
	found := contactsWith(t, env, "busy@example.com")
	assert.Empty(t, found)
}

func TestTwoTokensUseTheSameKeyIndependently(t *testing.T) {
	env := testhelper.Setup(t)
	a := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	b := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	first, err := a.ContactsCreate(t.Context(), newContact("a@example.com"), keyed("shared"))
	require.NoError(t, err)
	second, err := b.ContactsCreate(t.Context(), newContact("b@example.com"), keyed("shared"))
	require.NoError(t, err, "the other token's key is its own, whatever the first asked for")

	assert.NotEqual(t, first.Response.ID, second.Response.ID)
	found4 := contactsWith(t, env, "a@example.com")
	assert.Equal(t, []string{"a@example.com"}, found4)
	found5 := contactsWith(t, env, "b@example.com")
	assert.Equal(t, []string{"b@example.com"}, found5)
}

func TestAKeyOlderThan24HoursIsForgotten(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, err := c.ContactsCreate(t.Context(), newContact("old@example.com"), keyed("old-1"))
	require.NoError(t, err)

	clock.Advance(idempotencykeys.Lifetime + time.Minute)
	_, err = c.ContactsCreate(t.Context(), newContact("new@example.com"), keyed("old-1"))

	require.NoError(t, err, "the key is forgotten, so another body is no refusal")
	found6 := contactsWith(t, env, "new@example.com")
	assert.Equal(t, []string{"new@example.com"}, found6, "and the request ran")
}

func TestARequestWithoutAKeyIsAnyRequest(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)

	first := postContact(t.Context(), t, env, bearer, "", `{"email":"plain@example.com"}`)
	second := postContact(t.Context(), t, env, bearer, "", `{"email":"plain2@example.com"}`)

	assert.Equal(t, http.StatusCreated, first.Code)
	assert.Equal(t, http.StatusCreated, second.Code)
}

func TestAnEmptyOrTooLongKeyIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)

	for name, key := range map[string]string{"empty": "", "too long": strings.Repeat("k", 256)} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/contacts", strings.NewReader(`{"email":"never@example.com"}`))
		req.Header.Set("Authorization", "Bearer "+bearer)
		req.Header.Set("Content-Type", "application/json")
		req.Header["Idempotency-Key"] = []string{key}
		rec := env.Serve(req)

		assert.Equal(t, http.StatusBadRequest, rec.Code, name)
		// A header is no part of the body a JSON Pointer points into: the problem names no field.
		var problem map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem), name)
		assert.Equal(t, "invalid_request", problem["code"], name)
		assert.NotEmpty(t, problem["detail"], name)
		assert.Nil(t, problem["errors"], name)
	}
	found := contactsWith(t, env, "never@example.com")
	assert.Empty(t, found)
}

func TestARefusedCredentialHoldsNoKey(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsRead)

	unknown := postContact(t.Context(), t, env, "not-a-token", "denied-1", `{"email":"denied@example.com"}`)
	withoutScope := postContact(t.Context(), t, env, bearer, "denied-1", `{"email":"denied@example.com"}`)

	assert.Equal(t, http.StatusUnauthorized, unknown.Code, "a token the server does not know")
	assert.Equal(t, http.StatusForbidden, withoutScope.Code, "a token without the scope the operation needs")
	stored := keysNamed(t, env, "denied-1")
	assert.Empty(t, stored, "a request refused before it ran keeps nothing")
}

func TestAPostThatOnlyReadsTakesNoKey(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTemplatesRead)

	for _, subject := range []string{"one", "two"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/emails/lint", strings.NewReader(`{"subject":"`+subject+`","doc":[]}`))
		req.Header.Set("Authorization", "Bearer "+bearer)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "lint-1")
		rec := env.Serve(req)

		assert.Equal(t, http.StatusOK, rec.Code, "the same key with another body is no refusal on a read")
	}
	stored := keysNamed(t, env, "lint-1")
	assert.Empty(t, stored)
}
