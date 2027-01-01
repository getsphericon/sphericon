package contacterasure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// The Initech store (ConnectionInitechStore) is paused and holds unsettled deliveries: two of
// ContactErasable (one waiting, one failed), one of an address no Contact holds, and one of
// ContactBystander (ADR 0337).

const addressOnlyCustomer = "gone@initech.test"

// storeDelivery reads a delivery of the Initech store, with the order it keeps.
func storeDelivery(t *testing.T, env *testhelper.TestEnv, id int64) (*ent.BusinessEventDelivery, *integrationv1.Order) {
	t.Helper()
	row, err := scoped.New(env.DB, fixtures.InitechID).BusinessEventDelivery().Get(t.Context(), id)
	require.NoError(t, err)
	var kept integrationv1.BusinessEvents
	require.NoError(t, proto.Unmarshal(row.NormalizedDelivery, &kept))
	for _, op := range kept.GetOperations() {
		if op.GetOrder() != nil {
			return row, op.GetOrder()
		}
	}
	t.Fatal("delivery has no order")
	return nil, nil
}

// customerless is the order of an Initech store delivery as an Erasure leaves it: its id, amount and
// one line, and no customer.
func customerless(externalID, total string) *integrationv1.Order {
	return &integrationv1.Order{
		ExternalId: externalID, OccurredAt: "2026-12-01T10:00:00Z", UpdatedAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: total,
		Lines: []*integrationv1.OrderLine{{ProductId: "fixture-product", Name: "Stapler", Sku: "STP-1", Quantity: "1", UnitPrice: total}},
	}
}

// An Erasure of a Contact removes its customer from every delivery that waits or has failed, and
// leaves each with its order lines, amounts and order id, in the state it was in; a delivery of
// another customer keeps its own.
func TestAnErasureRemovesTheCustomerFromTheContactsUnsettledStoreOrders(t *testing.T) {
	env := testhelper.Setup(t)

	eraseErasable(t, env)

	waiting, waitingOrder := storeDelivery(t, env, fixtures.BusinessEventDeliveryErasableWaitingID)
	failed, failedOrder := storeDelivery(t, env, fixtures.BusinessEventDeliveryErasableFailedID)
	bystander, bystanderOrder := storeDelivery(t, env, fixtures.BusinessEventDeliveryBystanderWaitingID)
	waitingKept := proto.Equal(customerless("fixture-initech-order-waiting", "19.00"), waitingOrder)
	failedKept := proto.Equal(customerless("fixture-initech-order-failed", "7.00"), failedOrder)
	assert.Equal(t, businesseventprocessing.Pending, waiting.ProcessingState)
	assert.Nil(t, waiting.PersonDigests)
	assert.True(t, waitingKept, "the waiting order keeps all but its customer: %v", waitingOrder)
	assert.Equal(t, businesseventprocessing.Failed, failed.ProcessingState)
	assert.Nil(t, failed.PersonDigests)
	assert.True(t, failedKept, "the failed order keeps all but its customer: %v", failedOrder)
	assert.Equal(t, businesseventprocessing.Pending, bystander.ProcessingState)
	assert.NotNil(t, bystander.PersonDigests)
	assert.Equal(t, fixtures.ContactBystanderEmail, bystanderOrder.GetEmail())
}

// A Privacy request of an address no Contact holds finds the address by its unsettled delivery alone,
// and removes the customer from it as an Erasure of a Contact does.
func TestAPrivacyRequestOfAnAddressNoContactHoldsRemovesItFromItsUnsettledStoreOrders(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{Address: new(addressOnlyCustomer)})

	require.NoError(t, err)
	delivery, kept := storeDelivery(t, env, fixtures.BusinessEventDeliveryAddressOnlyWaitingID)
	customerGone := proto.Equal(customerless("fixture-initech-order-address", "12.00"), kept)
	assert.Equal(t, businesseventprocessing.Pending, delivery.ProcessingState)
	assert.Nil(t, delivery.PersonDigests)
	assert.True(t, customerGone, "the order keeps all but its customer: %v", kept)
}

// A delivery an Erasure changed, applied once its store resumes, makes an Order of no known Contact
// and creates no Contact; settled, it keeps no customer digest.
func TestAStoreOrderAppliedAfterAnErasureHasNoKnownContact(t *testing.T) {
	env := testhelper.Setup(t)
	scope := scoped.New(env.DB, fixtures.InitechID)
	eraseErasable(t, env)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	// test writes: resuming the store queues the waiting delivery, whose Order is what the test checks.
	_, err := owner.SiteConnectionsResume(t.Context(), siteapi.SiteConnectionsResumeParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.InitechID),
		ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionInitechStoreID),
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})

	applied, err := scope.BusinessEventDelivery().Get(t.Context(), fixtures.BusinessEventDeliveryErasableWaitingID)
	require.NoError(t, err)
	assert.Equal(t, businesseventprocessing.Applied, applied.ProcessingState)
	assert.Nil(t, applied.PersonDigests)
	assert.Nil(t, applied.NormalizedDelivery)
	recorded, err := scope.Order().Query().Where(order.OrderID("fixture-initech-order-waiting")).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, recorded.ContactID)
	recreated, err := scope.Contact().Query().Where(contact.Email(fixtures.ContactErasableEmail)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, recreated)
}

// The Privacy request lookup counts the unsettled deliveries of the address, and none once an Erasure
// removed its customer from them.
func TestTheLookupCountsTheUnsettledStoreOrdersOfTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	erasure := testhelper.Module[*contacterasure.UseCase](env)
	initech := scoped.New(env.DB, fixtures.InitechID)

	held, err := erasure.Lookup(t.Context(), initech, fixtures.ContactErasableEmail)
	require.NoError(t, err)
	addressOnly, err := erasure.Lookup(t.Context(), initech, addressOnlyCustomer)
	require.NoError(t, err)
	eraseErasable(t, env)
	erased, err := erasure.Lookup(t.Context(), initech, fixtures.ContactErasableEmail)
	require.NoError(t, err)

	assert.Equal(t, 2, held.UnsettledDeliveries)
	assert.Equal(t, 1, addressOnly.UnsettledDeliveries)
	assert.False(t, addressOnly.ContactHeld)
	assert.Equal(t, 0, erased.UnsettledDeliveries)
}
