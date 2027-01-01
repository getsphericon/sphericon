package eligibility_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An empty destination is eligible on every Channel, even where more is asked of it (a Verified address
// on email in Lumon, a Confirmation on sms anywhere): there is nothing to suppress or verify.
func TestCheckEmptyDestinationIsEligible(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		ws      int64
		channel channels.Channel
	}{
		"on email":                {fixtures.AcmeID, channels.Email},
		"on email under the rule": {fixtures.LumonID, channels.Email},
		"on sms":                  {fixtures.TyrellID, channels.SMS},
	} {
		d, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, tc.ws), eligibility.CheckInput{Channel: tc.channel, Destination: "   ", Mode: eligibility.Marketing(sendingsource.Broadcasts())})

		require.NoError(t, err, name)
		assert.Equal(t, eligibility.Decision{Eligible: true}, d, name)
	}
}

func TestCheckFailsClosedOnStoreErrorAndUnknownWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := eligibility.New().Check(ctx, scoped.New(env.DB, fixtures.AcmeID), eligibility.CheckInput{Channel: channels.Email, Destination: "a@example.com", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.ErrorContains(t, err, "eligibility check")
	require.ErrorIs(t, err, context.Canceled, "the store's error is wrapped, not replaced")

	_, err = eligibility.New().Check(t.Context(), scoped.New(env.DB, 987654), eligibility.CheckInput{Channel: channels.Email, Destination: "a@example.com", Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	assert.ErrorContains(t, err, "workspace 987654 not found")
}
