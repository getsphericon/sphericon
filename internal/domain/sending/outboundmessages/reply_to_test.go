package outboundmessages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// setDefaultReplyTo sets the default Reply-To of the Acme domain codebasics.dev (the From of the
// fixtures' default Integration); a blank clears it.
func setDefaultReplyTo(t *testing.T, env *testhelper.TestEnv, address string) {
	t.Helper()
	change := patch.Set(address)
	if address == "" {
		change = patch.Clear[string]()
	}
	// test writes: the domain's setting is the input of the send under test
	_, err := testhelper.Module[*sendingdomains.Module](env).Update(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		fixtures.SendingDomainCodebasicsID, sendingdomains.UpdateInput{DefaultReplyTo: change})
	require.NoError(t, err)
}

// replyTos is the Reply-To of each mail the Integration's sender got, in order.
func replyTos(env *testhelper.TestEnv) []string {
	sent := env.CustomerMail.Messages()
	got := make([]string, 0, len(sent))
	for _, msg := range sent {
		got = append(got, msg.ReplyTo)
	}
	return got
}

// The default Reply-To of the Sending domain a mail is from (ADR 0257) is the Reply-To the mail
// carries: Transactional and marketing alike.
func TestMailFromADomainCarriesItsDefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	s := env.DB.Scoped(fixtures.AcmeID)
	setDefaultReplyTo(t, env, "Help@CodeBasics.dev")

	res, err := m.Send(t.Context(), s, transactional("tx:replyto", "a@example.com"))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	res, err = m.Send(t.Context(), s, marketing(t, env, "bc:replyto", fixtures.ContactAliceID))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)

	assert.Equal(t, []string{"help@codebasics.dev", "help@codebasics.dev"}, replyTos(env), "Transactional, then marketing")
}

func TestMailFromADomainWithoutADefaultCarriesNoReplyTo(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := newModule(env).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), transactional("tx:noreplyto", "a@example.com"))

	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	assert.Equal(t, []string{""}, replyTos(env))
}

// Changing the default changes the next mail; clearing it removes the header.
func TestChangingTheDefaultReplyToChangesTheNextMail(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	s := env.DB.Scoped(fixtures.AcmeID)

	setDefaultReplyTo(t, env, "one@codebasics.dev")
	_, err := m.Send(t.Context(), s, transactional("tx:one", "a@example.com"))
	require.NoError(t, err)
	setDefaultReplyTo(t, env, "two@codebasics.dev")
	_, err = m.Send(t.Context(), s, transactional("tx:two", "a@example.com"))
	require.NoError(t, err)
	setDefaultReplyTo(t, env, "")
	_, err = m.Send(t.Context(), s, transactional("tx:none", "a@example.com"))
	require.NoError(t, err)

	assert.Equal(t, []string{"one@codebasics.dev", "two@codebasics.dev", ""}, replyTos(env))
}
