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
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The answer of a write says that it left a new address not verified (ADR 0428), and refuses nothing.

var (
	batchNotVerified = []externalapi.ContactBatchWarning{externalapi.ContactBatchWarningEmailNotVerified}
	createdUnproven  = []externalapi.ContactCreateWarning{externalapi.ContactCreateWarningEmailNotVerified}
)

// createWarnings creates the Contact and returns what the answer warns of.
func createWarnings(t *testing.T, c *externalapi.Client, in *externalapi.CreateContactInput) externalapi.CreatedContact {
	t.Helper()
	// test writes: the create is the operation under test
	made, err := c.ContactsCreate(t.Context(), in, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	return made.Response
}

func TestExternalCreateWarnsOfAnAddressItLeavesNotVerified(t *testing.T) {
	email := externalapi.NewOptNilEmailAddress
	for name, tc := range map[string]struct {
		form externalapi.CreateContactInput
		want []externalapi.ContactCreateWarning
	}{
		"silent":     {externalapi.CreateContactInput{Email: email("silent@verified.example.com")}, createdUnproven},
		"denied":     {externalapi.CreateContactInput{Email: email("denied@verified.example.com"), EmailVerified: externalapi.NewOptBool(false)}, createdUnproven},
		"verified":   {externalapi.CreateContactInput{Email: email("said@verified.example.com"), EmailVerified: externalapi.NewOptBool(true)}, []externalapi.ContactCreateWarning{}},
		"no address": {externalapi.CreateContactInput{SubjectID: externalapi.NewOptNilString("no-address")}, []externalapi.ContactCreateWarning{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)

			created := createWarnings(t, c, &tc.form)

			assert.Equal(t, tc.want, created.Warnings)
		})
	}
}

// Only a new address is news: a repeated sync of an address the Contact holds is not warned of again,
// and neither is one that brings no address.
func TestExternalBatchWarnsOfANewAddressItLeavesNotVerified(t *testing.T) {
	created, updated := externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusUpdated
	email := func(address string) externalapi.OptNilEmailAddress {
		return externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(address))
	}
	subject := externalapi.NewOptNilString
	for name, tc := range map[string]struct {
		item     externalapi.UpsertContactInput
		status   externalapi.ContactBatchStatus
		warnings []externalapi.ContactBatchWarning
	}{
		"a new Contact": {externalapi.UpsertContactInput{Email: email("silent@verified.example.com")}, created, batchNotVerified},
		"a consent verifies no address": {
			externalapi.UpsertContactInput{Email: email("consented@verified.example.com"), EmailConsent: emailConsentAt(time.Time{})},
			created, batchNotVerified,
		},
		"an address filled in": {
			externalapi.UpsertContactInput{Phone: externalapi.NewOptNilString(fixtures.ContactStarkPhoneOnlyPhone), Email: email("filled@verified.example.com")},
			updated, batchNotVerified,
		},
		"an address replaced": {externalapi.UpsertContactInput{SubjectID: subject("verified-1"), Email: email("moved@verified.example.com")}, updated, batchNotVerified},
		"a verified address": {
			externalapi.UpsertContactInput{Email: email("said@verified.example.com"), EmailVerified: externalapi.NewOptBool(true)},
			created, nil,
		},
		"an address the Contact holds": {externalapi.UpsertContactInput{SubjectID: subject("replace-1"), Email: email(fixtures.ContactReplace1Email)}, updated, nil},
		"no address":                   {externalapi.UpsertContactInput{SubjectID: subject("no-address")}, created, nil},
		"an address not taken": {
			externalapi.UpsertContactInput{Phone: externalapi.NewOptNilString(fixtures.ContactReplace1Phone), Email: email("another@verified.example.com")},
			updated, nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)

			result := upsertOne(t, c, &tc.item)

			assert.Equal(t, tc.status, result.Status)
			assert.ElementsMatch(t, tc.warnings, result.Warnings)
		})
	}
}

// The warning is a fact of the write: the Workspace's switch changes who is mailed, not what is said.
// PeopleDesk has the rule off.
func TestExternalWarnsOfAnUnverifiedAddressWithTheRuleOffToo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeContactsWrite))

	created := upsertOne(t, c, &externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress("silent@verified.example.com")})

	assert.Equal(t, externalapi.ContactBatchStatusCreated, created.Status)
	assert.Equal(t, batchNotVerified, created.Warnings)
}

// A likely typo of the address is told as the batch tells it (ADR 0238), with the address it meant.
func TestExternalCreateWarnsOfALikelyTypo(t *testing.T) {
	for name, tc := range map[string]struct {
		address   externalapi.EmailAddress
		warnings  []externalapi.ContactCreateWarning
		suggested externalapi.NilEmailAddress
	}{
		"a typo": {"jane@gmial.com", []externalapi.ContactCreateWarning{externalapi.ContactCreateWarningEmailTypo}, externalapi.NewNilEmailAddress("jane@gmail.com")},
		"fine":   {"jane@verified.example.com", []externalapi.ContactCreateWarning{}, externalapi.NilEmailAddress{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)

			created := createWarnings(t, c, &externalapi.CreateContactInput{
				Email: externalapi.NewOptNilEmailAddress(tc.address), EmailVerified: externalapi.NewOptBool(true),
			})

			assert.Equal(t, tc.warnings, created.Warnings)
			assert.Equal(t, tc.suggested, created.SuggestedEmail)
		})
	}
}

// A PATCH that changes the address answers the Contact alone: `emailVerified` says it, and no warning does.
func TestExternalUpdateCarriesNoWarning(t *testing.T) {
	env := testhelper.Setup(t)
	revision := env.ContactRevision(t.Context(), t, fixtures.ContactAliceID)

	// test writes: the update is the operation under test
	res := send(t, env, env.ScopedBearer(t, apitokens.ScopeContactsWrite), http.MethodPatch,
		apilinks.ContactsGet(testhelper.ID(fixtures.ContactAliceID)).String(), `{"email":"moved.alice@example.com"}`,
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
	body, err := os.ReadFile("../../../src/examples/verify-address.json")
	require.NoError(t, err)
	before := storedContact(t, env, fixtures.ContactVerifySampleID)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/contacts/batch", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+env.ScopedBearerFor(t, fixtures.StarkID, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))
	// test writes: the example is the operation under test
	res := env.Serve(req)
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())

	assert.Nil(t, before.EmailVerifiedAt)
	after := storedContact(t, env, fixtures.ContactVerifySampleID)
	assert.NotNil(t, after.EmailVerifiedAt)
}
