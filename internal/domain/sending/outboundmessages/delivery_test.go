package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A final report lands only on a message the provider accepted (ADR 0079): one still pending has no
// final state to take, whichever report names it, an email's or a text's.
func TestAFinalReportStampsNothingOnAMessageThatWasNotSent(t *testing.T) {
	pending := []struct {
		channel     string
		workspaceID int64
		messageID   int64
	}{
		{"email", fixtures.AcmeID, fixtures.OutboundMessageStaleClaimID},
		{"sms", fixtures.DomWindow820ID, fixtures.OutboundMessageDomWindow820PendingID},
	}
	for _, message := range pending {
		for _, result := range []outboundmessages.DeliveryResult{outboundmessages.ResultDelivered, outboundmessages.ResultUndelivered} {
			t.Run(message.channel+"/"+string(result), func(t *testing.T) {
				env := testhelper.Setup(t)

				err := outboundmessages.NewMessages().StampFinal(t.Context(), scoped.New(env.DB, message.workspaceID), message.messageID, outboundmessages.StampFinalInput{Result: result, Code: "30003", At: time.Now()})

				require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
				got := env.Unscoped.OutboundMessage.GetX(t.Context(), message.messageID)
				assert.Nil(t, got.DeliveredAt)
				assert.Nil(t, got.UndeliveredAt)
				assert.Nil(t, got.UndeliveredCode)
			})
		}
	}
}
