package external_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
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
	got, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email(emailaddress.Address(email))).Select(contact.FieldEmail).Strings(t.Context())
	require.NoError(t, err)
	return got
}

// keysNamed is the stored Idempotency-Keys with key as their value.
func keysNamed(t *testing.T, env *testhelper.TestEnv, key string) []string {
	t.Helper()
	got, err := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key(key)).Select(idempotencykey.FieldKey).Strings(t.Context())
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

// peopleDeskWriter is the bearer of PeopleDesk's token that writes Contacts, whose keys the fixtures hold.
func peopleDeskWriter(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	return env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeContactsWrite)
}

// storedKey is the row of the token of bearer that holds key.
func storedKey(t *testing.T, env *testhelper.TestEnv, bearer, key string) *ent.IdempotencyKey {
	t.Helper()
	tokenID, err := env.Unscoped.APIToken.Query().Where(apitoken.Prefix(credentials.APIToken.Parse(bearer).Prefix)).OnlyID(t.Context())
	require.NoError(t, err)
	row, err := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.APITokenID(tokenID), idempotencykey.Key(key)).Only(t.Context())
	require.NoError(t, err)
	return row
}

// request sequence: what the first answer stores is what the repeat reads.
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

// A key holds whatever the case of the scheme the token is sent with: the request is kept under it.
func TestAKeyHoldsWhateverTheCaseOfTheBearerScheme(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)

	rec := send(t, env, bearer, http.MethodPost, "/api/contacts", `{"email":"lower@example.com"}`, map[string]string{
		"Authorization": "bearer " + bearer, "Content-Type": jsonType, "Idempotency-Key": "lower-1",
	})

	require.Equal(t, http.StatusCreated, rec.Code)
	row := storedKey(t, env, bearer, "lower-1")
	assert.Equal(t, http.StatusCreated, lo.FromPtr(row.ResponseStatus))
}

func TestARefusalIsKeptToo(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)

	rec := postContact(t.Context(), t, env, bearer, "bad-1", `{"email":"not an address"}`)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	row := storedKey(t, env, bearer, "bad-1")
	assert.Equal(t, http.StatusBadRequest, lo.FromPtr(row.ResponseStatus))
	assert.JSONEq(t, rec.Body.String(), string(row.ResponseBody))
}

// PeopleDesk's token has used the key for another request.
func TestTheSameKeyWithAnotherBodyAnswers422WithItsCode(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, peopleDeskWriter(t, env))

	_, err := c.ContactsCreate(t.Context(), newContact("second@example.com"), keyed(fixtures.IdempotencyKeyPeopleDeskKey))

	problem := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Equal(t, externalapi.ProblemCode(validation.CodeIdempotencyKeyReused), problem.Code)
	made := env.Unscoped.Contact.Query().Where(contact.Email("second@example.com")).ExistX(t.Context())
	assert.False(t, made, "the request did nothing")
}

func TestARepeatWhileTheFirstRequestHoldsTheKeyAnswers409(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)
	body := `{"email":"busy@example.com"}`
	keys := testhelper.Module[*idempotencykeys.Module](env)
	tokenID, err := env.Unscoped.APIToken.Query().Where(apitoken.Prefix(credentials.APIToken.Parse(bearer).Prefix)).OnlyID(t.Context())
	require.NoError(t, err)
	address := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/contacts", strings.NewReader(body))
	held := idempotencykeys.Request{TokenID: tokenID, Key: "busy-1", Hash: external.RequestHash(externalapi.ContactsCreateOperation, address, []byte(body))}

	// The first request has claimed the key and is still running when the repeat arrives.
	var repeat *httptest.ResponseRecorder
	// test writes: the Run holds the key claimed while the repeat arrives, which the test asserts
	_, err = keys.Run(t.Context(), scoped.New(env.DB, fixtures.AcmeID), held, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		repeat = postContact(ctx, t, env, bearer, "busy-1", body)
		return idempotencykeys.Answer{Status: http.StatusCreated}, false
	})

	require.NoError(t, err)
	require.Equal(t, http.StatusConflict, repeat.Code)
	assert.Contains(t, repeat.Body.String(), `"code":"idempotency_key_in_use"`)
	found := contactsWith(t, env, "busy@example.com")
	assert.Empty(t, found)
}

// Acme's Production token has used the key: another token's same value is its own.
func TestTwoTokensUseTheSameKeyIndependently(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	res, err := c.ContactsCreate(t.Context(), newContact("a@example.com"), keyed(fixtures.IdempotencyKeyProductionKey))

	require.NoError(t, err)
	made := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email("a@example.com")).OnlyIDX(t.Context())
	assert.Equal(t, made, testhelper.Key(res.Response.ID))
}

// The key was used two days ago, for another request.
func TestAKeyOlderThan24HoursIsForgotten(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := peopleDeskWriter(t, env)
	c := env.ExternalWithToken(t, bearer)

	res, err := c.ContactsCreate(t.Context(), newContact("new@example.com"), keyed(fixtures.IdempotencyKeyPeopleDeskDayOldKey))

	require.NoError(t, err, "the key is forgotten, so another body is no refusal")
	made := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.PeopleDeskID), contact.Email("new@example.com")).OnlyIDX(t.Context())
	assert.Equal(t, made, testhelper.Key(res.Response.ID), "and the request ran")
}

func TestARequestWithoutAKeyKeepsNone(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)

	rec := postContact(t.Context(), t, env, bearer, "", `{"email":"plain@example.com"}`)

	assert.Equal(t, http.StatusCreated, rec.Code)
	tokenID := env.Unscoped.APIToken.Query().Where(apitoken.Prefix(credentials.APIToken.Parse(bearer).Prefix)).OnlyIDX(t.Context())
	kept := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.APITokenID(tokenID)).Select(idempotencykey.FieldKey).StringsX(t.Context())
	assert.Empty(t, kept)
}

func TestAnEmptyOrTooLongKeyIsRefused(t *testing.T) {
	for name, key := range map[string]string{"empty": "", "too long": strings.Repeat("k", 256)} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)

			rec := send(t, env, bearer, http.MethodPost, "/api/contacts", `{"email":"never@example.com"}`, map[string]string{"Content-Type": jsonType, "Idempotency-Key": key})

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			// A header is no part of the body a JSON Pointer points into: the problem names no field.
			problem := bodyOf(t, rec)
			assert.Equal(t, "invalid_request", problem["code"])
			assert.NotEmpty(t, problem["detail"])
			assert.Nil(t, problem["errors"])
			found := contactsWith(t, env, "never@example.com")
			assert.Empty(t, found)
		})
	}
}

func TestTheLongestKeyIsTaken(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)
	longest := strings.Repeat("k", 255)

	rec := postContact(t.Context(), t, env, bearer, longest, `{"email":"longest@example.com"}`)

	assert.Equal(t, http.StatusCreated, rec.Code)
	stored := storedKey(t, env, bearer, longest)
	assert.Equal(t, longest, stored.Key)
}

// A request refused before it ran keeps nothing.
func TestARefusedCredentialHoldsNoKey(t *testing.T) {
	for name, tc := range map[string]struct {
		bearer func(*testing.T, *testhelper.TestEnv) string
		status int
	}{
		"a token the server does not know": {
			func(*testing.T, *testhelper.TestEnv) string { return "not-a-token" }, http.StatusUnauthorized,
		},
		"a token without the scope the operation needs": {
			func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return env.ScopedBearer(t, apitokens.ScopeContactsRead)
			}, http.StatusForbidden,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := tc.bearer(t, env)

			rec := postContact(t.Context(), t, env, bearer, "denied-1", `{"email":"denied@example.com"}`)

			assert.Equal(t, tc.status, rec.Code)
			stored := keysNamed(t, env, "denied-1")
			assert.Empty(t, stored)
		})
	}
}

func TestAPostThatOnlyReadsTakesNoKey(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTemplatesRead)
	form := &externalapi.LintEmailInput{Subject: externalapi.NewOptString("one"), Doc: []externalapi.EmailBlock{}}

	rec := send(t, env, bearer, http.MethodPost, "/api/email-lint-reports", testhelper.JSONOf(t, form), map[string]string{"Content-Type": jsonType, "Idempotency-Key": "lint-1"})

	assert.Equal(t, http.StatusOK, rec.Code)
	stored := keysNamed(t, env, "lint-1")
	assert.Empty(t, stored)
}
