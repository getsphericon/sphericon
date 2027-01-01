package webhookendpoints_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestAttentionRequiresAnEnabledExplicitSubscription(t *testing.T) {
	r := newRecording(t)
	ctx := t.Context()
	e := r.endpoint()
	for _, step := range []struct {
		filter  []string
		enabled bool
		wants   bool
	}{
		{nil, true, false},
		{[]string{"needs_attention.opened"}, true, true},
		{[]string{"needs_attention.resolved"}, true, true},
		{[]string{"needs_attention.resolved"}, false, false},
		{[]string{"contact.created"}, true, false},
	} {
		updated, err := r.mod.Update(ctx, r.scope(), e.ID, webhookendpoints.UpdateInput{
			Revision: new(e.Revision), Enabled: patch.Set(step.enabled), EventTypes: patch.Set(step.filter),
			Guard: noGuard,
		})
		require.NoError(t, err)
		e = updated.WebhookEndpoint
		subscribed, err := r.mod.SubscribesToAttention(ctx, r.scope())
		require.NoError(t, err)
		assert.Equal(t, step.wants, subscribed)
	}
}

// A parked delivery waits for its owner and not for its turn, so a disabled endpoint is never late.
func TestLateIsAnEnabledEndpointWithItsOldestDeliveryThatWaits(t *testing.T) {
	env := testhelper.Setup(t)
	mod := testhelper.Module[*webhookendpoints.Module](env)
	initech := scoped.New(env.DB, fixtures.InitechID)
	now := time.Now().UTC().Truncate(time.Second)
	for id, waited := range map[string]time.Duration{"evt-young": time.Hour, "evt-old": 30 * time.Hour, "evt-older": 31 * time.Hour} {
		// test writes: a delivery that waits since then, as its dispatch keeps it
		require.NoError(t, webhookendpoints.NewSubscriptions(env.Bus, func() time.Time { return now.Add(-waited) }).Keep(t.Context(), initech, events.WebhookDelivery{
			Name: systemevent.ContactCreated, ID: id, Body: func(context.Context) ([]byte, error) { return []byte("{}"), nil },
		}))
	}
	type late struct {
		endpoint int64
		since    time.Time
	}
	read := func(keptBefore time.Time) []late {
		found, err := mod.Late(t.Context(), initech, keptBefore)
		require.NoError(t, err)
		return lo.Map(found, func(l webhookendpoints.Late, _ int) late { return late{l.Endpoint.ID, l.Since.UTC()} })
	}

	afterADay := read(now.Add(-24 * time.Hour))
	afterTwo := read(now.Add(-48 * time.Hour))
	// test writes: the owner's disable, after which the deliveries are not late
	_, err := mod.Update(t.Context(), initech, fixtures.WebhookInitechID, webhookendpoints.UpdateInput{Enabled: patch.Set(false), Guard: noGuard})
	require.NoError(t, err)
	disabled := read(now.Add(-24 * time.Hour))

	assert.Equal(t, []late{{fixtures.WebhookInitechID, now.Add(-31 * time.Hour)}}, afterADay)
	assert.Empty(t, afterTwo)
	assert.Empty(t, disabled)
}
