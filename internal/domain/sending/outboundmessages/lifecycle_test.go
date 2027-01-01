package outboundmessages_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// sent, skipped and failed are final (ADR 0046): giving up on such a message changes nothing,
// though its claim is long past the lease that would otherwise let it be failed.
func TestAFinalMessageIsNeverMarkedFailed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)

	for _, status := range []deliverystate.State{
		deliverystate.Sent, deliverystate.Skipped, deliverystate.Failed,
	} {
		before := s.OutboundMessage().Query().
			Where(outboundmessage.DeliveryStateEQ(status)).
			Order(ent.Asc(outboundmessage.FieldID)).
			FirstX(ctx)

		_, err := newModule(env).MarkFailed(ctx, s, before.IdempotencyKey, errors.New("gave up"))
		require.NoError(t, err)

		after := s.OutboundMessage().Query().Where(outboundmessage.ID(before.ID)).OnlyX(ctx)
		assert.Equal(t, status, after.DeliveryState)
		assert.Equal(t, before.SkippedReason, after.SkippedReason)
		assert.Equal(t, before.Failure, after.Failure)
	}
}
