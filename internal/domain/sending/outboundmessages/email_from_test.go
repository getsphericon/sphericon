package outboundmessages_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// configuredFrom is the sender of an Integration whose configured From is its own address.
type configuredFrom struct {
	*testhelper.CapturingSender

	address string
}

func (s configuredFrom) DefaultFrom() (address emailaddress.Address, name string) {
	return emailaddress.Address(s.address), ""
}

var _ messaging.DefaultFromer = (*configuredFrom)(nil)

// withSenders is newModule with the Integrations' senders built by ss.
func withSenders(env *testhelper.TestEnv, ss senders) *outboundmessages.Module {
	return emailModule(env, ss, messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), outboundmessages.Config{}, time.Now)
}

// The From the email lint reads as a message's sender (ADR 0188): the message's own, else the
// configured From of the Integration it goes through.
func TestEmailFromIsTheMessagesOwnElseItsIntegrations(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := withSenders(env, senders{sender: configuredFrom{CapturingSender: env.CustomerMail, address: "no-reply@acme.com"}})

	got, err := m.EmailFrom(t.Context(), s, nil, "")
	require.NoError(t, err)
	assert.Equal(t, "no-reply@acme.com", got.String(), "the default Integration's configured From")

	got, err = m.EmailFrom(t.Context(), s, nil, "news@acme.com")
	require.NoError(t, err)
	assert.Equal(t, "news@acme.com", got.String(), "the message's own From wins")
}

// An Integration whose sender cannot be built sends nothing now, for its configuration or for an
// account that is paused or gone: it has no From to check, and the lint that asks never fails the
// save or the review it runs in.
func TestEmailFromOfAnUnbuildableIntegrationIsNone(t *testing.T) {
	for name, err := range map[string]error{
		"configuration": fmt.Errorf("%w: the configuration does not decrypt", messaging.ErrUnusableConfig),
		"account":       messaging.ErrNoProvider,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			m := withSenders(env, senders{err: err})

			got, err := m.EmailFrom(t.Context(), scoped.New(env.DB, fixtures.AcmeID), nil, "")

			require.NoError(t, err)
			assert.Empty(t, got)
		})
	}
}

// Any other failure to build the sender is a fault, never a message with no From.
func TestEmailFromFailsWhenTheSenderFailsOtherwise(t *testing.T) {
	env := testhelper.Setup(t)
	fault := errors.New("integration 7 of channel \"sms\" sends no email")
	m := withSenders(env, senders{err: fault})

	_, err := m.EmailFrom(t.Context(), scoped.New(env.DB, fixtures.AcmeID), nil, "")

	require.ErrorIs(t, err, fault)
}
