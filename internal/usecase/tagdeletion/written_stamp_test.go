package tagdeletion_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/tagdeletion"
)

// The delete of a Tag takes it off its Contacts by the foreign key, which writes no Contact: the
// deletion writes them itself, so a Warehouse feed sends them again without the Tag (ADR 0417).
func TestDeletingATagStampsTheContactsThatHadIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// The German VIP holds the Tag; the British one does not.
	holder := env.Unscoped.Contact.GetX(ctx, fixtures.ContactDuffVipDeID)
	bystander := env.Unscoped.Contact.GetX(ctx, fixtures.ContactDuffVipGbID)

	// test writes: the deletion is the operation under test
	require.NoError(t, testhelper.Module[*tagdeletion.UseCase](env).Delete(ctx, scoped.New(env.DB, fixtures.DuffID), fixtures.TagDuffFilterBetaID))

	holderAfter := env.Unscoped.Contact.GetX(ctx, holder.ID)
	bystanderAfter := env.Unscoped.Contact.GetX(ctx, bystander.ID)
	assert.Greater(t, holderAfter.WrittenXid, holder.WrittenXid)
	assert.Equal(t, bystander.WrittenXid, bystanderAfter.WrittenXid, "a Contact without the Tag")
}
