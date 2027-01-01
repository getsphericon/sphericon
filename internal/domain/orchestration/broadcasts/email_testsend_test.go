package broadcasts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Email's own Test send (ADR 0210) keeps the Agent connection's rule (ADR 0132): asked through an
// Agent connection without mcp:send, which sends a Test send only to its User's address, another address
// receives nothing. It finds only an email Broadcast: Acme's SMS draft is not found through it.
func TestEmailTestSendRefusesAnotherAddressThanTheAgentConnectionsAndFindsOnlyAnEmailBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	other := outboundmessages.EmailTestAddress{Email: "qa@example.com", OnlyTo: "owner@example.com"}
	_, otherErr := m.SendEmailTest(t.Context(), s, fixtures.BroadcastDraftID, other)
	_, smsErr := m.SendEmailTest(t.Context(), s, fixtures.BroadcastSmsDraftID, outboundmessages.EmailTestAddress{Email: "qa@example.com"})

	require.ErrorIs(t, otherErr, outboundmessages.ErrTestOtherEmail)
	require.ErrorIs(t, smsErr, broadcasts.ErrNotFound)
	mails := env.CustomerMail.Messages()
	assert.Empty(t, mails)
}

// The Agent connection's one address receives the preview, as the address an author types does.
func TestEmailTestSendGoesToTheAgentConnectionsOwnAddress(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	own := outboundmessages.EmailTestAddress{Email: "owner@example.com", OnlyTo: "owner@example.com"}
	res, err := m.SendEmailTest(t.Context(), s, fixtures.BroadcastDraftID, own)

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	assert.Equal(t, []string{"owner@example.com"}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}
