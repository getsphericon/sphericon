package webhookendpoints_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// keptFor keeps in Initech the delivery of an event that names the Contact, and returns the
// endpoints it is kept for.
func keptFor(t *testing.T, env *testhelper.TestEnv, name string, contactID int64) []int64 {
	t.Helper()
	// test writes: the keeping of a delivery is the operation under test
	endpoints, err := webhookendpoints.NewSubscriptions(time.Now).Keep(t.Context(), env.DB.Scoped(fixtures.InitechID), events.WebhookDelivery{
		Name: name, ID: "evt-contact", ContactID: contactID,
		Body: func(context.Context) ([]byte, error) { return []byte("{}"), nil },
	})
	require.NoError(t, err)
	return lo.Map(endpoints, func(e *ent.WebhookEndpoint, _ int) int64 { return e.ID })
}

// Nothing about an erased Contact is kept, so nothing about it is sent (ADR 0021). A Contact of
// another Workspace is as gone as an erased one.
func TestADeliveryIsKeptOnlyWhileItsContactExists(t *testing.T) {
	env := testhelper.Setup(t)

	erased := keptFor(t, env, systemevent.ContactCreated, 999999)
	foreign := keptFor(t, env, systemevent.ContactCreated, fixtures.ContactAliceID)
	nothingKept, err := env.DB.Scoped(fixtures.InitechID).WebhookDelivery().Query().Where(webhookdelivery.DeliveryID("evt-contact")).All(t.Context())
	require.NoError(t, err)
	existing := keptFor(t, env, systemevent.ContactCreated, fixtures.ContactErasableID)

	assert.Empty(t, erased, "an erased Contact")
	assert.Empty(t, foreign, "a Contact of another Workspace")
	assert.Empty(t, nothingKept)
	assert.Equal(t, []int64{fixtures.WebhookInitechID}, existing)
}

// Most events reach no endpoint, and those cost no read of their Contact.
func TestAnEventNoEndpointReceivesReadsNoContact(t *testing.T) {
	env := testhelper.Setup(t)
	reads := 0
	env.Unscoped.Contact.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			reads++
			return next.Query(ctx, q)
		})
	}))

	// test writes: the keeping of a delivery is the operation under test: no endpoint receives this one
	endpoints, err := webhookendpoints.NewSubscriptions(time.Now).Keep(t.Context(), env.DB.Scoped(fixtures.AcmeID), events.WebhookDelivery{
		Name: "segment.created", ID: "evt-unwanted", ContactID: fixtures.ContactAliceID,
	})

	require.NoError(t, err)
	assert.Empty(t, endpoints)
	assert.Zero(t, reads)
}
