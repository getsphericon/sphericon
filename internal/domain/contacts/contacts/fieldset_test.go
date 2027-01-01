package contacts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contactdate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// literalWrite is the Set field that gives the Custom field of the key a value, and clearWrite the
// one that clears it.
func literalWrite(key string, value any) contacts.FieldWrite {
	return contacts.FieldWrite{Set: ruleaction.SetFieldMember{Field: key, Value: ruleaction.Value{Kind: ruleaction.Literal, Literal: value}}}
}

func clearWrite(key string) contacts.FieldWrite {
	return contacts.FieldWrite{Set: ruleaction.SetFieldMember{Field: key, Value: ruleaction.Value{Kind: ruleaction.Clear}}}
}

// The single-field writer (ADR 0125) writes one Custom field of the catalogue or clears it, moves
// the Contact's revision on a change, and records contact.field_changed only when the value
// changes.
func TestSettingOneFieldRecordsTheChangeOnceAndClearingRemovesIt(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	before, err := m.Get(ctx, acme, fixtures.ContactBobID)
	require.NoError(t, err)

	require.NoError(t, m.WriteField(ctx, acme, fixtures.ContactBobID, literalWrite(fixtures.CustomFieldAcmePlanKey, "pro")))
	require.NoError(t, m.WriteField(ctx, acme, fixtures.ContactBobID, literalWrite(fixtures.CustomFieldAcmePlanKey, "pro")))

	got, err := m.Get(ctx, acme, fixtures.ContactBobID)
	require.NoError(t, err)
	assert.Equal(t, "pro", got.CustomFields[fixtures.CustomFieldAcmePlanKey])
	assert.Equal(t, before.Revision+1, got.Revision, "the revision moves once, on the change")
	changes := env.FieldChanges(t)
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "pro"}}, changes, "the same value again records nothing")

	require.NoError(t, m.WriteField(ctx, acme, fixtures.ContactBobID, clearWrite(fixtures.CustomFieldAcmePlanKey)))
	require.NoError(t, m.WriteField(ctx, acme, fixtures.ContactBobID, clearWrite(fixtures.CustomFieldAcmePlanKey)))

	cleared, err := m.Get(ctx, acme, fixtures.ContactBobID)
	require.NoError(t, err)
	assert.NotContains(t, cleared.CustomFields, fixtures.CustomFieldAcmePlanKey)
	changes = env.FieldChanges(t)
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "pro"}, {"key": "plan", "value": nil}}, changes, "a clear records once, without a value")
}

func TestSettingAFieldRefusesWhatTheCatalogueOrTheTypeDoesNotTake(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	require.ErrorIs(t, m.WriteField(ctx, acme, fixtures.ContactBobID, literalWrite("no_such_field", "x")), contacts.ErrCustomFieldNotFound, "it never creates a field")
	require.ErrorIs(t, m.WriteField(ctx, acme, fixtures.ContactBobID, literalWrite("email", "x@example.com")), contacts.ErrCustomFieldNotFound, "it never writes a core field")
	require.ErrorIs(t, m.WriteField(ctx, acme, fixtures.ContactBobID, literalWrite("courses_completed", "42")), contacts.ErrCustomFieldType, `"42" is no number`)
	require.ErrorIs(t, m.WriteField(ctx, acme, fixtures.ContactBobID, literalWrite("plan", map[string]any{"a": 1.0})), contacts.ErrCustomFieldType)
	require.ErrorIs(t, m.WriteField(ctx, acme, 999999, literalWrite(fixtures.CustomFieldAcmePlanKey, "pro")), contacts.ErrNotFound)

	changes := env.FieldChanges(t)
	assert.Empty(t, changes)
	got, err := m.Get(ctx, acme, fixtures.ContactBobID)
	require.NoError(t, err)
	assert.Empty(t, got.CustomFields)
}

// A write of a datetime field without the send-lock mark lifts the mark an earlier write of it made
// through an Agent connection without mcp:send (ADR 0132, ADR 0126).
func TestSettingADateFieldLiftsTheSendLockOfAnEarlierWrite(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	email := "bob@example.com"
	// test writes: the send-locked write of the date, as an Agent connection without mcp:send makes it
	_, err := m.Upsert(events.SendLocked(ctx), acme, createdvia.API, contacts.UpsertInput{
		Email:        &email,
		CustomFields: map[string]any{fixtures.CustomFieldAcmeTrialEndsAtKey: "2027-03-01"},
	})
	require.NoError(t, err)
	locked := func() bool {
		row, err := env.Unscoped.ContactDate.Query().Where(contactdate.ContactID(fixtures.ContactBobID), contactdate.Key(fixtures.CustomFieldAcmeTrialEndsAtKey)).Only(ctx)
		require.NoError(t, err)
		return row.SendLocked
	}
	require.True(t, locked())

	require.NoError(t, m.WriteField(ctx, acme, fixtures.ContactBobID, literalWrite(fixtures.CustomFieldAcmeTrialEndsAtKey, "2027-03-01")))
	assert.True(t, locked(), "the same date changes nothing")

	require.NoError(t, m.WriteField(ctx, acme, fixtures.ContactBobID, literalWrite(fixtures.CustomFieldAcmeTrialEndsAtKey, time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339))))
	assert.False(t, locked(), "a write without the mark lifts it")
}

// A write that cannot be done is refused with the sentinel of its kind, which a Rule's Set field and
// an Automation's Set field step both map to a skip reason: a source with no such property, a literal
// the field's type does not read (a field retyped since the save, the same refusal as a copied value)
// and a field the catalogue lacks.
func TestAFieldWriteThatCannotBeDoneIsRefusedWithTheSentinelOfItsKind(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	property := ruleaction.SetFieldMember{Field: fixtures.CustomFieldAcmePlanKey, Value: ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceTrigger, Key: "plan"}}
	literal := ruleaction.SetFieldMember{Field: "courses_completed", Value: ruleaction.Value{Kind: ruleaction.Literal, Literal: "42"}}
	gone := ruleaction.SetFieldMember{Field: "no_such_field", Value: ruleaction.Value{Kind: ruleaction.Clear}}

	require.ErrorIs(t, m.WriteField(ctx, acme, fixtures.ContactBobID, contacts.FieldWrite{Set: property, Source: map[string]any{"other": 1}}), contacts.ErrNoSuchProperty)
	require.ErrorIs(t, m.WriteField(ctx, acme, fixtures.ContactBobID, contacts.FieldWrite{Set: literal, Source: nil}), contacts.ErrCustomFieldType)
	require.ErrorIs(t, m.WriteField(ctx, acme, fixtures.ContactBobID, contacts.FieldWrite{Set: gone, Source: nil}), contacts.ErrCustomFieldNotFound)
}

func TestTheCatalogueCheckOfASetFieldRefusesAMissingFieldAndALiteralTheTypeDoesNotRead(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	fields, err := m.CustomFieldsByKey(ctx, acme, []string{fixtures.CustomFieldAcmePlanKey, "courses_completed"})
	require.NoError(t, err)

	require.NoError(t, contacts.CheckFieldWrite(fields[fixtures.CustomFieldAcmePlanKey], ruleaction.SetFieldMember{Field: fixtures.CustomFieldAcmePlanKey, Value: ruleaction.Value{Kind: ruleaction.Literal, Literal: "pro"}}))
	require.ErrorIs(t, contacts.CheckFieldWrite(fields["nope"], ruleaction.SetFieldMember{Field: "nope", Value: ruleaction.Value{Kind: ruleaction.Clear}}), contacts.ErrFieldWriteUnknown)
	require.ErrorIs(t, contacts.CheckFieldWrite(fields["courses_completed"], ruleaction.SetFieldMember{Field: "courses_completed", Value: ruleaction.Value{Kind: ruleaction.Literal, Literal: "42"}}), contacts.ErrCustomFieldType)
}

// A Member's edit in the frontend (ADR 0415) changes the fields it names and no other: it writes and
// clears by key, records each change once, and takes a value equal to the stored one unchecked.
func TestAnEditOfCustomFieldsChangesTheNamedOnesAlone(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	before, err := m.Get(ctx, acme, fixtures.ContactLiamID)
	require.NoError(t, err)
	require.Equal(t, "pro", before.CustomFields["plan"])
	require.Equal(t, "youtube", before.CustomFields["signup_source"])

	got, err := m.Update(ctx, acme, fixtures.ContactLiamID, contacts.UpdateInput{
		Origin: createdvia.Manual,
		CustomFieldEdits: map[string]any{
			"plan": " team ", "signup_source": " ", "is_trial": nil,
			"courses_completed": before.CustomFields["courses_completed"], "trial_ends_at": nil,
		},
	})
	require.NoError(t, err)
	changes := env.FieldChanges(t)

	assert.Equal(t, map[string]any{"plan": "team", "courses_completed": before.CustomFields["courses_completed"]}, map[string]any(got.CustomFields))
	assert.Equal(t, []map[string]any{
		{"key": "is_trial", "value": nil}, {"key": "plan", "value": "team"}, {"key": "signup_source", "value": nil},
	}, changes)
}

// An edit declares no field and coerces no value, and a refused one writes nothing.
func TestAnEditOfCustomFieldsIsRefusedByTheCatalogue(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	before, err := m.Get(ctx, acme, fixtures.ContactLiamID)
	require.NoError(t, err)

	for _, tc := range []struct {
		name  string
		edits map[string]any
		want  error
	}{
		{"an unknown key", map[string]any{"plan": "team", "no_such_field": "x"}, contacts.ErrFieldWriteUnknown},
		{"a core attribute", map[string]any{"email": "x@example.com"}, contacts.ErrFieldWriteUnknown},
		{"a text for a number", map[string]any{"courses_completed": "42"}, contacts.ErrCustomFieldType},
		{"no date", map[string]any{"trial_ends_at": "tomorrow"}, contacts.ErrCustomFieldType},
	} {
		_, err := m.Update(ctx, acme, fixtures.ContactLiamID, contacts.UpdateInput{Origin: createdvia.Manual, CustomFieldEdits: tc.edits})
		require.ErrorIs(t, err, tc.want, tc.name)
	}

	after, err := m.Get(ctx, acme, fixtures.ContactLiamID)
	require.NoError(t, err)
	changes := env.FieldChanges(t)
	assert.Equal(t, before.CustomFields, after.CustomFields)
	assert.Empty(t, changes)
}
