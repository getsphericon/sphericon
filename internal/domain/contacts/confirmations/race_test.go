package confirmations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

var evidence = confirmations.Evidence{Wording: "Text me offers", Source: "checkout", Brand: "Acme"}

// A Confirmation that a concurrent request beat to the number finds it written when its insert
// goes ahead (ON CONFLICT DO NOTHING): it answers with the Confirmation that stands and publishes
// no second sms.confirmed.
func TestAConfirmationThatLosesTheRaceAnswersWithTheOneThatStands(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	scope := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	const number = "+14155550199"
	confs := testhelper.Module[*confirmations.Module](env)

	var first *ent.Confirmation
	release := env.HoldOpen(t, scope, func(ts *ent.Scoped) error {
		if err := confs.ImportIn(ctx, ts, confirmations.ConfirmInput{Channel: channels.SMS, Destination: number, Evidence: evidence}); err != nil {
			return err
		}
		var err error
		first, err = ts.Confirmation().Query().Where(confirmation.ChannelEQ(channels.SMS), confirmation.DestinationEQ(number)).Only(ctx)
		return err
	})

	var second *ent.Confirmation
	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "second request", Run: func() error {
			var err error
			second, err = confs.Confirm(ctx, scope, confirmations.ConfirmInput{Channel: channels.SMS, Destination: number, Evidence: evidence})
			return err
		}})

	require.NoError(t, errs["second request"])
	require.NotNil(t, second)
	assert.Equal(t, first.ID, second.ID, "the second request answers with the Confirmation that stands")
	logged, err := env.Unscoped.Event.Query().Where(
		event.WorkspaceID(fixtures.AcmeID), event.Action(systemevent.SmsConfirmed), event.Phone(number),
	).Only(ctx)
	require.NoError(t, err, "only the request that wrote the Confirmation publishes its proof")
	assert.Equal(t, new(number), logged.Phone)
}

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
	err := testhelper.Module[*contacts.Module](env).ConfirmEmail(ctx, env.DB.Scoped(fixtures.AcmeID), target, env.ConfirmationProof(t, target))

	require.NoError(t, err)
	got, err := env.DB.Scoped(fixtures.AcmeID).Confirmation().Query().
		Where(confirmation.ChannelEQ(channels.Email), confirmation.DestinationEQ(address)).Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, got.ContactID)
}
