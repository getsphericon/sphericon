package contacts_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// The module holds the names to the contract's length itself (ADR 0107): not every caller comes
// through a contract that does.
func TestANamePastTheLimitIsRefusedOnEveryWrite(t *testing.T) {
	env := testhelper.Setup(t)
	ctx, s := t.Context(), scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*contacts.Module](env)
	long := strings.Repeat("n", 256)

	// test writes: the create's own refusal is under test.
	_, created := m.Create(ctx, s, createdvia.Manual, contacts.CreateInput{FirstName: new(long)})
	_, updated := m.Update(ctx, s, fixtures.ContactAliceID, contacts.UpdateInput{Origin: createdvia.Manual, LastName: patch.Set(long)})
	_, upserted := m.Upsert(ctx, s, createdvia.API, contacts.UpsertInput{Email: new(fixtures.ContactAliceEmail), FirstName: patch.Set(long)})

	for _, err := range []error{created, updated, upserted} {
		require.ErrorIs(t, err, validation.ErrTooLong)
	}
}
