package contacts_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

func TestAnAPIUpsertReturnsExactNumbersAndLaterWritesPreserveThem(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	email := fixtures.ContactBobEmail
	// test writes: the API upsert must accept both precise values and return them unchanged.
	first, err := m.Upsert(ctx, s, createdvia.API, contacts.UpsertInput{Email: &email, CustomFields: map[string]any{
		"crm_id": json.Number("9007199254740993"), "balance": json.Number("1234567890.123456789"),
	}})
	require.NoError(t, err)
	assert.Equal(t, json.Number("9007199254740993"), first.Contact.CustomFields["crm_id"])
	assert.Equal(t, json.Number("1234567890.123456789"), first.Contact.CustomFields["balance"])
	check := func(plan string) {
		t.Helper()
		got, err := m.Get(ctx, s, fixtures.ContactBobID)
		require.NoError(t, err)
		assert.Equal(t, plan, got.CustomFields["plan"])
		assert.Equal(t, json.Number("9007199254740993"), got.CustomFields["crm_id"])
		assert.Equal(t, json.Number("1234567890.123456789"), got.CustomFields["balance"])
	}
	require.NoError(t, m.WriteField(ctx, s, fixtures.ContactBobID, literalWrite("plan", "pro")))
	check("pro")
	_, err = m.Upsert(ctx, s, createdvia.API, contacts.UpsertInput{Email: &email, CustomFields: map[string]any{"plan": "team"}})
	require.NoError(t, err)
	check("team")
	_, err = m.Update(ctx, s, fixtures.ContactBobID, contacts.UpdateInput{Origin: createdvia.Manual, CustomFieldEdits: map[string]any{"plan": "personal"}})
	require.NoError(t, err)
	check("personal")
	out, err := testhelper.Module[*contacts.Intake](env).Import(ctx, s, contacts.ImportInput{
		Cause: events.Import(42), Rows: []contacts.IntakeInput{{Email: &email, CustomFields: map[string]any{"plan": "free"}}},
	})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)
	check("free")
}

func TestAChangePastFloatPrecisionIsRecordedOnceAndATrailingZeroIsNoChange(t *testing.T) {
	// River inserts job arguments as a JSONB array. Only the production pool installs
	// the pgx codec that keeps numbers exact when encoding that array.
	env := testhelper.Setup(t, testhelper.Committed())
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	write := func(value any) int64 {
		t.Helper()
		// test writes: each write decides whether the numeric value actually changed.
		res, err := m.Upsert(t.Context(), s, createdvia.API, contacts.UpsertInput{Email: new(fixtures.ContactBobEmail), CustomFields: map[string]any{"courses_completed": value}})
		require.NoError(t, err)
		return res.Contact.Revision
	}
	first := write(json.Number("9007199254740992"))
	changed := write(json.Number("9007199254740993"))
	assert.Equal(t, first+1, changed)
	got, err := m.Get(t.Context(), s, fixtures.ContactBobID)
	require.NoError(t, err)
	assert.Equal(t, json.Number("9007199254740993"), got.CustomFields["courses_completed"])
	four := write(4)
	floating := write(4.0)
	trailing := write(json.Number("4.0"))
	assert.Equal(t, four, floating)
	assert.Equal(t, four, trailing)
	changes := env.FieldChanges(t)
	assert.Equal(t, []map[string]any{
		{"key": "courses_completed", "value": json.Number("9007199254740992")},
		{"key": "courses_completed", "value": json.Number("9007199254740993")},
		{"key": "courses_completed", "value": json.Number("4")},
	}, changes)
}
