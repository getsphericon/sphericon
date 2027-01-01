package external_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/hook"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

func TestExternalContactsUpdatePersistsAttributesAndCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	got, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{
		FirstName: externalapi.NewOptNilContactName("Alicia"),
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"plan": jx.Raw(`"pro"`), "seats": jx.Raw(`9007199254740993`), "balance": jx.Raw(`1234567890.123456789`),
		}),
	}, externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactAliceID), IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(entityIDString(fixtures.ContactAliceID))))})
	require.NoError(t, err)
	assert.Equal(t, "Alicia", string(got.Response.FirstName.Value))

	stored, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, "Alicia", *stored.FirstName)
	assert.Equal(t, "pro", stored.CustomFields["plan"])
	assert.Equal(t, json.Number("9007199254740993"), stored.CustomFields["seats"])
	assert.Equal(t, "9007199254740993", string(got.Response.CustomFields.Value["seats"]))
	assert.Equal(t, "1234567890.123456789", string(got.Response.CustomFields.Value["balance"]))
	assert.Equal(t, fixtures.ContactAliceEmail, stored.Email.String(), "an absent email is left alone")
	field, err := env.Unscoped.CustomField.Query().Where(customfield.WorkspaceID(fixtures.AcmeID), customfield.Key("seats")).Only(ctx)
	require.NoError(t, err, "the field is declared by use")
	assert.Equal(t, customfieldtype.Number, field.Type, "the field is declared by use, typed")
}

func TestAnUnstorableNumberIsRefusedAtItsCustomField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"balance": jx.Raw(`{"values":[1e-20000]}`),
		}),
	}, externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactAliceID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, fixtures.ContactAliceID))})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/customFields/balance")
	stored := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	assert.NotContains(t, stored.CustomFields, "balance")
}

// Isolated: the unique violation aborts this test's transaction.
func TestExternalContactsUpdateConflictNamesTheField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
	}, externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactAliceID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(entityIDString(fixtures.ContactAliceID))))})

	conflict := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.FieldDetails(conflict.Errors), "/email")
}

func TestExternalContactsAreWorkspaceScoped(t *testing.T) {
	foreign := entityIDString(fixtures.ContactGlobexID)
	for name, request := range map[string]func(*testing.T, *testhelper.TestEnv, *externalapi.Client) error{
		"read": func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			_, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ContactID: foreign})
			return err
		},
		"update": func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			_, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Hijack")},
				externalapi.ContactsUpdateParams{ContactID: foreign, IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(foreign)))})
			return err
		},
		"erase": func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) error {
			t.Helper()
			return c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: foreign})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
			before := env.Unscoped.Contact.GetX(t.Context(), testhelper.Key(foreign))

			err := request(t, env, c)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			still := env.Unscoped.Contact.GetX(t.Context(), testhelper.Key(foreign))
			assert.Equal(t, before.FirstName, still.FirstName, "the foreign contact is untouched")
		})
	}
}

func TestExternalContactsBatchUpsertCarriesCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	out, err := c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		Email: externalapi.NewOptNilEmailAddress("batch.cf@example.com"),
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"tier": jx.Raw(`"gold"`),
		}),
	}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	indexes := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0}, indexes)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, out.Results[0].Status)
	stored, err := env.Unscoped.Contact.Get(ctx, testhelper.Key(out.Results[0].ContactID.Value))
	require.NoError(t, err)
	assert.Equal(t, "gold", stored.CustomFields["tier"])
}

func TestABatchDistinguishesATakenPhoneWarningFromAMissingIdentityFailure(t *testing.T) {
	env := testhelper.Setup(t)
	taken := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactExportSubjectID).Phone
	require.NotNil(t, taken)

	out, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{
			{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail), Phone: externalapi.NewOptNilString(*taken)},
			{FirstName: externalapi.NewOptNilContactName("Nobody")},
		},
	}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	indexes := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1}, indexes)

	assert.Equal(t, externalapi.ContactBatchStatusUpdated, out.Results[0].Status)
	assert.Equal(t, []externalapi.ContactBatchWarning{externalapi.ContactBatchWarningKeysNameTwoContacts}, out.Results[0].Warnings)
	assert.True(t, out.Results[0].Error.Null)
	assert.Equal(t, externalapi.ContactBatchStatusFailed, out.Results[1].Status)
	assert.Equal(t, contacts.ErrIdentityRequired.Message(), out.Results[1].Error.Value.Detail.Or(""))
}

// errStorageDown is a storage failure whose words name an address the caller must never see.
var errStorageDown = errors.New("pq: connection refused at 10.0.0.3")

// isContact is the condition of a hook that touches only Contact writes.
func isContact(_ context.Context, m ent.Mutation) bool { return m.Type() == ent.TypeContact }

// A batch item that fails in storage is an internal error to the caller: what the database
// said never leaks.
func TestABatchItemStorageFailureHidesTheCause(t *testing.T) {
	env := testhelper.Setup(t)
	env.DB.Use(hook.If(hook.FixedError(errStorageDown), isContact))

	out, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{{Email: externalapi.NewOptNilEmailAddress("batch.down@example.com")}},
	}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	indexes := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0}, indexes)

	assert.Equal(t, externalapi.ContactBatchStatusFailed, out.Results[0].Status)
	problem := out.Results[0].Error.Value
	assert.Equal(t, externalapi.ProblemCodeInternalError, problem.Code)
	assert.Equal(t, int32(http.StatusInternalServerError), problem.Status.Or(0))
	assert.Empty(t, problem.Detail.Or(""), "what the database said never reaches the caller")
}

// JSON Merge Patch on update, as on /ui: an explicit null clears an optional field
// and an absent key leaves it unchanged. The contract declares every field nullable.
func TestExternalContactsUpdateNullClearsAbsentKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	var null externalapi.OptNilContactName
	null.SetToNull()
	got, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{FirstName: null},
		externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactAliceID), IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(entityIDString(fixtures.ContactAliceID))))})
	require.NoError(t, err)
	assert.Empty(t, got.Response.FirstName.Value, "first name cleared by explicit null")

	stored, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Nil(t, stored.FirstName, "the clear is persisted")
	assert.Equal(t, "Smith", *stored.LastName, "an absent last name is kept")
	assert.Equal(t, fixtures.ContactAliceEmail, stored.Email.String(), "an absent email is kept")
}
