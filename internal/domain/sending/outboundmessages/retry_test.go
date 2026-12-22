package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// Only a Hold and a Deferral want a retry: every other Outcome is final. A Hold waits the hold
// backoff; a Deferral waits its own wait scaled by the recipients ahead, within the jitter band.
func TestOnlyAHoldOrADeferralWantsARetry(t *testing.T) {
	for _, o := range []outboundmessages.Outcome{outboundmessages.Sent, outboundmessages.Skipped, outboundmessages.Failed, outboundmessages.Refused} {
		retry := outboundmessages.Result{Outcome: o}.Retry(0, time.Now())
		assert.False(t, retry.Wanted, o)
	}
	hold := outboundmessages.Result{Outcome: outboundmessages.Held}.Retry(0, time.Now())
	deferral := outboundmessages.Result{Outcome: outboundmessages.Deferral, Wait: time.Second}.Retry(4, time.Now())
	assert.True(t, hold.Wanted)
	assert.Equal(t, 15*time.Minute, hold.After)
	assert.True(t, deferral.Wanted)
	assert.GreaterOrEqual(t, deferral.After, 5*time.Second)
	assert.LessOrEqual(t, deferral.After, 6*time.Second)
}
