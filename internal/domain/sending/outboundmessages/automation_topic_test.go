package outboundmessages_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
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

func TestASendCheckedUnderATopicTheAutomationHasLeftClaimsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	const key = "step-moved"

	_, err := newModule(env).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), stepUnder(t, env, key, fixtures.TopicPromotionsID))

	require.ErrorIs(t, err, outboundmessages.ErrSourceMoved, "the Automation has no Topic, the send was checked under one")
	assert.False(t, env.Unscoped.OutboundMessage.Query().Where(outboundmessage.IdempotencyKey(key)).ExistX(t.Context()), "nothing is claimed")
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestATakeoverRestampsTheSourceTheAttemptSendsUnder(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	const key = "step-restamp"
	env.CustomerMail.SetErr(errors.New("down"))
	_, err := m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), stepUnder(t, env, key, 0))
	require.Error(t, err, "the attempt leaves a released claim")
	left := byKey(t, env, key)
	assert.Equal(t, sendingsource.KindAutomation, *left.SendingSource)
	// test writes: the Topic the Automation is given while the claim stands is the state under test
	env.Unscoped.Automation.UpdateOneID(fixtures.AutomationWelcomeSeriesID).SetTopicID(fixtures.TopicPromotionsID).ExecX(ctx)
	env.CustomerMail.SetErr(nil)

	res, err := m.Send(ctx, env.DB.Scoped(fixtures.AcmeID), stepUnder(t, env, key, fixtures.TopicPromotionsID))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	taken := byKey(t, env, key)
	assert.Equal(t, left.ID, taken.ID, "the claim is taken over")
	assert.Equal(t, sendingsource.KindTopic, *taken.SendingSource, "the row says what its link and its eligibility used")
	assert.Equal(t, int64(fixtures.TopicPromotionsID), *taken.TopicID)
}
