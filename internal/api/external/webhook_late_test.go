package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// waitingDeliveries is the number the endpoint shows when it is read on its own.
func (h *webhookRedeliveriesHarness) waitingDeliveries() int {
	h.t.Helper()
	waiting := h.endpointRow(h.id).WaitingDeliveries
	require.NotNil(h.t, waiting)
	return *waiting
}

func TestExternalWebhookEndpointCountsWhatWaitsForItsTurnAndWhatItKeepsWhileDisabled(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	none := h.waitingDeliveries()
	h.publish("counted.first@example.com")
	h.publish("counted.second@example.com")
	queued := h.waitingDeliveries()
	h.enable(false)
	h.work()
	parked := h.waitingDeliveries()

	h.enable(true)
	h.work()

	sent := h.waitingDeliveries()
	assert.Equal(t, []int{0, 2, 2, 0}, []int{none, queued, parked, sent})
}

// parkedTwo is a harness whose disabled endpoint keeps two deliveries.
func parkedTwo(t *testing.T) *webhookRedeliveriesHarness {
	t.Helper()
	return keptHarness(t, fixtures.WebhookRelayKeptDisabledID)
}

func TestExternalWebhookEndpointShowsHowManyDeliveriesWait(t *testing.T) {
	h := parkedTwo(t)

	hook, err := h.manager.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookID: h.id})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewOptInt32(2), hook.Response.WaitingDeliveries)
}

func TestExternalWebhookEndpointShowsHowManyDeliveriesWaitInTheFrontend(t *testing.T) {
	h := parkedTwo(t)
	owner := h.env.SiteActor(t, fixtures.RelayOwnerEmail)
	params := siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](h.workspace), WebhookID: siteapi.EntityID(h.id)}

	onSite, err := owner.SiteWebhooksGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(2), onSite.WaitingDeliveries)
}

func TestExternalWebhookListDoesNotCountWhatWaits(t *testing.T) {
	h := parkedTwo(t)

	listed, err := h.manager.WebhooksList(t.Context(), externalapi.WebhooksListParams{})

	require.NoError(t, err)
	counts := lo.Map(listed.Items, func(e externalapi.WebhookResource, _ int) lo.Tuple2[externalapi.EntityID, externalapi.OptInt32] {
		return lo.T2(e.ID, e.WaitingDeliveries)
	})
	uncounted := lo.Map([]int64{
		fixtures.WebhookRelayKeptSentID, fixtures.WebhookRelayKeptDisabledID, fixtures.WebhookRelayKeptWaitingID,
		fixtures.WebhookRelayKeptLateID, fixtures.WebhookRelayKeptExpiredID, fixtures.WebhookRelayKeptPausedID,
	}, func(id int64, _ int) lo.Tuple2[externalapi.EntityID, externalapi.OptInt32] {
		return lo.T2(entityIDString(id), externalapi.OptInt32{})
	})
	assert.ElementsMatch(t, uncounted, counts)
}

func TestExternalWebhookEndpointCountsWhatItsReceiverRefusedForNow(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.status.Store(http.StatusTooManyRequests)
	h.publish("refused@example.com")

	h.work()

	waiting := h.waitingDeliveries()
	assert.Equal(t, 1, waiting)
}

// attentionItems are the items of Needs attention about the endpoint.
func (h *webhookRedeliveriesHarness) attentionItems() []externalapi.AttentionItem {
	h.t.Helper()
	reader := h.env.ExternalWithToken(h.t, h.env.ScopedBearerFor(h.t, h.workspace, apitokens.ScopeAttentionRead))
	report, err := reader.AttentionGet(h.t.Context())
	require.NoError(h.t, err)
	return lo.Filter(report.Items, func(i externalapi.AttentionItem, _ int) bool {
		return !i.Object.Null && i.Object.Value.OneOf.AttentionWebhookEndpointObject.ID == h.id
	})
}

func TestExternalWebhookDeliveryThatWaitedADayNeedsAttention(t *testing.T) {
	for name, tc := range map[string]struct {
		endpointID int64
		kinds      []externalapi.AttentionKind
	}{
		"not within a day": {fixtures.WebhookRelayKeptWaitingID, []externalapi.AttentionKind{}},
		"after a day":      {fixtures.WebhookRelayKeptLateID, []externalapi.AttentionKind{externalapi.AttentionKindWebhookDeliveriesLate}},
		"of a disabled endpoint, which says that alone": {fixtures.WebhookRelayKeptDisabledID, []externalapi.AttentionKind{externalapi.AttentionKindWebhookDisabled}},
		"not once it was sent":                          {fixtures.WebhookRelayKeptSentID, []externalapi.AttentionKind{}},
	} {
		t.Run(name, func(t *testing.T) {
			h := keptHarness(t, tc.endpointID)

			items := h.attentionItems()

			kinds := lo.Map(items, func(i externalapi.AttentionItem, _ int) externalapi.AttentionKind { return i.Kind })
			assert.Equal(t, tc.kinds, kinds)
		})
	}
}

func TestExternalWebhookLateDeliveriesAreANoticeWithASince(t *testing.T) {
	h := keptHarness(t, fixtures.WebhookRelayKeptLateID)

	items := h.attentionItems()

	require.Equal(t, []externalapi.AttentionKind{externalapi.AttentionKindWebhookDeliveriesLate},
		lo.Map(items, func(i externalapi.AttentionItem, _ int) externalapi.AttentionKind { return i.Kind }))
	assert.Equal(t, externalapi.AttentionSeverityNotice, items[0].Severity)
	assert.False(t, items[0].Since.Null)
}

func TestExternalWebhookDeliveriesThatOnlyFailAndAreRetriedNeedNoAttention(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.status.Store(http.StatusServiceUnavailable)
	h.publish("failing@example.com")
	h.work()
	h.clock.Advance(25 * time.Hour)

	items := h.attentionItems()

	assert.Empty(t, items)
	waiting := h.waitingDeliveries()
	assert.Zero(t, waiting)
}
