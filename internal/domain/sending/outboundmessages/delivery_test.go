package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A final report lands only on a text the provider accepted (ADR 0079): one still pending has no
// final state to take, whichever report names it.
func TestAFinalReportStampsNothingOnATextThatWasNotSent(t *testing.T) {
	for _, result := range []outboundmessages.DeliveryResult{outboundmessages.ResultDelivered, outboundmessages.ResultUndelivered} {
		t.Run(string(result), func(t *testing.T) {
			env := testhelper.Setup(t)
			// test writes: no fixture text is pending; the sent one is put back before the provider's answer.
			env.Unscoped.OutboundMessage.UpdateOneID(fixtures.OutboundTexterSmsID).SetDeliveryState(outboundmessage.DeliveryStatePending).ExecX(t.Context())

			err := testhelper.Module[*outboundmessages.Module](env).StampFinal(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.OutboundTexterSmsID, outboundmessages.StampFinalInput{Result: result, Code: "30003", At: time.Now()})

			require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
			got := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundTexterSmsID)
			assert.Nil(t, got.DeliveredAt)
			assert.Nil(t, got.UndeliveredAt)
			assert.Nil(t, got.UndeliveredCode)
		})
	}
}
