package external_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The System events a Contact's Tags record (#897): one only when the Tag set changed.
// Fixtures: Alice has the Tag vip, Bob has no Tags.
func TestApplyingATagRecordsTaggedOnlyWhenTheContactLackedIt(t *testing.T) {
	for name, tc := range map[string]struct {
		contact  int64
		recorded []string
	}{
		"the Contact lacks it": {fixtures.ContactBobID, []string{"vip"}},
		"the Contact has it":   {fixtures.ContactAliceID, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			params := externalapi.TagsApplyParams{ContactID: entityIDString(tc.contact)}

			_, err := c.TagsApply(t.Context(), &externalapi.ApplyTagInput{Name: "vip"}, params)

			require.NoError(t, err)
			queued := env.QueuedMatching(t, systemevent.ContactTagged, map[string]any{"contactId": tc.contact})
			tags := lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["tag"]) })
			assert.Equal(t, tc.recorded, tags)
		})
	}
}

func TestRemovingATagRecordsUntaggedOnlyWhenTheContactHadIt(t *testing.T) {
	for name, tc := range map[string]struct {
		contact  int64
		recorded []string
	}{
		"the Contact has it":   {fixtures.ContactAliceID, []string{"vip"}},
		"the Contact lacks it": {fixtures.ContactBobID, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			params := externalapi.TagsRemoveParams{ContactID: entityIDString(tc.contact), TagID: entityIDString(fixtures.TagVipID)}

			err := c.TagsRemove(t.Context(), params)

			require.NoError(t, err)
			queued := env.QueuedMatching(t, systemevent.ContactUntagged, map[string]any{"contactId": tc.contact})
			tags := lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["tag"]) })
			assert.Equal(t, tc.recorded, tags)
		})
	}
}

// A Contact's update replaces its Custom fields: a field it drops is cleared, one it changes is
// set, one it repeats (a number written another way included) records nothing. Fixtures: Liam has
// plan pro, signup_source youtube, courses_completed 3 and is_trial false, Bob has none.
func TestContactUpdateRecordsFieldChanges(t *testing.T) {
	for name, tc := range map[string]struct {
		contact int64
		fields  externalapi.JSONObject
		changes []map[string]any
	}{
		"a Contact with none takes two": {
			fixtures.ContactBobID,
			externalapi.JSONObject{"plan": jx.Raw(`"pro"`), "seats": jx.Raw(`4`)},
			[]map[string]any{{"key": "plan", "value": "pro"}, {"key": "seats", "value": json.Number("4")}},
		},
		"the same values, a number written another way": {
			fixtures.ContactLiamID,
			externalapi.JSONObject{"plan": jx.Raw(`"pro"`), "signup_source": jx.Raw(`"youtube"`), "courses_completed": jx.Raw(`3.0`), "is_trial": jx.Raw(`false`)},
			[]map[string]any{},
		},
		"one changed and one dropped": {
			fixtures.ContactLiamID,
			externalapi.JSONObject{"plan": jx.Raw(`"pro"`), "signup_source": jx.Raw(`"youtube"`), "courses_completed": jx.Raw(`5`)},
			[]map[string]any{{"key": "courses_completed", "value": json.Number("5")}, {"key": "is_trial", "value": nil}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			params := externalapi.ContactsUpdateParams{ContactID: entityIDString(tc.contact), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, tc.contact))}
			form := &externalapi.UpdateContactInput{CustomFields: externalapi.NewOptNilJSONObject(tc.fields)}

			_, err := c.ContactsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			changes := env.FieldChanges(t)
			assert.ElementsMatch(t, tc.changes, changes)
		})
	}
}

// fieldChangeProperties are the properties of the field changes stored for the Contact by a write of
// this test: those the fixtures hold are older.
func fieldChangeProperties(t *testing.T, env *testhelper.TestEnv, contactID int64) []map[string]any {
	t.Helper()
	ofContact := lo.Filter(env.StoredEvents(t, systemevent.ContactFieldChanged), func(e *ent.Event, _ int) bool {
		return lo.FromPtr(e.ContactID) == contactID
	})
	return lo.Map(ofContact, func(e *ent.Event, _ int) map[string]any { return e.Properties })
}

// A core field's change says which field it is and whether it was set or cleared. A field given the
// value it has is no change, and the address is not one of the recorded fields.
func TestContactUpdateRecordsCoreFieldChanges(t *testing.T) {
	for name, tc := range map[string]struct {
		form     externalapi.UpdateContactInput
		recorded []map[string]any
	}{
		"a first name set": {
			externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Jordan")},
			[]map[string]any{{"fieldKind": "core", "coreField": "firstName", "operation": "set", "newValue": "Jordan"}},
		},
		"a first name cleared": {
			externalapi.UpdateContactInput{FirstName: externalapi.OptNilContactName{Set: true, Null: true}},
			[]map[string]any{{"fieldKind": "core", "coreField": "firstName", "operation": "cleared"}},
		},
		"the first name he has": {
			externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Liam")},
			[]map[string]any{},
		},
		"another address": {
			externalapi.UpdateContactInput{Email: externalapi.NewOptNilEmailAddress("profile-new-address@example.com")},
			[]map[string]any{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			params := externalapi.ContactsUpdateParams{
				ContactID: entityIDString(fixtures.ContactLiamID),
				IfMatch:   testhelper.ETag(env.ContactRevision(t.Context(), t, fixtures.ContactLiamID)),
			}

			_, err := c.ContactsUpdate(t.Context(), &tc.form, params)

			require.NoError(t, err)
			recorded := fieldChangeProperties(t, env, fixtures.ContactLiamID)
			assert.Equal(t, tc.recorded, recorded)
		})
	}
}

// A Custom field's change is stored with its key, its operation and its new value.
func TestContactUpdateStoresACustomFieldChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	params := externalapi.ContactsUpdateParams{
		ContactID: entityIDString(fixtures.ContactBobID),
		IfMatch:   testhelper.ETag(env.ContactRevision(t.Context(), t, fixtures.ContactBobID)),
	}
	form := &externalapi.UpdateContactInput{CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"team"`)})}

	_, err := c.ContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	recorded := fieldChangeProperties(t, env, fixtures.ContactBobID)
	assert.Equal(t, []map[string]any{{"fieldKind": "custom", "customFieldKey": "plan", "operation": "set", "newValue": "team"}}, recorded)
}

// A created Contact records how it was created and the Custom fields it was given.
func TestContactCreateRecordsItsSourceAndFields(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	form := &externalapi.CreateContactInput{
		Email:        externalapi.NewOptNilEmailAddress("profile-events@example.com"),
		FirstName:    externalapi.NewOptNilContactName("Taylor"),
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"pro"`)}),
	}

	created, err := c.ContactsCreate(t.Context(), form, externalapi.ContactsCreateParams{})

	require.NoError(t, err)
	id := testhelper.Key(created.Response.ID)
	ofContact := lo.Filter(env.StoredEvents(t, systemevent.ContactCreated, systemevent.ContactFieldChanged), func(e *ent.Event, _ int) bool {
		return lo.FromPtr(e.ContactID) == id
	})
	recorded := lo.Map(ofContact, func(e *ent.Event, _ int) map[string]any {
		return map[string]any{"action": e.Action, "properties": e.Properties}
	})
	assert.ElementsMatch(t, []map[string]any{
		{"action": systemevent.ContactCreated, "properties": map[string]any{"createdVia": "api"}},
		{"action": systemevent.ContactFieldChanged, "properties": map[string]any{"fieldKind": "custom", "customFieldKey": "plan", "operation": "set", "newValue": "pro"}},
	}, recorded)
}

// Erasing a Contact takes its recorded field changes with it (fixtures: Vera of Relay has one).
func TestErasingAContactRemovesItsFieldChanges(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayID, apitokens.ScopeContactsErase))
	params := externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactRelayVeraID)}

	err := c.ContactsDelete(t.Context(), params)

	require.NoError(t, err)
	left := env.Unscoped.Event.Query().
		Where(event.WorkspaceID(fixtures.RelayID), event.ActionEQ(systemevent.ContactFieldChanged)).IDsX(t.Context())
	assert.Empty(t, left)
}

// An import brings earlier state: it records no Custom field change (#897), only the Contacts it
// creates.
func TestBatchImportRecordsNoFieldChanges(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{
			Email:        externalapi.NewOptNilEmailAddress("imported@example.org"),
			CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"pro"`)}),
		},
		{
			Email:        externalapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
			CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"team"`)}),
		},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	changes := env.FieldChanges(t)
	created := env.QueuedMessages(t, systemevent.ContactCreated)
	createdEmails := lo.Map(created, func(m testhelper.QueuedMessage, _ int) any { return m.Data["email"] })

	assert.Empty(t, changes)
	assert.Equal(t, []any{"imported@example.org"}, createdEmails, "the import still records the Contact it creates")
}
