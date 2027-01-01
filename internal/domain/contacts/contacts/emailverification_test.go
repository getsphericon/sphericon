package contacts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// Nobody proved a claim, so it says nothing of the address, not of a new Contact's either (ADR 0171,
// ADR 0428): the Contact is written, and its address is not verified.
func TestAClaimSaysNothingOfTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	stark := scoped.New(env.DB, fixtures.StarkID)
	for name, in := range map[string]contacts.UpsertInput{
		"of a new Contact":             {Email: new("claimed@verified.example.com")},
		"of a new Contact without one": {SubjectID: new("claimed-1")},
		"of a Contact that holds it":   {Email: new(fixtures.ContactStarkMoverEmail)},
	} {
		t.Run(name, func(t *testing.T) {
			in.EmailVerified = patch.Set(emailverifiedvia.Server)

			res, err := m.Upsert(t.Context(), stark, createdvia.Tracker, in.Proven(false))

			require.NoError(t, err)
			assert.Nil(t, contacts.VerificationOf(res.Contact))
		})
	}
}

// An import row that names two Contacts is written without the address of the other one, and so is
// what it says of that address: the Contact it is written to keeps its own as it was.
func TestAnImportRowSaysNothingOfTheAddressItLeavesOut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	stark := scoped.New(env.DB, fixtures.StarkID)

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
