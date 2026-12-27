package outboundmessages_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// The Acme Integration IntegrationAcmeLimitS1ID sends through a Connection of one message a second.

// waits is a module whose sends record the slots they wait for, doing during in each wait.
func waits(env *testhelper.TestEnv, slots *[]time.Duration, during func(context.Context) error) *outboundmessages.Module {
	return configured(env, outboundmessages.Config{Wait: func(ctx context.Context, d time.Duration) error {
		*slots = append(*slots, d)
		if during == nil {
			return nil
		}
		return during(ctx)
	}})
}

func TestASendShortOfATokenByAMomentWaitsForItsSlot(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	var slots []time.Duration
	m := waits(env, &slots, nil)
	send := sendVia(fixtures.IntegrationAcmeLimitS2ID)

	outcomes := make([]outboundmessages.Outcome, 0, 4)
	for _, key := range []string{"bc:1", "bc:2", "bc:3", "bc:4"} {
		outcomes = append(outcomes, send(t, m, env, key).Outcome)
	}
	refused := send(t, m, env, "bc:5")

	assert.Equal(t, []outboundmessages.Outcome{outboundmessages.Sent, outboundmessages.Sent, outboundmessages.Sent, outboundmessages.Sent}, outcomes)
	assert.Equal(t, []time.Duration{500 * time.Millisecond, time.Second, 1500 * time.Millisecond}, slots)
	assert.Equal(t, outboundmessages.Deferral, refused.Outcome, "a slot further ahead is not taken")
	assert.Equal(t, 2*time.Second, refused.Wait)
}

// What stops a send while it waits for its slot: nothing goes out, the claim is dropped, and the
// slot and the counts are given back.
func TestASendThatStopsWhileItWaitsGivesItsSlotBack(t *testing.T) {
	for name, c := range map[string]struct {
		during func(t *testing.T, env *testhelper.TestEnv) func(context.Context) error
		want   outboundmessages.Result
		err    error
	}{
		"the process stops": {
			during: func(*testing.T, *testhelper.TestEnv) func(context.Context) error {
				return func(ctx context.Context) error { return ctx.Err() }
			},
			err: context.Canceled,
		},
		"the account is refused": {
			during: func(_ *testing.T, env *testhelper.TestEnv) func(context.Context) error {
				return func(ctx context.Context) error {
					s := acme(env)
					row := s.Integration().Query().Where(integration.ID(fixtures.IntegrationAcmeLimitS1ID)).
						WithConnection(func(q *ent.ConnectionQuery) { q.WithProviderState() }).OnlyX(ctx)
					// test writes: the Hold that lands during the wait is the scenario under test
					return testhelper.Module[*integrations.Standing](env).RecordRefused(ctx, s, row)
				}
			},
			want: outboundmessages.Result{Outcome: outboundmessages.Held, Hold: holdreason.ProviderRefused},
		},
	} {
		t.Run(name, func(t *testing.T) {
			clock := startClock()
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			var slots []time.Duration
			first := sendVia(fixtures.IntegrationAcmeLimitS1ID)(t, newModule(env), env, "bc:1")
			require.Equal(t, outboundmessages.Sent, first.Outcome)
			before := countedVia(t, env, newModule(env), "email", fixtures.AcmeID, fixtures.IntegrationAcmeLimitS1ID)
			// The process stops by ending the context of its send.
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			during := c.during(t, env)
			m := waits(env, &slots, func(waiting context.Context) error {
				if c.err != nil {
					stop()
				}
				return during(waiting)
			})

			// test writes: Send is the operation under test.
			res, err := m.Send(ctx, acme(env), named(marketing(t, env, "bc:2", fixtures.ContactAliceID), fixtures.IntegrationAcmeLimitS1ID))

			require.ErrorIs(t, err, c.err)
			assert.Equal(t, c.want, res)
			assert.Equal(t, []time.Duration{time.Second}, slots)
			sent := env.CustomerMail.Messages()
			assert.Equal(t, []int64{first.MessageID}, outboundIDs(sent), "the waiting message did not go out")
			handedOver := acme(env).OutboundMessage().Query().
				Where(outboundmessage.IdempotencyKey("bc:2"), outboundmessage.HandedOverAtNotNil()).IDsX(t.Context())
			assert.Empty(t, handedOver)
			after := countedVia(t, env, newModule(env), "email", fixtures.AcmeID, fixtures.IntegrationAcmeLimitS1ID)
			assert.Equal(t, before, after)
			// Its claim is released: the next attempt may take it over at once.
			leased := acme(env).OutboundMessage().Query().
				Where(outboundmessage.IdempotencyKey("bc:2"), outboundmessage.LeaseEndsAtNotNil()).IDsX(t.Context())
			assert.Empty(t, leased)
			connection := connectionOf(t, env, fixtures.AcmeID, fixtures.IntegrationAcmeLimitS1ID)
			limiter := env.Unscoped.ConnectionLimiter.Query().Where(connectionlimiter.ConnectionID(connection.ID)).OnlyX(t.Context())
			assert.InDelta(t, 0, *limiter.SecondTokens, 1e-9, "the slot is free again")
		})
	}
}
