package needsattentionreport_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Which deliveries are late is the webhookendpoints module's to test (Late).
func TestAWebhookDeliveryThatWaitedForADayIsANoticeAboutItsEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	initech := scoped.New(env.DB, fixtures.InitechID)
	keptAt := time.Now().UTC().Truncate(time.Second).Add(-25 * time.Hour)
	before := itemsOf(t, env, fixtures.InitechID)
	// test writes: a delivery that waits since then, as its dispatch keeps it
	require.NoError(t, webhookendpoints.NewSubscriptions(env.Bus, func() time.Time { return keptAt }).Keep(t.Context(), initech, events.WebhookDelivery{
		Name: systemevent.ContactCreated, ID: "evt-late", Body: func(context.Context) ([]byte, error) { return []byte("{}"), nil },
	}))

	items := itemsOf(t, env, fixtures.InitechID)

	assert.NotContains(t, kinds(before), needsattentionreport.KindWebhookDeliveriesLate)
	late, ok := itemAbout(items, needsattentionreport.KindWebhookDeliveriesLate, fixtures.WebhookInitechID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityNotice, late.Severity)
	assert.Equal(t, &needsattentionreport.Subject{Type: needsattentionreport.ObjectWebhookEndpoint, ID: fixtures.WebhookInitechID, Name: fixtures.WebhookInitechURL}, late.Subject)
	require.NotNil(t, late.Since)
	assert.WithinDuration(t, keptAt, *late.Since, 0)
}
