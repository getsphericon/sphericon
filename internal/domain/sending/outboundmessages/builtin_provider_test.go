package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// throughResolver is the Outbound send module over the real Resolver, which answers from the
// Provider's manifest whether a sender with no Connection is a Built-in provider's (ADR 0327).
func throughResolver(env *testhelper.TestEnv) *outboundmessages.Module {
	return outboundmessages.New(
		env.Bus,
		testhelper.Module[*holds.Holds](env),
		testhelper.Module[*messaging.Resolver](env),
		messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env),
		outboundmessages.Deps{},
		outboundmessages.Config{},
		testhelper.Module[app.Clock](env),
	)
}

// A Test inbox is a Built-in provider's sender by its manifest: it has no Connection, so no Provider
// limit, and it sends.
func TestBuiltInProvidersSenderSendsWithNoProviderLimit(t *testing.T) {
	env := testhelper.Setup(t)
	m := throughResolver(env)
	s := env.DB.Scoped(fixtures.StrandedID)
	inbox := int64(fixtures.IntegrationStrandedInboxID)

	route, err := m.Route(t.Context(), s, channels.Email, &inbox)
	require.NoError(t, err)
	assert.Empty(t, route.Hold)
	assert.False(t, route.Limits.Any(), "a Built-in provider has no account to limit")
	assert.Zero(t, route.Interval())

	req := transactional("tx:builtin", "reader@example.com")
	req.IntegrationID = &inbox
	res, err := m.Send(t.Context(), s, req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

// A sender of a Provider that is not a Built-in provider, with no Connection, is a fault: it does not
// pass as a Built-in provider's, it sends nothing and the hold says why (ADR 0327).
func TestSenderOfAProviderThatIsNotBuiltInWithNoConnectionIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	m := throughResolver(env)
	s := env.DB.Scoped(fixtures.StrandedID)

	route, err := m.Route(t.Context(), s, channels.Email, nil)
	require.NoError(t, err)
	assert.Equal(t, holdreason.NoConnection, route.Hold)
	require.NoError(t, route.Armable(), "the hold lifts when a Connection is attached, as a refusal of credentials does")

	res, err := m.Send(t.Context(), s, transactional("tx:no-connection", "reader@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.NoConnection, res.Hold)
	assert.Contains(t, outboundmessages.HoldDetail(res.Hold), "no connection")
}
