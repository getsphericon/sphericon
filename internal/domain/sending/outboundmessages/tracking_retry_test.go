package outboundmessages_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
)

// setDefault sets the Engagement tracking default of the Workspace ws.
func setDefault(t *testing.T, env *testhelper.TestEnv, ws int64, d trackingdecision.Decision) {
	t.Helper()
	// test writes: the default changed between a message's attempts is the change its retry is asserted against
	_, err := testhelper.Module[*workspaces.Module](env).SetEngagementTrackingDefault(t.Context(), scoped.New(env.DB, ws),
		new(env.WorkspaceRevision(t.Context(), t, ws)), d)
	require.NoError(t, err)
}

// A retry renders tracked only when the attempt before it did (ADR 0120): a message whose first
// attempt rendered untracked under dont_track and failed at the provider goes out untracked though
// the default turned back to track meanwhile.
func TestARetryOfAnAttemptThatRenderedUntrackedStaysUntracked(t *testing.T) {
	env := testhelper.Setup(t)
	mod := newModule(env)
	// JcNoTrack's default is dont_track, and its Alice granted nothing.
	req := marketing(t, env, "retry-untracked", fixtures.ContactJcNoTrackAliceID)
	req.Track = true
	s := scoped.New(env.DB, fixtures.JcNoTrackID)

	env.CustomerMail.SetErr(errors.New("smtp unavailable"))
	// test writes: the first attempt is the one whose untracked render its retry is asserted to keep
	_, err := mod.Send(t.Context(), s, req)
	require.ErrorContains(t, err, "smtp unavailable", "the provider failed: the send is retried")
	env.CustomerMail.SetErr(nil)
	// test writes: the default turned back to track is what the retry is asserted to ignore
	setDefault(t, env, fixtures.JcNoTrackID, trackingdecision.Track)
	res, err := mod.Send(t.Context(), s, req)

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	require.Equal(t, []int64{res.MessageID}, outboundIDs(msgs))
	assert.NotContains(t, msgs[0].HTML, "/e/o/", "the retry carries no pixel")
	assert.Contains(t, msgs[0].HTML, "/e/u/", "and keeps its unsubscribe footer")
	assert.NotEmpty(t, msgs[0].ListUnsubscribeURL, "and List-Unsubscribe")
}

// A retry of an attempt that rendered tracked renders tracked again while the Destination still
// consents.
func TestARetryOfAnAttemptThatRenderedTrackedStaysTracked(t *testing.T) {
	env := testhelper.Setup(t)
	mod := newModule(env)
	req := marketing(t, env, "retry-tracked", fixtures.ContactAliceID)
	req.Track = true
	s := scoped.New(env.DB, fixtures.AcmeID)

	env.CustomerMail.SetErr(errors.New("smtp unavailable"))
	_, err := mod.Send(t.Context(), s, req)
	require.ErrorContains(t, err, "smtp unavailable", "the provider failed: the send is retried")
	env.CustomerMail.SetErr(nil)
	res, err := mod.Send(t.Context(), s, req)

	require.NoError(t, err)
	msgs := env.CustomerMail.Messages()
	require.Equal(t, []int64{res.MessageID}, outboundIDs(msgs))
	assert.Contains(t, msgs[0].HTML, "http://local/e/o/", "the retry carries the pixel")
}
