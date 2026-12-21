package outboundmessages_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// pinewoodInboxModule sends Pinewood's marketing through its default, its Test inbox: the real
// provider keeping Captured messages, with the 200 a day the Integration row reports, on a clock the
// test moves, with the settings cfg.
func pinewoodInboxModule(t *testing.T, env *testhelper.TestEnv, cfg outboundmessages.Config) *outboundmessages.Module {
	t.Helper()
	return inboxModule(t, env, fixtures.PinewoodID, fixtures.IntegrationPinewoodInboxID, cfg)
}

// inboxModule is the send path of the Test inbox Integration of the fixture Workspace ws, whose
// messages the Workspace keeps captured.
func inboxModule(t *testing.T, env *testhelper.TestEnv, ws, integrationID int64, cfg outboundmessages.Config) *outboundmessages.Module {
	t.Helper()
	s := env.DB.Scoped(ws)
	built, err := inbox.Descriptor().Build(nil, messaging.Deps{
		Capturer: capturedmessages.New(inbox.PerDay, time.Now).Capturer(s, integrationID),
	})
	require.NoError(t, err)
	sender, ok := built.(messaging.EmailSender)
	require.True(t, ok)
	return outboundmessages.New(
		env.Bus,
		testhelper.Module[*holds.Holds](env),
		senders{sender: sender},
		messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env),
		outboundmessages.Deps{},
		cfg,
		testhelper.Module[app.Clock](env),
	)
}

// sendToReader sends a marketing message to Pinewood's Contact.
func sendToReader(t *testing.T, env *testhelper.TestEnv, m *outboundmessages.Module, key string) outboundmessages.Result {
	t.Helper()
	return sendToReaderIn(t, env, m, fixtures.PinewoodID, fixtures.ContactPinewoodReaderID, key)
}

// sendToReaderIn sends a marketing message to the Contact of the fixture Workspace ws.
func sendToReaderIn(t *testing.T, env *testhelper.TestEnv, m *outboundmessages.Module, ws, contactID int64, key string) outboundmessages.Result {
	t.Helper()
	// test writes: Send is the operation under test: every caller asserts whether the inbox ceiling lets it through
	res, err := m.Send(t.Context(), env.DB.Scoped(ws), marketing(t, env, key, contactID))
	require.NoError(t, err)
	return res
}

// The Test inbox has no ceiling of a provider (ADR 0327): a provider's reading belongs to a
// Connection, and it sends to none. The 201st message is sent at once, not Deferred, and the
// Workspace keeps its newest inbox.PerDay Captured messages.
func TestTestInboxSendsPastWhatItKeepsWithoutADeferral(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	ctx := t.Context()
	m := pinewoodInboxModule(t, env, outboundmessages.Config{})
	s := env.DB.Scoped(fixtures.PinewoodID)
	sendTo := func(key string) outboundmessages.Result { return sendToReader(t, env, m, key) }

	accepted := make([]int64, 0, inbox.PerDay+1)
	for i := range inbox.PerDay + 1 {
		res := sendTo(fmt.Sprintf("bc:%d", i))
		require.Equalf(t, outboundmessages.Sent, res.Outcome, "message %d", i+1)
		accepted = append(accepted, res.MessageID)
	}

	kept := s.CapturedMessage().Query().
		Where(capturedmessage.IntegrationID(fixtures.IntegrationPinewoodInboxID), capturedmessage.OutboundMessageIDIn(accepted...)).
		AllX(ctx)
	keptIDs := lo.Map(kept, func(c *ent.CapturedMessage, _ int) int64 { return *c.OutboundMessageID })
	// The Workspace keeps its newest inbox.PerDay Captured messages: the 201st pushed the first out.
	assert.ElementsMatch(t, accepted[1:], keptIDs, "the newest inbox.PerDay messages were captured")
}
