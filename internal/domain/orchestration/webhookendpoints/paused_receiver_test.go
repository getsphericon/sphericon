package webhookendpoints_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// limited is a receiver that answers every delivery with a 429 for two minutes, and keeps the ids of the
// deliveries it was sent.
type limited struct{ sent []string }

func (l *limited) Do(r *http.Request) (*http.Response, error) {
	l.sent = append(l.sent, r.Header.Get(standardwebhooks.HeaderWebhookID))
	return &http.Response{StatusCode: http.StatusTooManyRequests, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{"Retry-After": []string{"120"}}}, nil
}

// A 429 holds back the queued deliveries to the endpoint and a Redelivery alike: nothing is sent and no
// attempt is recorded. The Redelivery comes back when the pause ends, before the delivery (ADR 0418).
func TestAQueuedDeliveryAndARedeliveryAreHeldBackWhileTheirReceiverIsPaused(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	receiver := &limited{}
	now := env.FixturesNow()
	clock := func() time.Time { return now }
	mod := webhookendpoints.New(env.Bus, env.Cipher, nil, receiver, httpcall.NewReceivers(clock), clock)
	attempts := func() int {
		n, err := acme.WebhookAttempt().Query().Where(webhookattempt.WebhookEndpointID(fixtures.WebhookCodebasicsID), webhookattempt.DeliveryID("msg_1")).Count(t.Context())
		require.NoError(t, err)
		return n
	}
	in := webhookendpoints.DeliverInput{DeliveryID: "msg_1", Attempt: jobrun.Attempt{Number: 1, Limit: 3}}
	refused := mod.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)
	require.Equal(t, 2*time.Minute, refused.Wait)
	recorded := attempts()

	held := mod.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)

	recordedHeld := attempts()
	assert.Equal(t, []string{"msg_1"}, receiver.sent)
	assert.Greater(t, held.Wait, 2*time.Minute)
	assert.Equal(t, recorded, recordedHeld, "a delivery that was not sent is no attempt")

	again := webhookendpoints.DeliverInput{DeliveryID: "msg_1", Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: now}}
	redelivery := mod.Redeliver(t.Context(), acme, fixtures.WebhookCodebasicsID, again)

	recordedHeld = attempts()
	assert.Equal(t, 2*time.Minute, redelivery.Wait, "it comes back when the pause ends")
	assert.Less(t, redelivery.Wait, held.Wait)
	assert.Equal(t, []string{"msg_1"}, receiver.sent)
	assert.Equal(t, recorded, recordedHeld)

	now = now.Add(2 * time.Minute)
	made := mod.Redeliver(t.Context(), acme, fixtures.WebhookCodebasicsID, again)

	recordedMade := attempts()
	assert.Equal(t, jobrun.Outcome{}, made, "its one attempt is made, refused or not")
	assert.Equal(t, []string{"msg_1", "msg_1"}, receiver.sent)
	assert.Equal(t, recorded+1, recordedMade)
}

// A delivery that is held at the retry horizon ends, and its refusal is kept as an attempt: without one
// its owner could not see that it was lost, nor redeliver it.
func TestADeliveryGivenUpWhileItIsHeldLeavesAnAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	receiver := &limited{}
	// The delivery was kept an hour before the fixtures' now: a minute is left of its 72 hours.
	now := env.FixturesNow().Add(webhook.HookRetryHorizon - time.Hour - time.Minute)
	clock := func() time.Time { return now }
	mod := webhookendpoints.New(env.Bus, env.Cipher, nil, receiver, httpcall.NewReceivers(clock), clock)
	in := webhookendpoints.DeliverInput{DeliveryID: "msg_1", Attempt: jobrun.Attempt{Number: 1, Limit: 3}}
	before := acme.WebhookAttempt().Query().IDsX(t.Context())
	refused := mod.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)
	require.Equal(t, 2*time.Minute, refused.Wait, "the receiver is paused")

	now = now.Add(time.Minute)
	ended := mod.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)

	var held *httpcall.HeldError
	require.ErrorAs(t, ended.Cancel, &held)
	assert.Equal(t, []string{"msg_1"}, receiver.sent, "it is not sent again")
	added := acme.WebhookAttempt().Query().Where(webhookattempt.IDNotIn(before...)).AllX(t.Context())
	assert.Equal(t, []int{http.StatusTooManyRequests, http.StatusTooManyRequests},
		lo.Map(added, func(a *ent.WebhookAttempt, _ int) int { return lo.FromPtr(a.HTTPStatus) }), "the one that was sent and the one given up")
	health := acme.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().OnlyX(t.Context()).Edges.Health
	assert.Nil(t, health.ConsecutiveFailures, "a refusal is no failure of the endpoint")
}

// The pause is kept with the endpoint, so a replica whose gate did not hear the 429 holds the queued
// deliveries too (ADR 0418).
func TestAGateThatDidNotHearTheRefusalHoldsTheDeliveriesToo(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	receiver := &limited{}
	now := env.FixturesNow()
	clock := func() time.Time { return now }
	replica := func() *webhookendpoints.Module {
		return webhookendpoints.New(env.Bus, env.Cipher, nil, receiver, httpcall.NewReceivers(clock), clock)
	}
	in := webhookendpoints.DeliverInput{DeliveryID: "msg_1", Attempt: jobrun.Attempt{Number: 1, Limit: 3}}
	refused := replica().Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)
	require.Equal(t, 2*time.Minute, refused.Wait)
	other := replica()

	now = now.Add(time.Minute)
	held := other.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)

	assert.Equal(t, []string{"msg_1"}, receiver.sent)
	assert.Greater(t, held.Wait, time.Minute)

	now = now.Add(time.Minute)
	other.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)

	assert.Equal(t, []string{"msg_1", "msg_1"}, receiver.sent, "the pause is over")
}
