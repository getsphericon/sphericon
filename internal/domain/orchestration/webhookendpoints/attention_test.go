package webhookendpoints_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
		})
		require.NoError(t, err)
		e = updated.WebhookEndpoint
		subscribed, err := r.mod.SubscribesToAttention(ctx, r.scope())
		require.NoError(t, err)
		assert.Equal(t, step.wants, subscribed)
	}
}

// newAttentionRecording records on AttentionLoss: its endpoint is subscribed to the resolved event
// and it has observed the fixture's lost Sending domain (fixtures/attention_items.yml).
func newAttentionRecording(t *testing.T) *recording {
	t.Helper()
	return newRecordingOf(t, fixtures.AttentionLossID, fixtures.WebhookAttentionLossSubscribedID)
}

func (r *recording) subscribeToAttention() {
	r.t.Helper()
	ctx := r.t.Context()
	id := int64(fixtures.WebhookAttentionLossSecondID)
	// test writes: restoring the subscription is the operation under test: the callers assert no resolution is reported after the loss
	_, err := r.mod.Update(ctx, r.scope(), id, webhookendpoints.UpdateInput{
		Revision: new(testhelper.WebhookRevisionIn(ctx, r.t, r.scope(), id)), EventTypes: patch.Set([]string{orchestrationevents.NameAttentionResolved}),
	})
	require.NoError(r.t, err)
}

func (r *recording) observeAttention(blocked ...webhookendpoints.BlockedItem) {
	r.t.Helper()
	ctx := r.t.Context()
	require.NoError(r.t, r.env.Bus.WithinWorkspaceLockTx(ctx, r.scope(), func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		// test writes: RecordAttention is the operation under test: every caller asserts the items it observes and resolves
		return r.mod.RecordAttention(ctx, l, blocked)
	}))
}

// Lose and restore a subscription between ticks. Only an uninterrupted subscription should
// report the resolution of a previously observed blocked item.
func TestAttentionObservationAfterLosingAnEndpoint(t *testing.T) {
	for _, tc := range []struct {
		name string
		lose func(*recording) error
	}{
		{"filter replaced", func(r *recording) error {
			e := r.endpoint()
			_, err := r.mod.Update(r.t.Context(), r.scope(), e.ID, webhookendpoints.UpdateInput{
				Revision: new(e.Revision), EventTypes: patch.Set([]string{"contact.created"}),
			})
			return err
		}},
		{"disabled by owner", func(r *recording) error {
			e := r.endpoint()
			_, err := r.mod.Update(r.t.Context(), r.scope(), e.ID, webhookendpoints.UpdateInput{
				Revision: new(e.Revision), Enabled: patch.Set(false),
			})
			return err
		}},
		{"disabled after HTTP 410", func(r *recording) error {
			return r.mod.RecordDelivery(r.t.Context(), r.scope(), r.endpoint(), status(http.StatusGone))
		}},
		{"last endpoint deleted", func(r *recording) error {
			return r.mod.Delete(r.t.Context(), r.scope(), r.endpoint().ID)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newAttentionRecording(t)
			require.NoError(t, tc.lose(r))
			r.subscribeToAttention()
			r.observeAttention()
			resolutions := testhelper.Queued[*orchestrationevents.AttentionChange](t, r.env, orchestrationevents.NameAttentionResolved)
			assert.Empty(t, resolutions)
		})
	}
}

func TestAnotherSubscriberKeepsTheObservedAttentionItems(t *testing.T) {
	r := newAttentionRecording(t)
	r.subscribeToAttention()
	require.NoError(t, r.mod.Delete(t.Context(), r.scope(), r.endpoint().ID))
	r.observeAttention()
	changes := testhelper.Queued[*orchestrationevents.AttentionChange](t, r.env, orchestrationevents.NameAttentionResolved)
	resolvedIDs := make([]string, 0, len(changes))
	for _, change := range changes {
		resolvedIDs = append(resolvedIDs, change.ObjectID)
	}
	assert.Equal(t, []string{strconv.FormatInt(fixtures.SendingDomainLostID, 10)}, resolvedIDs)
}

func TestSuccessfulDeliveryCanFinishDuringAttentionObservation(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	mod := testhelper.Module[*webhookendpoints.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	e, err := mod.Get(t.Context(), s, fixtures.WebhookCodebasicsID)
	require.NoError(t, err)
	e, err = mod.Update(t.Context(), s, e.WebhookEndpoint.ID, webhookendpoints.UpdateInput{
		Revision: new(e.WebhookEndpoint.Revision), EventTypes: patch.Set([]string{"needs_attention.opened"}),
	})
	require.NoError(t, err)
	err = env.RunBesideKey(t, postgres.WorkspaceKey("workspace", fixtures.AcmeID), func() error {
		return mod.RecordDelivery(t.Context(), s, e.WebhookEndpoint, nil)
	})
	require.NoError(t, err)
}

// An opening of a held Broadcast carries the hard bounces, the messages sent and the Recipients left
// as they stood when it opened (ADR 0269); a resolution keeps no figures.
func TestTheOpeningOfABroadcastHeldForItsBouncesCarriesTheirFigures(t *testing.T) {
	r := newAttentionRecording(t)

	r.observeAttention(webhookendpoints.BlockedItem{
		Kind: orchestrationevents.AttentionBroadcastHeld, ObjectType: orchestrationevents.AttentionObjectBroadcast, ObjectID: "2001",
		Bounces: &orchestrationevents.AttentionBounces{HardBounces: 12, Sent: 100, Left: 40},
	})
	r.observeAttention()

	opened := testhelper.Queued[*orchestrationevents.AttentionChange](t, r.env, orchestrationevents.NameAttentionOpened)
	resolved := testhelper.Queued[*orchestrationevents.AttentionChange](t, r.env, orchestrationevents.NameAttentionResolved)
	openedBounces := lo.Map(opened, func(c *orchestrationevents.AttentionChange, _ int) *orchestrationevents.AttentionBounces {
		return c.Bounces
	})
	assert.Equal(t, []*orchestrationevents.AttentionBounces{{HardBounces: 12, Sent: 100, Left: 40}}, openedBounces)
	for _, change := range resolved {
		assert.Nil(t, change.Bounces)
	}
}
