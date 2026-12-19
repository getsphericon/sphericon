package automations_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// An email Step whose provider never answered (ADR 0245) leaves an Unconfirmed message, which is final
// and never resent: the Enrollment goes on past the Step as after a sent one (here the email is the
// last Step, so it completes) and the provider is called once.
func TestAnEnrollmentGoesOnAfterAnUnconfirmedEmail(t *testing.T) {
	f := awaitFlow(t, fixtures.AutomationRunAwaitedThanksID)
	f.env.CustomerMail.SetErr(fmt.Errorf("%w: read tcp: i/o timeout", messaging.ErrAmbiguous))
	f.clock.Advance(time.Minute)
	f.order(t, f.contact, "Lamp")

	f.run(t)

	status := statusOf(t, f.env, f.runID)
	assert.Equal(t, runstate.ProgressStateCompleted, status, "the Enrollment did not stall or fail on the unanswered call")
	message, err := f.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(f.runID)).Only(t.Context())
	require.NoError(t, err, "one message, never resent")
	assert.Equal(t, deliverystate.Unconfirmed, message.DeliveryState)
}
