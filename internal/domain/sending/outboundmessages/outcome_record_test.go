package outboundmessages_test

import (
	"testing"

	entgo "entgo.io/ent"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// A Skipped send records why in its Skipped reason and a Failed one what it failed with in its
// failure, each on its own message only (ADR 0178).
func TestASkippedSendRecordsItsReasonAndAFailedOneItsFailure(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	s := env.DB.Scoped(fixtures.AcmeID)

	_, err := m.Send(ctx, s, transactional("tx:skip", suppressd))
	require.NoError(t, err)
	broken := transactional("tx:broken", "a@example.com")
	broken.Content = outboundmessages.EmailContent{Subject: "{% if %}broken", Body: htmlBody}
	_, err = m.Send(ctx, s, broken)
	require.NoError(t, err)

	skipped := byKey(t, env, "tx:skip")
	assert.Equal(t, outboundmessage.DeliveryStateSkipped, skipped.DeliveryState)
	assert.Equal(t, skipreason.Suppressed, lo.FromPtr(skipped.SkippedReason))
	assert.Nil(t, skipped.Failure)
	failed := byKey(t, env, "tx:broken")
	assert.Equal(t, outboundmessage.DeliveryStateFailed, failed.DeliveryState)
	assert.NotEmpty(t, lo.FromPtr(failed.Failure))
	assert.Nil(t, failed.SkippedReason)
}

// The Outbound message's Skipped reason declares exactly the closed list of Skipped reasons.
func TestTheSkippedReasonColumnIsEverySkippedReason(t *testing.T) {
	field, ok := lo.Find(schema.OutboundMessage{}.Fields(), func(f entgo.Field) bool {
		return f.Descriptor().Name == outboundmessage.FieldSkippedReason
	})
	require.True(t, ok)
	declared := lo.Map(field.Descriptor().Enums, func(e struct{ N, V string }, _ int) string { return e.V })

	assert.ElementsMatch(t, skipreason.Reason("").Values(), declared)
}

func TestASkippedReasonOutsideTheListIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the write is the operation under test: the column's validator refuses a reason outside the list.
	err := env.Unscoped.OutboundMessage.UpdateOneID(fixtures.OutboundMessageStaleClaimID).
		SetDeliveryState(outboundmessage.DeliveryStateSkipped).SetSkippedReason("contact unsubscribed").Exec(t.Context())

	require.Error(t, err)
	assert.True(t, ent.IsValidationError(err), "got %v", err)
}
