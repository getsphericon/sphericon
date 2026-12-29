package tagdeletion_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/tagdeletion"
)

// The delete of a Tag takes it off its Contacts by the foreign key, which writes no Contact: the
// deletion writes them itself, so a Warehouse feed sends them again without the Tag (ADR 0417).
func TestDeletingATagStampsTheContactsThatHadIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	// test writes: the Tag that is deleted, on one Contact
	doomed, err := testhelper.Module[*contacts.Module](env).ApplyTag(ctx, acme, fixtures.ContactAliceID, "doomed")
	require.NoError(t, err)
	tagged := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID).WrittenXid
	bystander := env.Unscoped.Contact.GetX(ctx, fixtures.ContactBobID).WrittenXid

	// test writes: the deletion is the operation under test
	require.NoError(t, testhelper.Module[*tagdeletion.UseCase](env).Delete(ctx, acme, doomed.ID))

	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	bob := env.Unscoped.Contact.GetX(ctx, fixtures.ContactBobID)
	assert.Greater(t, alice.WrittenXid, tagged)
	assert.Equal(t, bystander, bob.WrittenXid, "a Contact without the Tag")
}
