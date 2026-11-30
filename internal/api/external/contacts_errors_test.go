package external_test

import (
	"context"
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
)

func TestExternalContactsUpdatePersistsAttributesAndCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	got, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{Revision: externalapi.Revision(env.ContactRevision(ctx, t, int64(entityIDString(fixtures.ContactAliceID)))),
		FirstName: externalapi.NewOptNilString("Alicia"),
		CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{
			"plan": jx.Raw(`"pro"`), "seats": jx.Raw(`4`),
		}),
	}, externalapi.ContactsUpdateParams{ID: entityIDString(fixtures.ContactAliceID)})
	require.NoError(t, err)
	assert.Equal(t, "Alicia", got.FirstName.Value)

	stored, err := env.DB.Contact.Get(ctx, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, "Alicia", *stored.FirstName)
	assert.Equal(t, "pro", stored.CustomFields["plan"])
	assert.EqualValues(t, 4, stored.CustomFields["seats"])
	assert.Equal(t, fixtures.ContactAliceEmail, *stored.Email, "an absent email is left alone")
	field, err := env.DB.CustomField.Query().Where(customfield.WorkspaceID(fixtures.AcmeID), customfield.Key("seats")).Only(ctx)
	require.NoError(t, err, "the field is declared by use")
	assert.Equal(t, customfield.TypeNumber, field.Type, "the field is declared by use, typed")
}

// Isolated: the unique violation aborts this test's transaction.
func TestExternalContactsUpdateConflictNamesTheField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	_, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{Revision: externalapi.Revision(env.ContactRevision(t.Context(), t, int64(entityIDString(fixtures.ContactAliceID)))),
		Email: externalapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
	}, externalapi.ContactsUpdateParams{ID: entityIDString(fixtures.ContactAliceID)})
	conflict := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Errors.Value, "email")
}

func TestExternalContactsAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	foreign := entityIDString(fixtures.ContactGlobexID)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	before := env.DB.Contact.GetX(ctx, int64(foreign))

	_, err := c.ContactsGet(ctx, externalapi.ContactsGetParams{ID: foreign})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{Revision: externalapi.Revision(env.ContactRevision(ctx, t, int64(foreign))), FirstName: externalapi.NewOptNilString("Hijack")}, externalapi.ContactsUpdateParams{ID: foreign})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	err = c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: foreign})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	still, err := env.DB.Contact.Get(ctx, int64(foreign))
	require.NoError(t, err)
	assert.Equal(t, before.FirstName, still.FirstName, "the foreign contact is untouched")

	_, err = c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{Revision: externalapi.Revision(env.ContactRevision(ctx, t, int64(999999)))}, externalapi.ContactsUpdateParams{ID: 999999})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	err = c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: 999999})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalContactsListRequiresReadScopeAndPaginates(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsList(ctx, externalapi.ContactsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	contactIDs := func(items []externalapi.ContactResource) []externalapi.EntityId {
		return lo.Map(items, func(it externalapi.ContactResource, _ int) externalapi.EntityId { return it.ID })
	}
	firstTwo, err := c.ContactsList(ctx, externalapi.ContactsListParams{PageSize: externalapi.NewOptInt32(2)})
	require.NoError(t, err)
	both := contactIDs(firstTwo.Items)

	p1, err := c.ContactsList(ctx, externalapi.ContactsListParams{PageSize: externalapi.NewOptInt32(1)})
	require.NoError(t, err)
	require.Greater(t, p1.TotalItems, int32(1))
	first := contactIDs(p1.Items)
	require.Equal(t, both[:1], first)
	assert.Equal(t, p1.TotalItems, p1.TotalPages, "one item per page")

	p2, err := c.ContactsList(ctx, externalapi.ContactsListParams{PageSize: externalapi.NewOptInt32(1), Page: externalapi.NewOptInt32(2)})
	require.NoError(t, err)
	second := contactIDs(p2.Items)
	require.Equal(t, both[1:], second)
	assert.NotEqual(t, p1.Items[0].ID, p2.Items[0].ID)
}

func TestExternalContactsBatchUpsertCarriesCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	out, err := c.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		Email: externalapi.NewOptNilEmailAddress("batch.cf@example.com"),
		CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{
			"tier": jx.Raw(`"gold"`),
		}),
	}}})
	require.NoError(t, err)
	indexes := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0}, indexes)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, out.Results[0].Status)
	stored, err := env.DB.Contact.Get(ctx, int64(out.Results[0].ContactId.Value))
	require.NoError(t, err)
	assert.Equal(t, "gold", stored.CustomFields["tier"])
}

// A batch item's failure is worded for the caller: a conflict and a missing alias key say
// so in the module's own words.
func TestABatchItemFailureIsWordedForTheCaller(t *testing.T) {
	env := testhelper.Setup(t)
	taken := env.DB.Contact.GetX(t.Context(), fixtures.ContactExportSubjectID).Phone
	require.NotNil(t, taken)

	out, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{
			{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail), Phone: externalapi.NewOptNilString(*taken)},
			{FirstName: externalapi.NewOptNilString("Nobody")},
		},
	})
	require.NoError(t, err)
	indexes := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1}, indexes)

	assert.Equal(t, contacts.ErrPhoneTaken.Message(), out.Results[0].Error.Or(""))
	assert.Equal(t, contacts.ErrIdentityRequired.Message(), out.Results[1].Error.Or(""))
}

// errStorageDown is a storage failure whose words name an address the caller must never see.
var errStorageDown = errors.New("pq: connection refused at 10.0.0.3")

// isContact is the condition of a hook that touches only Contact writes.
func isContact(_ context.Context, m ent.Mutation) bool { return m.Type() == ent.TypeContact }

// A batch item that fails in storage is an internal error to the caller: what the database
// said never leaks.
func TestABatchItemStorageFailureHidesTheCause(t *testing.T) {
	env := testhelper.Setup(t)
	env.Bus.Use(hook.If(hook.FixedError(errStorageDown), isContact))

	out, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{{Email: externalapi.NewOptNilEmailAddress("batch.down@example.com")}},
	})
	require.NoError(t, err)
	indexes := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0}, indexes)

	assert.Equal(t, externalapi.ContactBatchStatusFailed, out.Results[0].Status)
	assert.Equal(t, "internal error", out.Results[0].Error.Or(""))
}

// JSON Merge Patch on update, as on /site: an explicit null clears an optional field
// and an absent key leaves it unchanged. The contract declares every field nullable.
func TestExternalContactsUpdateNullClearsAbsentKeeps(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	var null externalapi.OptNilString
	null.SetToNull()
	got, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{Revision: externalapi.Revision(env.ContactRevision(ctx, t, int64(entityIDString(fixtures.ContactAliceID)))), FirstName: null},
		externalapi.ContactsUpdateParams{ID: entityIDString(fixtures.ContactAliceID)})
	require.NoError(t, err)
	assert.Empty(t, got.FirstName.Value, "first name cleared by explicit null")

	stored, err := env.DB.Contact.Get(ctx, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Nil(t, stored.FirstName, "the clear is persisted")
	assert.Equal(t, "Smith", *stored.LastName, "an absent last name is kept")
	assert.Equal(t, fixtures.ContactAliceEmail, *stored.Email, "an absent email is kept")
}
