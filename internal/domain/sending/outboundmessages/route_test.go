package outboundmessages_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// The route of the Workspace's default carries its Integration, its sender and its pace.
func TestTheRouteOfTheDefaultCarriesItsIntegrationAndPace(t *testing.T) {
	env := testhelper.Setup(t)

	route, err := newModule(env).Route(t.Context(), env.DB.Scoped(fixtures.DomRouteID), channels.Email, nil)

	require.NoError(t, err)
	assert.False(t, route.Held())
	require.NotNil(t, route.Integration)
	assert.Equal(t, int64(fixtures.IntegrationDomRouteID), route.Integration.ID)
	assert.NotNil(t, route.Sender)
	assert.True(t, route.DeliversOutside)
	assert.Equal(t, 250*time.Millisecond, route.Interval())
	assert.NoError(t, route.Armable())
}

// A named Integration that cannot send holds its route, and never falls back to the default:
// the route cannot be armed and has no pace.
func TestTheRouteOfANamedIntegrationThatCannotSendIsHeld(t *testing.T) {
	cases := map[string]int64{
		"disabled": fixtures.IntegrationAcmeSesID,
		"archived": fixtures.IntegrationAcmeArchivedID,
		"foreign":  fixtures.IntegrationGlobexID,
	}
	for name, id := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			route, err := newModule(env).Route(t.Context(), acme(env), channels.Email, &id)

			require.NoError(t, err)
			assert.Equal(t, holdreason.NoIntegration, route.Hold)
			assert.Nil(t, route.Integration, "not the default in its place")
			assert.Zero(t, route.Interval())
			assert.ErrorIs(t, route.Armable(), outboundmessages.ErrRouteHeld)
		})
	}
}

// A send through a disabled named Integration is held for the route's reason, even though the
// Workspace's default could send: nothing is claimed and nothing goes out.
func TestASendThroughADisabledNamedIntegrationIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	req := marketing(t, env, "bc:disabled", fixtures.ContactAliceID)
	req.IntegrationID = new(int64(fixtures.IntegrationAcmeSesID))

	res, err := m.Send(t.Context(), acme(env), req)

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	route, err := m.Route(t.Context(), acme(env), channels.Email, req.IntegrationID)
	require.NoError(t, err)
	assert.Equal(t, route.Hold, res.Hold, "the send holds for the reason its route gives")
	assert.Zero(t, res.MessageID)
	assert.Empty(t, env.CustomerMail.Messages())
	hold, err := m.Preflight(t.Context(), acme(env), outboundmessages.EmailContent{}, req.IntegrationID)
	require.NoError(t, err)
	assert.Equal(t, route.Hold, hold, "the plan's Preflight agrees")
}

// The Provider limit runs on the module's clock: a spent limit defers until the clock, not the
// wall, has moved on by the wait.
func TestTheProviderLimitRunsOnTheInjectedClock(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	send := sendVia(fixtures.IntegrationAcmeLimitS1ID)
	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)

	res := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	c.Advance(res.Wait - time.Millisecond)
	early := send(t, m, env, "bc:2")
	c.Advance(time.Millisecond)
	due := send(t, m, env, "bc:2")

	assert.Equal(t, outboundmessages.Deferral, early.Outcome, "a millisecond short of the wait")
	assert.Equal(t, outboundmessages.Sent, due.Outcome)
	msg, err := acme(env).OutboundMessage().Get(t.Context(), due.MessageID)
	require.NoError(t, err)
	require.NotNil(t, msg.SentAt)
	assert.WithinDuration(t, c.Now(), *msg.SentAt, time.Microsecond, "recorded sent at the module's clock")
	assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
}

// The Instance's Outbound send reads the Instance clock (app.Clock), not the wall: the test above
// covers what the module does with its clock, this one that the Instance hands it its own.
func TestTheInstancesOutboundSendRunsOnTheInstanceClock(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	c.Advance(time.Hour)
	at := c.Now()

	res := send(t, testhelper.Module[*outboundmessages.Module](env), env, "bc:1")

	require.Equal(t, outboundmessages.Sent, res.Outcome)
	msg, err := acme(env).OutboundMessage().Get(t.Context(), res.MessageID)
	require.NoError(t, err)
	require.NotNil(t, msg.SentAt)
	assert.WithinDuration(t, at, *msg.SentAt, time.Microsecond, "recorded sent at the Instance clock, an hour off the wall")
}

// A provider that has stopped the account holds the route but does not refuse arming a send: the
// standing lifts by itself, and the sends wait for it. A route with no Integration that can send is
// refused.
func TestAStoppedProviderHoldsTheRouteButArmingStillPasses(t *testing.T) {
	require.NoError(t, outboundmessages.Route{Hold: holdreason.ProviderStopped}.Armable())
	assert.ErrorIs(t, outboundmessages.Route{Hold: holdreason.NoIntegration}.Armable(), outboundmessages.ErrRouteHeld)
}

// The Send route resolves an Integration of the send's own Channel: an Integration of another
// Channel (the reserved `sms`) named by an email send holds the route, never the email default in
// its place, and a send through it claims nothing and sends nothing.
func TestTheRouteNeverGoesThroughAnotherChannelsIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	req := marketing(t, env, "bc:sms", fixtures.ContactAliceID)
	req.IntegrationID = new(int64(fixtures.IntegrationAcmeSmsID))

	route, err := m.Route(t.Context(), acme(env), channels.Email, req.IntegrationID)
	require.NoError(t, err)
	res, err := m.Send(t.Context(), acme(env), req)
	require.NoError(t, err)

	assert.Equal(t, holdreason.NoIntegration, route.Hold)
	assert.Nil(t, route.Integration, "not the email default in its place")
	require.ErrorIs(t, route.Armable(), outboundmessages.ErrRouteHeld)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.NoIntegration, res.Hold)
	assert.Zero(t, res.MessageID)
	assert.Empty(t, env.CustomerMail.Messages())
}

// A Connection the provider stopped holds every Integration through it at once, each with the same
// reason and none with a state of its own (ADR 0327). Fixtures: Meridian's enabled email Integrations
// of one Connection.
func TestAStoppedConnectionHoldsEveryIntegrationThroughIt(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.MeridianID)
	account := *env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationMeridianStoppedID).ConnectionID
	siblings := env.Unscoped.Integration.Query().
		Where(integration.ConnectionID(account), integration.Enabled(true), integration.DiscardedAtIsNil(), integration.ChannelEQ(channels.Email)).
		IDsX(t.Context())
	holds := lo.Map(siblings, func(id int64, _ int) holdreason.Reason {
		route, err := newModule(env).Route(t.Context(), s, channels.Email, &id)
		require.NoError(t, err)
		return route.Hold
	})

	assert.Equal(t, slices.Repeat([]holdreason.Reason{holdreason.ProviderStopped}, len(holds)), holds)
	assert.Contains(t, siblings, int64(fixtures.IntegrationMeridianStoppedID))
	assert.Contains(t, siblings, int64(fixtures.IntegrationMeridianDraftOnlyID))
}

// A Workspace with no default email Integration (Globex) has nothing to send through: the send is
// held for it and nothing goes out.
func TestASendInAWorkspaceWithNoDefaultIntegrationIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*outboundmessages.Module](env)
	globex := env.DB.Scoped(fixtures.GlobexID)

	route, err := m.Route(t.Context(), globex, channels.Email, nil)
	require.NoError(t, err)
	res, err := m.Send(t.Context(), globex, transactional("tx:globex", "a@example.com"))
	require.NoError(t, err)

	assert.Equal(t, holdreason.NoIntegration, route.Hold)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.NoIntegration, res.Hold)
	assert.Empty(t, env.CustomerMail.Messages())
}

// An Integration whose stored configuration builds no sender (messaging.ErrUnusableConfig) holds
// the route like one that cannot send, and the setup check shows that hold.
func TestTheRouteOfAnIntegrationWhoseConfigBuildsNoSenderIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	m := withSenders(env, senders{err: fmt.Errorf("%w: the configuration does not decrypt", messaging.ErrUnusableConfig)})

	route, err := m.Route(t.Context(), acme(env), channels.Email, nil)

	require.NoError(t, err)
	assert.Equal(t, holdreason.NoIntegration, route.Hold)
	require.ErrorIs(t, route.Armable(), outboundmessages.ErrRouteHeld)

	setup, err := m.SetupSenders(t.Context(), acme(env))
	require.NoError(t, err)
	sender, ok := lo.Find(setup, func(sender outboundmessages.SetupSender) bool {
		return sender.ID == fixtures.IntegrationAcmeDefaultID
	})
	require.True(t, ok, "Acme's default email Integration is listed")
	assert.Equal(t, new(holdreason.NoIntegration), sender.RouteHold)
}
