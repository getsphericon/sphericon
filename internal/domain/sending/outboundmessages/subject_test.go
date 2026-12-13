package outboundmessages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Outbound message keeps the subject the Contact received, merge tags filled (#899), so a
// feed can name the email an Event is about after the template has changed or gone.
func TestASentEmailKeepsItsRenderedSubject(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	res, err := newModule(env).Send(ctx, s, outboundmessages.Transactional(outboundmessages.TransactionalMessage{
		Destination: "ada@example.com",
		Variables:   map[string]any{"nick": "countess"},
		Content:     outboundmessages.EmailContent{Subject: "Hi {{ nick }}", Body: htmlBody},
	}))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)

	msg := s.OutboundMessage().Query().Where(outboundmessage.ID(res.MessageID)).OnlyX(ctx)
	require.NotNil(t, msg.Subject)
	assert.Equal(t, "Hi countess", *msg.Subject)
}

// A Broadcast recipient's and an Automation step's sends keep the subject as the Contact received
// it, not the template of the Broadcast or the step.
func TestBroadcastAndAutomationSendsKeepTheirRenderedSubject(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	rec := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientParkedAliceID)
	bc := env.Unscoped.Broadcast.GetX(ctx, rec.BroadcastID)
	contact := env.Unscoped.Contact.GetX(ctx, rec.ContactID)
	automation := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationWelcomeSeriesID)
	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunWelcomeCompletedID)

	broadcastReq, err := outboundmessages.BroadcastRecipient(bc, rec, contact)
	require.NoError(t, err)
	stepReq := outboundmessages.AutomationStep(automation, run, 1, outboundmessages.Kept{}, welcomeFirstEmailStepID, nil, contact,
		outboundmessages.EmailContent{Subject: "Hi {{ first_name }}, from a step", Body: htmlBody}, outboundmessages.Waited{})

	for name, req := range map[string]outboundmessages.Request{"a recipient": broadcastReq, "a step": stepReq} {
		t.Run(name, func(t *testing.T) {
			res, err := newModule(env).Send(ctx, s, req)
			require.NoError(t, err)
			require.Equal(t, outboundmessages.Sent, res.Outcome)

			msg := s.OutboundMessage().Query().Where(outboundmessage.ID(res.MessageID)).OnlyX(ctx)
			sentMail := sentFor(env.CustomerMail.Messages(), res.MessageID)
			require.Equal(t, []int64{res.MessageID}, outboundIDs(sentMail))
			require.NotNil(t, msg.Subject)
			assert.Equal(t, sentMail[0].Subject, *msg.Subject, "what the Contact received")
			assert.NotContains(t, *msg.Subject, "{{", "merge tags are filled")
		})
	}
}
