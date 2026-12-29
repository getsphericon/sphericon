package webhookendpoints_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// limited is a receiver that answers every delivery with a 429 for two minutes.
type limited struct{ calls int }

func (l *limited) Do(*http.Request) (*http.Response, error) {
	l.calls++
	return &http.Response{StatusCode: http.StatusTooManyRequests, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{"Retry-After": []string{"120"}}}, nil
}

// A 429 holds back the queued deliveries to the endpoint: nothing is sent and no attempt is recorded. A
// Redelivery, which a person asked for, goes out all the same (ADR 0416).
func TestAQueuedDeliveryIsHeldBackWhileItsReceiverIsPausedAndARedeliveryIsNot(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	receiver := &limited{}
	now := env.FixturesNow()
	clock := func() time.Time { return now }
	mod := webhookendpoints.New(env.Bus, env.Cipher, nil, receiver, httpcall.NewReceivers(clock), clock)
	attempts := func() int {
		n, err := acme.WebhookAttempt().Query().Where(webhookattempt.WebhookEndpointID(fixtures.WebhookCodebasicsID), webhookattempt.DeliveryID("msg_1")).Count(t.Context())
		require.NoError(t, err)
		return n
	}
	in := webhookendpoints.DeliverInput{DeliveryID: "msg_1", Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: now}}
	refused := mod.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)
	require.Equal(t, 2*time.Minute, refused.Wait)
	recorded := attempts()

	held := mod.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, in)

	assert.Equal(t, 1, receiver.calls)
	assert.Greater(t, held.Wait, 2*time.Minute)
	assert.Equal(t, recorded, attempts(), "a delivery that was not sent is no attempt")

	require.NoError(t, mod.Redeliver(t.Context(), acme, fixtures.WebhookCodebasicsID, "msg_1"))
	assert.Equal(t, 2, receiver.calls)
	assert.Equal(t, recorded+1, attempts())
}

// A delivery that is held at the retry horizon ends, and its refusal is kept as an attempt: without one
// its owner could not see that it was lost, nor redeliver it.
func TestADeliveryGivenUpWhileItIsHeldLeavesAnAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	receiver := &limited{}
	now := env.FixturesNow()
	clock := func() time.Time { return now }
	mod := webhookendpoints.New(env.Bus, env.Cipher, nil, receiver, httpcall.NewReceivers(clock), clock)
	deliver := func(queuedAt time.Time) jobrun.Outcome {
		return mod.Deliver(t.Context(), acme, fixtures.WebhookCodebasicsID, webhookendpoints.DeliverInput{DeliveryID: "msg_1", Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: queuedAt}})
	}
	before := acme.WebhookAttempt().Query().IDsX(t.Context())
	require.Equal(t, 2*time.Minute, deliver(now).Wait, "the receiver is paused")

	ended := deliver(now.Add(-webhook.HookRetryHorizon))

	var held *httpcall.HeldError
	require.ErrorAs(t, ended.Cancel, &held)
	assert.Equal(t, 1, receiver.calls, "it is not sent")
	added := acme.WebhookAttempt().Query().Where(webhookattempt.IDNotIn(before...)).AllX(t.Context())
	assert.Equal(t, []int{http.StatusTooManyRequests, http.StatusTooManyRequests},
		lo.Map(added, func(a *ent.WebhookAttempt, _ int) int { return lo.FromPtr(a.HTTPStatus) }), "the one that was sent and the one given up")
	health := acme.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().OnlyX(t.Context()).Edges.Health
	assert.Nil(t, health.ConsecutiveFailures, "a refusal is no failure of the endpoint")
}
