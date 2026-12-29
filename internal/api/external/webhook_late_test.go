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
func (h *webhookRedeliveriesHarness) waitingDeliveries() externalapi.OptInt32 {
	h.t.Helper()
	hook, err := h.manager.WebhooksGet(h.t.Context(), externalapi.WebhooksGetParams{WebhookID: h.id})
	require.NoError(h.t, err)
	return hook.Response.WaitingDeliveries
}

// attentionItems are the items of Needs attention about the endpoint.
func (h *webhookRedeliveriesHarness) attentionItems() []externalapi.AttentionItem {
	h.t.Helper()
	report, err := h.env.ExternalScoped(h.t, apitokens.ScopeAttentionRead).AttentionGet(h.t.Context())
	require.NoError(h.t, err)
	return lo.Filter(report.Items, func(i externalapi.AttentionItem, _ int) bool {
		return !i.Object.Null && i.Object.Value.OneOf.AttentionWebhookEndpointObject.ID == h.id
	})
}

// attentionKinds are the kinds of those items.
func (h *webhookRedeliveriesHarness) attentionKinds() []externalapi.AttentionKind {
	h.t.Helper()
	return lo.Map(h.attentionItems(), func(i externalapi.AttentionItem, _ int) externalapi.AttentionKind { return i.Kind })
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
	listed, err := h.manager.WebhooksList(t.Context(), externalapi.WebhooksListParams{})
	require.NoError(t, err)
	onSite, err := h.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWebhooksGet(t.Context(), siteapi.SiteWebhooksGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: siteapi.EntityID(h.id),
	})
	require.NoError(t, err)

	h.enable(true)
	h.work()

	sent := h.waitingDeliveries()
	assert.Equal(t, externalapi.NewOptInt32(0), none)
	assert.Equal(t, externalapi.NewOptInt32(2), queued)
	assert.Equal(t, externalapi.NewOptInt32(2), parked)
	assert.Equal(t, siteapi.NewOptInt32(2), onSite.WaitingDeliveries)
	inList := lo.Filter(listed.Items, func(e externalapi.WebhookResource, _ int) bool { return e.WaitingDeliveries.Set })
	assert.Empty(t, inList, "the list does not count")
	assert.Equal(t, externalapi.NewOptInt32(0), sent)
}

func TestExternalWebhookEndpointCountsWhatItsReceiverRefusedForNow(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.status.Store(http.StatusTooManyRequests)
	h.publish("refused@example.com")

	h.work()

	waiting := h.waitingDeliveries()
	assert.Equal(t, externalapi.NewOptInt32(1), waiting)
}

func TestExternalWebhookDeliveryThatWaitedADayNeedsAttention(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.publish("late@example.com")
	h.clock.Advance(23 * time.Hour)
	early := h.attentionKinds()

	h.clock.Advance(2 * time.Hour)
	late := h.attentionItems()
	h.enable(false)
	h.work()
	disabled := h.attentionKinds()
	h.enable(true)
	h.work()

	sent := h.attentionKinds()
	assert.Empty(t, early)
	require.Equal(t, []externalapi.AttentionKind{externalapi.AttentionKindWebhookDeliveriesLate},
		lo.Map(late, func(i externalapi.AttentionItem, _ int) externalapi.AttentionKind { return i.Kind }))
	assert.Equal(t, externalapi.AttentionSeverityNotice, late[0].Severity)
	assert.False(t, late[0].Since.Null)
	assert.Equal(t, []externalapi.AttentionKind{externalapi.AttentionKindWebhookDisabled}, disabled)
	assert.Empty(t, sent)
}

func TestExternalWebhookDeliveriesThatOnlyFailAndAreRetriedNeedNoAttention(t *testing.T) {
	h := newWebhookRedeliveriesHarness(t)
	h.status.Store(http.StatusServiceUnavailable)
	h.publish("failing@example.com")
	h.work()
	h.clock.Advance(25 * time.Hour)

	items := h.attentionKinds()

	waiting := h.waitingDeliveries()
	assert.Empty(t, items)
	assert.Equal(t, externalapi.NewOptInt32(0), waiting)
}
