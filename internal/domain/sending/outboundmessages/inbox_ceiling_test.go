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

// The Test inbox accepts 200 messages in a rolling 24 hours: the 201st of a Broadcast or an
// Automation is Deferred like any rate-limited send, and is sent once capacity returns.
func TestTestInboxDefersTheMessageAfterItsDailyCeilingAndSendsItLater(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	ctx := t.Context()
	m := pinewoodInboxModule(t, env, outboundmessages.Config{})
	s := env.DB.Scoped(fixtures.PinewoodID)
	sendTo := func(key string) outboundmessages.Result { return sendToReader(t, env, m, key) }

	accepted := make([]int64, 0, inbox.PerDay+1)
	for i := range inbox.PerDay {
		res := sendTo(fmt.Sprintf("bc:%d", i))
		require.Equalf(t, outboundmessages.Sent, res.Outcome, "message %d", i+1)
		accepted = append(accepted, res.MessageID)
	}

	res := sendTo("bc:201")
	require.Equal(t, outboundmessages.Deferral, res.Outcome, "the 201st is Deferred, not lost or failed")
	assert.Equal(t, 24*time.Hour/inbox.PerDay, res.Wait, "one token of 200 a day returns every 7.2 minutes")
	assert.Zero(t, res.MessageID, "a Deferral leaves no Outbound message")

	c.Advance(res.Wait)
	later := sendTo("bc:201")
	assert.Equal(t, outboundmessages.Sent, later.Outcome, "sent later with the same key")
	accepted = append(accepted, later.MessageID)
	kept := s.CapturedMessage().Query().
		Where(capturedmessage.IntegrationID(fixtures.IntegrationPinewoodInboxID), capturedmessage.OutboundMessageIDIn(accepted...)).
		AllX(ctx)
	keptIDs := lo.Map(kept, func(c *ent.CapturedMessage, _ int) int64 { return *c.OutboundMessageID })
	// The Workspace keeps its newest inbox.PerDay Captured messages: the 201st pushed the first out.
	assert.ElementsMatch(t, accepted[1:], keptIDs, "every accepted message was captured")
}

// A lower limit the user sets on the Test inbox applies as for any Integration.
func TestTestInboxHonoursALowerUserLimit(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := inboxModule(t, env, fixtures.DomInboxLimitID, fixtures.IntegrationDomInboxLimitID, outboundmessages.Config{})
	sendTo := func(key string) outboundmessages.Result {
		return sendToReaderIn(t, env, m, fixtures.DomInboxLimitID, fixtures.ContactDomInboxLimitID, key)
	}

	require.Equal(t, outboundmessages.Sent, sendTo("lo:1").Outcome)
	require.Equal(t, outboundmessages.Sent, sendTo("lo:2").Outcome)

	assert.Equal(t, outboundmessages.Deferral, sendTo("lo:3").Outcome)
}
