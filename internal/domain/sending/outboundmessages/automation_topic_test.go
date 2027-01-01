package outboundmessages_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// An Automation's message is sent under its Topic (ADR 0276), as the Topic stands when the claim is
// written and when an attempt takes a claim over.

// stepUnder is the Automation send of stepRequest under the Topic topicID (0 for none).
func stepUnder(t *testing.T, env *testhelper.TestEnv, key string, topicID int64) outboundmessages.Request {
	t.Helper()
	req := stepRequest(t, env, key)
	ref, ok := req.Ref.(outboundmessages.AutomationRef)
	require.True(t, ok)
	ref.TopicID = topicID
	req.Ref = ref
	return req
}

func TestATakeoverRestampsTheSourceTheAttemptSendsUnder(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	const key = "step-restamp"
	env.CustomerMail.SetErr(errors.New("down"))
	_, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), stepUnder(t, env, key, 0))
	require.ErrorContains(t, err, "send: down", "the attempt leaves a released claim")
	left := byKey(t, env, key)
	assert.Equal(t, sendingsource.KindAutomation, *left.SendingSource)
	// test writes: the Topic the Automation is given while the claim stands is the state under test
	env.Unscoped.Automation.UpdateOneID(fixtures.AutomationWelcomeSeriesID).SetTopicID(fixtures.TopicPromotionsID).ExecX(ctx)
	env.CustomerMail.SetErr(nil)

	res, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), stepUnder(t, env, key, fixtures.TopicPromotionsID))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	taken := byKey(t, env, key)
	assert.Equal(t, left.ID, taken.ID, "the claim is taken over")
	assert.Equal(t, sendingsource.KindTopic, *taken.SendingSource, "the row says what its link and its eligibility used")
	assert.Equal(t, int64(fixtures.TopicPromotionsID), *taken.TopicID)
}

// A takeover holds the sender as a new claim does: an attempt whose Topic is no longer the
// Automation's must not take over a claim and send under the source it read.
func TestATakeoverIsRefusedWhenTheSenderMovedSinceTheAttemptReadIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	const key = "step-takeover-moved"
	env.CustomerMail.SetErr(errors.New("down"))
	_, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), stepUnder(t, env, key, 0))
	require.ErrorContains(t, err, "send: down", "the attempt leaves a released claim")
	left := byKey(t, env, key)
	env.CustomerMail.SetErr(nil)
	before := env.CustomerMail.Messages()
	req := stepUnder(t, env, key, 0)
	req.HoldSource = func(context.Context, *scoped.Scoped) error { return outboundmessages.ErrSourceMoved }

	_, err = m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), req)

	require.ErrorIs(t, err, outboundmessages.ErrSourceMoved)
	kept := byKey(t, env, key)
	assert.Equal(t, left.Attempt, kept.Attempt, "the claim was not taken over")
	assert.Equal(t, before, env.CustomerMail.Messages(), "nothing was sent")
}
