package external_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The answer of a write says that it left a new address not verified (ADR 0428), and refuses nothing.

var (
	batchNotVerified = []externalapi.ContactBatchWarning{externalapi.ContactBatchWarningEmailNotVerified}
	createdUnproven  = []externalapi.ContactCreateWarning{externalapi.ContactCreateWarningEmailNotVerified}
)

func TestExternalCreateWarnsOfAnAddressItLeavesNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	create := func(in externalapi.CreateContactInput) []externalapi.ContactCreateWarning {
		// test writes: the create is the operation under test
		made, err := c.ContactsCreate(t.Context(), &in, externalapi.ContactsCreateParams{})
		require.NoError(t, err)
		return made.Response.Warnings
	}

	silent := create(externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("silent@verified.example.com")})
	denied := create(externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("denied@verified.example.com"), EmailVerified: externalapi.NewOptBool(false),
	})
	verified := create(externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("said@verified.example.com"), EmailVerified: externalapi.NewOptBool(true),
	})
	noAddress := create(externalapi.CreateContactInput{SubjectID: externalapi.NewOptNilString("no-address")})

	assert.Equal(t, createdUnproven, silent)
	assert.Equal(t, createdUnproven, denied)
	assert.Equal(t, []externalapi.ContactCreateWarning{}, verified)
	assert.Equal(t, []externalapi.ContactCreateWarning{}, noAddress)
}

func TestExternalBatchWarnsOfANewAddressItLeavesNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	created := upsertOne(t, c, &externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress("silent@verified.example.com")})
	consented := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("consented@verified.example.com"), EmailConsent: emailConsentAt(time.Time{}),
	})
	filled := upsertOne(t, c, &externalapi.UpsertContactInput{
		Phone: externalapi.NewOptNilString(fixtures.ContactStarkPhoneOnlyPhone), Email: externalapi.NewOptNilEmailAddress("filled@verified.example.com"),
	})
	replaced := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("verified-1"), Email: externalapi.NewOptNilEmailAddress("moved@verified.example.com"),
	})
	verified := upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("said@verified.example.com"), EmailVerified: externalapi.NewOptBool(true),
	})

	assert.Equal(t, externalapi.ContactBatchStatusCreated, created.Status)
	assert.Equal(t, batchNotVerified, created.Warnings)
	assert.Equal(t, batchNotVerified, consented.Warnings, "a consent verifies no address")
	assert.Equal(t, externalapi.ContactBatchStatusUpdated, filled.Status)
	assert.Equal(t, batchNotVerified, filled.Warnings)
	assert.Equal(t, batchNotVerified, replaced.Warnings)
	assert.Empty(t, verified.Warnings)
}

// Only a new address is news: a repeated sync of an address the Contact holds is not warned of again,
// and neither is one that brings no address.
func TestExternalBatchDoesNotWarnOfAnAddressTheContactHolds(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	again := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("replace-1"), Email: externalapi.NewOptNilEmailAddress(fixtures.ContactReplace1Email),
	})
	noAddress := upsertOne(t, c, &externalapi.UpsertContactInput{SubjectID: externalapi.NewOptNilString("no-address")})
	notTaken := upsertOne(t, c, &externalapi.UpsertContactInput{
		Phone: externalapi.NewOptNilString(fixtures.ContactReplace1Phone), Email: externalapi.NewOptNilEmailAddress("another@verified.example.com"),
	})

	assert.Equal(t, externalapi.ContactBatchStatusUpdated, again.Status)
	assert.Empty(t, again.Warnings)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, noAddress.Status)
	assert.Empty(t, noAddress.Warnings)
	assert.Equal(t, externalapi.ContactBatchStatusUpdated, notTaken.Status)
	assert.Empty(t, notTaken.Warnings)
}

// The warning is a fact of the write: the Workspace's switch changes who is mailed, not what is said.
func TestExternalWarnsOfAnUnverifiedAddressWithTheRuleOnToo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	requireVerifiedAddress(t, env)

	created := upsertOne(t, c, &externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress("silent@verified.example.com")})

	assert.Equal(t, externalapi.ContactBatchStatusCreated, created.Status)
	assert.Equal(t, batchNotVerified, created.Warnings)
}

// A likely typo of the address is told as the batch tells it (ADR 0238), with the address it meant.
func TestExternalCreateWarnsOfALikelyTypo(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	create := func(email externalapi.EmailAddress) externalapi.CreatedContact {
		// test writes: the create is the operation under test
		made, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
			Email: externalapi.NewOptNilEmailAddress(email), EmailVerified: externalapi.NewOptBool(true),
		}, externalapi.ContactsCreateParams{})
		require.NoError(t, err)
		return made.Response
	}

	typo := create("jane@gmial.com")
	fine := create("jane@verified.example.com")

	assert.Equal(t, []externalapi.ContactCreateWarning{externalapi.ContactCreateWarningEmailTypo}, typo.Warnings)
	assert.Equal(t, externalapi.NewNilEmailAddress("jane@gmail.com"), typo.SuggestedEmail)
	assert.Equal(t, []externalapi.ContactCreateWarning{}, fine.Warnings)
	assert.True(t, fine.SuggestedEmail.IsNull())
}

// A PATCH that changes the address answers the Contact alone: `emailVerified` says it, and no warning does.
func TestExternalUpdateCarriesNoWarning(t *testing.T) {
	env := testhelper.Setup(t)
	revision := env.ContactRevision(t.Context(), t, fixtures.ContactAliceID)

	// test writes: the update is the operation under test
	res := send(t, env, env.ScopedBearer(t, apitokens.ScopeContactsWrite), http.MethodPatch,
		"/api/contacts/"+strconv.FormatInt(fixtures.ContactAliceID, 10), `{"email":"moved.alice@example.com"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": strconv.Quote(strconv.FormatInt(revision, 10))})

	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	var answer map[string]any
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &answer))
	assert.Equal(t, "moved.alice@example.com", answer["email"])
	assert.Equal(t, false, answer["emailVerified"])
	assert.NotContains(t, answer, "warnings")
}

// The setup pages of a website and of the HTTP API publish a sample request: sent as it is written
// after the person's registration, it verifies the address.
func TestExternalVerifyAddressExample(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	body, err := os.ReadFile("../../../src/examples/verify-address.json")
	require.NoError(t, err)
	registered := upsertOne(t, c, &externalapi.UpsertContactInput{
		SubjectID: externalapi.NewOptNilString("user_42"), Email: externalapi.NewOptNilEmailAddress("ada@example.com"),
	})
	before := readContact(t, c, testhelper.Key(registered.ContactID.Value))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/contacts/batch", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+env.ScopedBearer(t, apitokens.ScopeContactsWrite))
	// test writes: the example is the operation under test
	res := env.Serve(req)
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	after := readContact(t, c, testhelper.Key(registered.ContactID.Value))

	assert.False(t, before.EmailVerified)
	assert.True(t, after.EmailVerified)
}
