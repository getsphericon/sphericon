package outboundmessages_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
)

// The withdrawal reaches a message rendered tracked whose send has not ended (its provider failed,
// a retry is due), so the message does not stay tracked for good once the retry goes out.
func TestTheWithdrawalByTheDefaultReachesAMessageRenderedTrackedNotSentYet(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	mod := newModule(env)
	req := marketing(t, env, "withdrawn-before-retry", fixtures.ContactAliceID)
	req.Track = true
	s := scoped.New(env.DB, fixtures.AcmeID)
	env.CustomerMail.SetErr(errors.New("smtp unavailable"))
	_, err := mod.Send(ctx, s, req)
	require.ErrorContains(t, err, "smtp unavailable", "the provider failed: the send is retried")
	env.CustomerMail.SetErr(nil)

	// test writes: the default turned to dont_track is what the withdrawal of the failed message's tracking follows
	setDefault(t, env, fixtures.AcmeID, trackingdecision.DontTrack)
	// test writes: the withdrawal of the failed message's tracking is what its retry is asserted against: it renders untracked
	_, err = outboundmessagesunchecked.New(mod, time.Now).WithdrawUngrantedIn(ctx, s, outboundmessagesunchecked.UngrantedPage{Before: time.Now(), Limit: 1000})
	require.NoError(t, err)
	res, err := mod.Send(ctx, s, req)
	require.NoError(t, err)

	msg, err := s.OutboundMessage().Get(ctx, res.MessageID)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	assert.False(t, outboundmessages.IsTracked(msg))
}
