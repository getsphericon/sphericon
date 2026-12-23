package attentionobservation_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/insights/attentionobservation"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/webhookendpointediting"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

// observing observes a fixture Workspace that has already observed a lost Sending domain
// (fixtures/attention_items.yml): AttentionLoss, whose first endpoint is subscribed to the resolved
// event and whose second is not, or AttentionKept, whose two endpoints both are.
type observing struct {
	t         *testing.T
	workspace int64
	first     int64
	env       *testhelper.TestEnv
	endpoints *webhookendpoints.Module
	editing   *webhookendpointediting.UseCase
	module    *attentionobservation.Module
}

func newObserving(t *testing.T) *observing {
	t.Helper()
	return observingWorkspace(t, fixtures.AttentionLossID, fixtures.WebhookAttentionLossSubscribedID)
}

func observingWorkspace(t *testing.T, workspace, first int64) *observing {
	t.Helper()
	env := testhelper.Setup(t)
	return &observing{t: t, workspace: workspace, first: first, env: env, endpoints: testhelper.Module[*webhookendpoints.Module](env), editing: testhelper.Module[*webhookendpointediting.UseCase](env), module: testhelper.Module[*attentionobservation.Module](env)}
}

func (o *observing) scope() *ent.Scoped { return o.env.DB.Scoped(o.workspace) }

func (o *observing) endpoint(id int64) *ent.WebhookEndpoint {
	o.t.Helper()
	e, err := o.endpoints.Get(o.t.Context(), o.scope(), id)
	require.NoError(o.t, err)
	return e.WebhookEndpoint
}

func (o *observing) subscribed() *ent.WebhookEndpoint {
	return o.endpoint(o.first)
}

func (o *observing) subscribeToAttention() {
	o.t.Helper()
	e := o.endpoint(fixtures.WebhookAttentionLossSecondID)
	// test writes: subscribing after the observation is the change between two observations that the test is about
	_, err := o.editing.Update(o.t.Context(), o.scope(), e.ID, webhookendpoints.UpdateInput{
		Revision: new(e.Revision), EventTypes: patch.Set([]string{orchestrationevents.NameAttentionResolved}),
	})
	require.NoError(o.t, err)
}

func (o *observing) observe(blocked ...attentionobservation.BlockedItem) {
	o.t.Helper()
	ctx := o.t.Context()
	require.NoError(o.t, o.env.Bus.WithinWorkspaceLockTx(ctx, o.scope(), func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		// test writes: Record is the operation under test: every caller asserts the items it observes and resolves
		return o.module.Record(ctx, l, blocked)
	}))
}

func (o *observing) stored() (items int, baseline bool) {
	o.t.Helper()
	items, err := o.scope().AttentionItem().Query().Count(o.t.Context())
	require.NoError(o.t, err)
	baseline, err = o.scope().AttentionBaseline().Query().Exist(o.t.Context())
	require.NoError(o.t, err)
	return items, baseline
}

// Lose and restore a subscription between observations. Only an uninterrupted subscription should
// report the resolution of a previously observed blocked item.
func TestObservationAfterLosingTheLastSubscriber(t *testing.T) {
	for _, tc := range []struct {
		name string
		lose func(*observing) error
	}{
		{"filter replaced", func(o *observing) error {
			e := o.subscribed()
			// test writes: replacing the filter loses the last subscriber, the change between two observations that the test is about
			_, err := o.editing.Update(o.t.Context(), o.scope(), e.ID, webhookendpoints.UpdateInput{
				Revision: new(e.Revision), EventTypes: patch.Set([]string{"contact.created"}),
			})
			return err
		}},
		{"disabled by owner", func(o *observing) error {
			e := o.subscribed()
			// test writes: disabling the endpoint loses the last subscriber, the change between two observations that the test is about
			_, err := o.editing.Update(o.t.Context(), o.scope(), e.ID, webhookendpoints.UpdateInput{
				Revision: new(e.Revision), Enabled: patch.Set(false),
			})
			return err
		}},
		{"disabled after HTTP 410", func(o *observing) error {
			// test writes: the provider's 410 disables the endpoint and loses the last subscriber, the change between two observations that the test is about
			return o.endpoints.RecordDelivery(o.t.Context(), o.scope(), o.subscribed(), &webhook.DeliveryError{Kind: webhookerror.HTTPStatus, Status: http.StatusGone})
		}},
		{"last endpoint deleted", func(o *observing) error {
			// test writes: deleting the last endpoint loses the last subscriber, the change between two observations that the test is about
			return o.endpoints.Delete(o.t.Context(), o.scope(), o.subscribed().ID)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := newObserving(t)
			items, baseline := o.stored()
			require.True(t, baseline)
			require.NotZero(t, items)

			require.NoError(t, tc.lose(o))
			o.subscribeToAttention()
			o.observe()

			resolutions := testhelper.Queued[*orchestrationevents.AttentionChange](t, o.env, orchestrationevents.NameAttentionResolved)
			assert.Empty(t, resolutions, "a subscription that began after the observation does not report what it saw")
			items, baseline = o.stored()
			assert.Zero(t, items)
			assert.True(t, baseline, "the observation after the gap is a first one")
		})
	}
}

func TestTheFirstObservationOfANewSubscriptionOnlyRecords(t *testing.T) {
	o := newObserving(t)
	// test writes: deleting the subscribed endpoint is the loss of a subscriber the observation then runs after
	require.NoError(t, o.endpoints.Delete(t.Context(), o.scope(), o.subscribed().ID))
	o.subscribeToAttention()

	o.observe(attentionobservation.BlockedItem{
		Kind: orchestrationevents.AttentionBroadcastHeld, ObjectType: orchestrationevents.AttentionObjectBroadcast, ObjectID: "2001",
	})

	opened := testhelper.Queued[*orchestrationevents.AttentionChange](t, o.env, orchestrationevents.NameAttentionOpened)
	assert.Empty(t, opened)
	items, baseline := o.stored()
	assert.Equal(t, 1, items)
	assert.True(t, baseline)
}

func TestAnotherSubscriberKeepsTheObservedAttentionItems(t *testing.T) {
	o := observingWorkspace(t, fixtures.AttentionKeptID, fixtures.WebhookAttentionKeptFirstID)
	// test writes: deleting the first subscribed endpoint is the change between two observations that the test is about
	require.NoError(t, o.endpoints.Delete(t.Context(), o.scope(), o.subscribed().ID))
	o.observe()
	changes := testhelper.Queued[*orchestrationevents.AttentionChange](t, o.env, orchestrationevents.NameAttentionResolved)
	resolvedIDs := lo.Map(changes, func(c *orchestrationevents.AttentionChange, _ int) string { return c.ObjectID })
	assert.Equal(t, []string{strconv.FormatInt(fixtures.SendingDomainLostID, 10)}, resolvedIDs)
}

// An opening of a held Broadcast carries the hard bounces, the messages sent and the Recipients left
// as they stood when it opened (ADR 0269); a resolution keeps no figures.
func TestTheOpeningOfABroadcastHeldForItsBouncesCarriesTheirFigures(t *testing.T) {
	o := newObserving(t)

	o.observe(attentionobservation.BlockedItem{
		Kind: orchestrationevents.AttentionBroadcastHeld, ObjectType: orchestrationevents.AttentionObjectBroadcast, ObjectID: "2001",
		Bounces: &orchestrationevents.AttentionBounces{HardBounces: 12, Sent: 100, Left: 40},
	})
	o.observe()

	opened := testhelper.Queued[*orchestrationevents.AttentionChange](t, o.env, orchestrationevents.NameAttentionOpened)
	resolved := testhelper.Queued[*orchestrationevents.AttentionChange](t, o.env, orchestrationevents.NameAttentionResolved)
	openedBounces := lo.Map(opened, func(c *orchestrationevents.AttentionChange, _ int) *orchestrationevents.AttentionBounces {
		return c.Bounces
	})
	assert.Equal(t, []*orchestrationevents.AttentionBounces{{HardBounces: 12, Sent: 100, Left: 40}}, openedBounces)
	for _, change := range resolved {
		assert.Nil(t, change.Bounces)
	}
}

// The last subscriber goes between the moment the use case looks at the endpoints and the moment its
// write begins: a create whose Suppression authority check (run after the use case is entered and
// before the write's transaction) deletes the one subscribed endpoint. The write still begins a
// subscription from a gap, so the observation it finds is no longer the new subscription's.
func TestASubscriberLostWhileACreateIsUnderwayStartsTheNewSubscriptionSilent(t *testing.T) {
	o := newObserving(t)
	_, baseline := o.stored()
	require.True(t, baseline)

	// test writes: the create that begins a subscription after the gap is the operation under test
	_, err := o.editing.Create(t.Context(), o.scope(), webhookendpoints.CreateInput{
		URL:        "https://example.com/hook",
		EventTypes: []string{orchestrationevents.NameAttentionResolved, contactevents.NameSuppressionAdded},
		Authority: webhookendpoints.Authority{Suppressions: func() error {
			// test writes: the concurrent loss of the last subscriber, which the interleaving is about
			return o.endpoints.Delete(t.Context(), o.scope(), o.subscribed().ID)
		}},
	})
	require.NoError(t, err)
	o.observe()

	resolutions := testhelper.Queued[*orchestrationevents.AttentionChange](t, o.env, orchestrationevents.NameAttentionResolved)
	assert.Empty(t, resolutions, "a subscription that began after the gap does not report what the earlier one saw")
	items, baseline := o.stored()
	assert.Zero(t, items)
	assert.True(t, baseline)
}

// A path to the module that skips the use case cannot begin a subscription: the module refuses a
// create or an update that carries no guard, and writes nothing.
func TestTheModuleRefusesAWriteThatBeginsASubscriptionWithoutAGuard(t *testing.T) {
	o := newObserving(t)
	e := o.endpoint(fixtures.WebhookAttentionLossSecondID)

	// test writes: the unguarded update the module refuses is the operation under test
	_, err := o.endpoints.Update(t.Context(), o.scope(), e.ID, webhookendpoints.UpdateInput{
		Revision: new(e.Revision), EventTypes: patch.Set([]string{orchestrationevents.NameAttentionResolved}),
	})
	require.ErrorIs(t, err, webhookendpoints.ErrUnguarded)
	// test writes: the unguarded create the module refuses is the operation under test
	_, err = o.endpoints.Create(t.Context(), o.scope(), webhookendpoints.CreateInput{
		URL: "https://example.com/hook", EventTypes: []string{orchestrationevents.NameAttentionOpened},
	})
	require.ErrorIs(t, err, webhookendpoints.ErrUnguarded)

	assert.Equal(t, e.EventTypes, o.endpoint(e.ID).EventTypes)
	page, err := o.endpoints.List(t.Context(), o.scope(), pagination.Params{Page: 1, PageSize: 10}, "example.com/hook")
	require.NoError(t, err)
	assert.Empty(t, page.Items)
}
