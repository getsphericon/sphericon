package orderrecording_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
)

// A failure to queue what waited for an Order that was not recorded is logged, and the job keeps
// the recording's own error.
func TestAFailureToQueueWhatWaitedKeepsTheRecordingsError(t *testing.T) {
	env := testhelper.Setup(t)
	refused := completed("F-1", fixtures.ContactAliceID, env.FixturesNow())
	delete(refused.Properties, "currency")
	var asked []bool

	err := testhelper.Module[*orderrecording.UseCase](env).RecordFromEvent(t.Context(), env.DB.Scoped(fixtures.EmporiumID),
		orderrecording.RecordInput{
			Event: refused, Attempt: jobrun.Attempt{Number: 1, Limit: 3},
			Queue: func(_ context.Context, _ *ent.Scoped, _ events.Enqueuer, recorded bool) error {
				asked = append(asked, recorded)
				return errors.New("the queue is down")
			},
		})

	require.ErrorIs(t, err, orders.ErrInvalidEvent)
	assert.NotContains(t, err.Error(), "the queue is down")
	assert.Equal(t, []bool{false}, asked)
}
