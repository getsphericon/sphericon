package confirmations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

var evidence = confirmations.Evidence{Wording: "Text me offers", Source: "checkout", Brand: "Acme"}

// A double opt-in link clicked after its Contact was erased records the Confirmation by its
// address, unlinked, rather than failing on the Contact's foreign key.
func TestAConfirmationOfAnErasedContactIsRecordedUnlinked(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	const address = "gone@example.com"

	target := linktarget.Confirmation{
		WorkspaceID: fixtures.AcmeID, ContactID: 999999, Destination: address,
	}
	// test writes: the press of Confirm is the operation under test
	err := testhelper.Module[*contacts.Module](env).ConfirmEmail(ctx, scoped.New(env.DB, fixtures.AcmeID), target, env.ConfirmationProof(t, target))

	require.NoError(t, err)
	got, err := scoped.New(env.DB, fixtures.AcmeID).Confirmation().Query().
		Where(confirmation.ChannelEQ(channels.Email), confirmation.DestinationEQ(address)).Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, got.ContactID)
}
