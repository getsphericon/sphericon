package webhookendpoints_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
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
