package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An Erasure keeps of the times a person's consent observations occurred only the time of a stop
// that still stands, as it keeps the opt-out (ADR 0154, ADR 0021): the time an address confirmed
// goes with the Confirmation.
func TestErasingAContactKeepsOnlyTheTimeOfTheStopsThatStand(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.ErasedID)
	address := fixtures.ContactErasedStampedEmail

	eraseContactIn(t, env, fixtures.ErasedID, fixtures.ContactErasedStampedID)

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
