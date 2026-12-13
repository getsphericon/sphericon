package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

// An Erasure keeps of the times a person's consent observations occurred only the time of a stop
// that still stands, as it keeps the opt-out (ADR 0154, ADR 0021): the time an address confirmed
// goes with the Confirmation.
func TestErasingAContactKeepsOnlyTheTimeOfTheStopsThatStand(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	address := fixtures.ContactAliceEmail
	// test writes: the Confirmation is the step the scenario walks through: the test asserts what the Unsubscribe and the Erasure do to its stamp
	require.NoError(t, testhelper.Module[*confirmations.Module](env).RecordConfirmation(ctx, s, linktarget.Confirmation{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Destination: address,
	}, ""))
	// test writes: the unsubscribe is the step the scenario walks through: the test asserts what the Erasure does to the consent stamp it leaves
	_, err := testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(ctx, s, address, sendingsource.Broadcasts())
	require.NoError(t, err)

	eraseContact(t, env, fixtures.ContactAliceID)

	stamps := s.ConsentStamp().Query().Where(
		consentstamp.ChannelEQ(channels.Email), consentstamp.DestinationEQ(address),
	).AllX(ctx)
	sources := make(map[sendingsource.Kind]bool, len(stamps))
	for _, st := range stamps {
		sources[st.SendingSource] = st.OptOutOccurredAt != nil
		assert.Nil(t, st.ConfirmationOccurredAt, "the time of the erased Confirmation goes")
	}
	assert.Equal(t, map[sendingsource.Kind]bool{sendingsource.KindBroadcasts: true}, sources,
		"only the time of the opt-out that stands stays, by the address it is kept by")
}
