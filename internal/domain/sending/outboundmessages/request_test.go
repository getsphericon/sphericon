package outboundmessages_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// Each constructor derives the same Request for the same logical send, so building it
// twice deduplicates: the second Send replays the first and the provider sees one mail.
func TestRequestConstructorsDeduplicateTheSameLogicalSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	// A recipient still to be sent (the fixture recipients already have their message).
	rec := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientParkedAliceID)
	bc := env.Unscoped.Broadcast.GetX(ctx, rec.BroadcastID)
	contact := env.Unscoped.Contact.GetX(ctx, rec.ContactID)
	automation := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationWelcomeSeriesID)
	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunWelcomeCompletedID)

	builders := map[string]func() outboundmessages.Request{
		"broadcast recipient": func() outboundmessages.Request {
			req, err := outboundmessages.BroadcastRecipient(bc, rec, contact)
			require.NoError(t, err)
			return req
		},
		"automation step": func() outboundmessages.Request {
			return outboundmessages.AutomationStep(automation, run, 1, outboundmessages.Kept{}, welcomeFirstEmailStepID, nil, contact, outboundmessages.EmailContent{Subject: "Hi", Body: "<p>Hi</p>"}, outboundmessages.Waited{})
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			m := newModule(env)
			first, err := m.Send(ctx, s, build())
			require.NoError(t, err)
			require.Equal(t, outboundmessages.Sent, first.Outcome)
			second, err := m.Send(ctx, s, build())
			require.NoError(t, err)

			assert.True(t, second.Replayed)
			assert.Equal(t, first.MessageID, second.MessageID)
			sent := sentFor(env.CustomerMail.Messages(), first.MessageID)
			assert.Equal(t, []int64{first.MessageID}, outboundIDs(sent))
		})
	}
}

// A Transactional send is its own send every time: a client's Idempotency-Key is kept by the
// external API (ADR 0222), never by the send.
func TestTransactionalIsAlwaysANewSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	msg := outboundmessages.TransactionalMessage{Destination: "a@example.com",
		Content: outboundmessages.EmailContent{Subject: "Receipt", Body: "<p>Hi</p>"}}

	first, err := newModule(env).Send(ctx, s, outboundmessages.Transactional(msg))
	require.NoError(t, err)
	second, err := newModule(env).Send(ctx, s, outboundmessages.Transactional(msg))
	require.NoError(t, err)

	assert.False(t, second.Replayed)
	assert.NotEqual(t, first.MessageID, second.MessageID)
}

// Sends already recorded under the stored key formats must still deduplicate after an upgrade, so
// the stored formats are pinned here: an Automation step's names its run and its Step id (ADR 0122).
func TestConstructorsKeepTheStoredKeyFormats(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	// A recipient still to be sent (the fixture recipients already have their message).
	rec := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientParkedAliceID)
	bc := env.Unscoped.Broadcast.GetX(ctx, rec.BroadcastID)
	contact := env.Unscoped.Contact.GetX(ctx, rec.ContactID)
	automation := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationWelcomeSeriesID)
	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunWelcomeCompletedID)

	recipient, err := outboundmessages.BroadcastRecipient(bc, rec, contact)
	require.NoError(t, err)
	for want, req := range map[string]outboundmessages.Request{
		fmt.Sprintf("broadcast:%d", rec.ID):                    recipient,
		"automation:1000:9c2251c9-031a-5e1e-b3a5-d4d37085ffe8": outboundmessages.AutomationStep(automation, run, 1, outboundmessages.Kept{}, automationstep.MustParseID("9c2251c9-031a-5e1e-b3a5-d4d37085ffe8"), nil, contact, outboundmessages.EmailContent{Subject: "Hi", Body: "<p>Hi</p>"}, outboundmessages.Waited{}),
	} {
		res, err := newModule(env).Send(ctx, s, req)
		require.NoError(t, err)
		require.NotZero(t, res.MessageID, want)
		assert.Equal(t, want, env.Unscoped.OutboundMessage.GetX(ctx, res.MessageID).IdempotencyKey)
	}
}

// welcomeFirstEmailStepID is the id of the first email Step of the fixture Welcome series.
var welcomeFirstEmailStepID = automationstep.MustParseID("8cdd0b49-43f8-527f-8de5-aa77c9a36138")
