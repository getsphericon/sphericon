package contacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// A Contact is not verified by the door it came through (ADR 0428).
func TestNoDoorVerifiesTheAddressOfAContactItCreates(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	stark := env.DB.Scoped(fixtures.StarkID)

	for _, door := range createdvia.Via("").Values() {
		t.Run(door, func(t *testing.T) {
			res, err := m.Upsert(t.Context(), stark, createdvia.Via(door), contacts.UpsertInput{Email: new(door + "@doors.example.com")})
			require.NoError(t, err)

			assert.True(t, res.Created)
			assert.Nil(t, contacts.VerificationOf(res.Contact))
		})
	}
}

// An import row that names two Contacts is written without the address of the other one, and so is
// what it says of that address: the Contact it is written to keeps its own as it was.
func TestAnImportRowSaysNothingOfTheAddressItLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	stark := env.DB.Scoped(fixtures.StarkID)

	out, err := testhelper.Module[*contacts.Intake](env).Import(ctx, stark, contacts.ImportInput{
		Cause: events.Import(42),
		Rows: []contacts.IntakeInput{{
			SubjectID: new("address-1"), Email: new(fixtures.ContactAddress2Email),
			EmailVerified: patch.Set(emailverifiedvia.Import),
		}},
	})
	require.NoError(t, err)
	m := testhelper.Module[*contacts.Module](env)
	written, err := m.Get(ctx, stark, fixtures.ContactAddress1ID)
	require.NoError(t, err)
	other, err := m.Get(ctx, stark, fixtures.ContactAddress2ID)
	require.NoError(t, err)

	require.NoError(t, out.Items[0].Err)
	assert.Contains(t, out.Items[0].Value.Warnings, contacts.WarningKeysNameTwoContacts)
	assert.Nil(t, contacts.VerificationOf(written))
	assert.Nil(t, contacts.VerificationOf(other))
}
