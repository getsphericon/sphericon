package contacts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactdate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The single-field writer (ADR 0125) writes one Custom field of the catalogue or clears it, moves
// the Contact's revision on a change, and records contact.field_changed only when the value
// changes.
func TestSettingOneFieldRecordsTheChangeOnceAndClearingRemovesIt(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	before, err := m.Get(ctx, acme, fixtures.ContactBobID)
	require.NoError(t, err)

	require.NoError(t, m.SetField(ctx, acme, fixtures.ContactBobID, contacts.FieldValue{Key: fixtures.CustomFieldAcmePlanKey, Value: "pro"}))
	require.NoError(t, m.SetField(ctx, acme, fixtures.ContactBobID, contacts.FieldValue{Key: fixtures.CustomFieldAcmePlanKey, Value: "pro"}))

	got, err := m.Get(ctx, acme, fixtures.ContactBobID)
	require.NoError(t, err)
	assert.Equal(t, "pro", got.CustomFields[fixtures.CustomFieldAcmePlanKey])
	assert.Equal(t, before.Revision+1, got.Revision, "the revision moves once, on the change")
	changes := env.FieldChanges(t)
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "pro"}}, changes, "the same value again records nothing")

	require.NoError(t, m.ClearField(ctx, acme, fixtures.ContactBobID, fixtures.CustomFieldAcmePlanKey))
	require.NoError(t, m.ClearField(ctx, acme, fixtures.ContactBobID, fixtures.CustomFieldAcmePlanKey))

	cleared, err := m.Get(ctx, acme, fixtures.ContactBobID)
	require.NoError(t, err)
	assert.NotContains(t, cleared.CustomFields, fixtures.CustomFieldAcmePlanKey)
	changes = env.FieldChanges(t)
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "pro"}, {"key": "plan", "value": nil}}, changes, "a clear records once, without a value")
}

func TestSettingAFieldRefusesWhatTheCatalogueOrTheTypeDoesNotTake(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	require.ErrorIs(t, m.SetField(ctx, acme, fixtures.ContactBobID, contacts.FieldValue{Key: "no_such_field", Value: "x"}), contacts.ErrCustomFieldNotFound, "it never creates a field")
	require.ErrorIs(t, m.SetField(ctx, acme, fixtures.ContactBobID, contacts.FieldValue{Key: "email", Value: "x@example.com"}), contacts.ErrCustomFieldNotFound, "it never writes a core field")
	require.ErrorIs(t, m.SetField(ctx, acme, fixtures.ContactBobID, contacts.FieldValue{Key: "courses_completed", Value: "42"}), contacts.ErrCustomFieldType, `"42" is no number`)
	require.ErrorIs(t, m.SetField(ctx, acme, fixtures.ContactBobID, contacts.FieldValue{Key: "plan", Value: map[string]any{"a": 1.0}}), contacts.ErrCustomFieldType)
	require.ErrorIs(t, m.SetField(ctx, acme, 999999, contacts.FieldValue{Key: fixtures.CustomFieldAcmePlanKey, Value: "pro"}), contacts.ErrNotFound)

	changes := env.FieldChanges(t)
	assert.Empty(t, changes)
	got, err := m.Get(ctx, acme, fixtures.ContactBobID)
	require.NoError(t, err)
	assert.Empty(t, got.CustomFields)
}

// A write of a datetime field without the send-lock mark lifts the mark an earlier write of it made
// through an Agent connection without mcp:send (ADR 0132 as amended by ADR 0126).
func TestSettingADateFieldLiftsTheSendLockOfAnEarlierWrite(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	email := "bob@example.com"
	// test writes: the send-locked write of the date, as an Agent connection without mcp:send makes it
	_, err := m.Upsert(events.SendLocked(ctx), acme, contact.SourceAPI, contacts.UpsertInput{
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

	require.NoError(t, m.SetField(ctx, acme, fixtures.ContactBobID, contacts.FieldValue{Key: fixtures.CustomFieldAcmeTrialEndsAtKey, Value: "2027-03-01"}))
	assert.True(t, locked(), "the same date changes nothing")

	require.NoError(t, m.SetField(ctx, acme, fixtures.ContactBobID, contacts.FieldValue{Key: fixtures.CustomFieldAcmeTrialEndsAtKey, Value: time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)}))
	assert.False(t, locked(), "a write without the mark lifts it")
}
