package outboundmessages_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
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

// The job runner ends a refused job at once (ADR 0107): a give-up that failed must not read as the
// refusal it followed, or nothing would settle the message.
func TestAGiveUpThatFailsAfterARefusalSpendsAnAttempt(t *testing.T) {
	refused := validation.Refuse("test: refused", i18n.ErrorsNameEmpty)
	down := errors.New("database is down")

	out := new(outboundmessages.Module).AfterFailure(t.Context(), outboundmessages.FailedAttempt{
		Err: refused, Attempt: jobrun.Attempt{Number: 1, Limit: 3}, OutcomeOf: outboundmessages.FailureOutcome,
		GiveUp: func(context.Context) error { return down },
	})

	require.ErrorIs(t, out.Err, down)
	refusal := validation.IsRefusal(out.Err)
	assert.False(t, refusal)
	assert.Zero(t, out.Wait)
}
