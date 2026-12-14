package collect_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func orderCompleted(total string) collectapi.CollectEventInput {
	return collectapi.CollectEventInput{
		VisitorId: "v-1",
		Action:    "Order Completed",
		Properties: collectapi.NewOptNilJsonObject(collectapi.JsonObject{
			"order_id": jx.Raw(`"T-1"`), "total": jx.Raw(total), "currency": jx.Raw(`"USD"`),
		}),
	}
}

func TestTheTrackerRefusesAnOrderAmountWithTooManyPlaces(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{orderCompleted("9.999")},
	})

	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "total has more than 2 decimal places")
	collected := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, collected)
}

func TestTheTrackerTakesAValidOrder(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{orderCompleted("9.99")},
	})

	require.NoError(t, err)
	completed := env.QueuedOne(t, events.NameCollected, map[string]any{"action": "Order Completed"})
	assert.Equal(t, "v-1", completed.Data["visitorId"])
}

func TestTheTrackerRefusesAnOrderCompletedWithoutACurrency(t *testing.T) {
	env := testhelper.Setup(t)
	in := orderCompleted("9.99")
	delete(in.Properties.Value, "currency")

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{in},
	})

	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "currency is required")
	collected := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, collected)
}

func TestTheTrackerRefusesAnUnknownCurrencyCode(t *testing.T) {
	env := testhelper.Setup(t)
	in := orderCompleted("9.99")
	in.Properties.Value["currency"] = jx.Raw(`"QQQ"`)

	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{in},
	})

	refused := testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), `currency "QQQ" is not a known ISO 4217 code`)
	collected := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, collected)
}

// A purchase made as a guest belongs to the person once they are known (#2473): the Identify that
// binds the Visitor gives its Orders of no Contact to the Contact, in the transaction that stitches
// its Events, and leaves their amounts and their credit as they were.

// guestOrder is the Order Completed of orderID the Visitor sends through the tracker.
func guestOrder(visitorID, orderID string) collectapi.CollectEventInput {
	in := orderCompleted("25.00")
	in.VisitorId = visitorID
	in.Properties.Value["order_id"] = jx.Raw(`"` + orderID + `"`)
	return in
}

// sendOrder collects the Order Completed of orderID from the Visitor.
func sendOrder(t *testing.T, env *testhelper.TestEnv, visitorID, orderID string) {
	t.Helper()
	err := env.CollectAcme(t).CollectEventsCreate(t.Context(), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{guestOrder(visitorID, orderID)},
	})
	require.NoError(t, err)
}

// acmeOrder is Acme's Order of orderID.
func acmeOrder(t *testing.T, env *testhelper.TestEnv, orderID string) *ent.Order {
	t.Helper()
	return env.Unscoped.Order.Query().Where(order.WorkspaceID(fixtures.AcmeID), order.OrderID(orderID)).OnlyX(t.Context())
}

// amounts are the amounts of the Order's Movements.
func amounts(t *testing.T, env *testhelper.TestEnv, o *ent.Order) []int64 {
	t.Helper()
	movements := env.Unscoped.OrderMovement.Query().Where(ordermovement.OrderID(o.ID)).AllX(t.Context())
	return lo.Map(movements, func(m *ent.OrderMovement, _ int) int64 { return m.Amount })
}

func TestAnIdentifyGivesTheVisitorsGuestOrderToTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the guest's Order Completed and its orders job record the Order the Identify is asserted to move
	sendOrder(t, env, "guest-1", "G-1")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	guest := acmeOrder(t, env, "G-1")

	// test writes: the Identify of the guest is the operation whose move of the Order is asserted
	env.IdentifyVisitor(t, "guest-1", "guest@example.com")

	buyer := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email("guest@example.com")).OnlyX(t.Context())
	known := acmeOrder(t, env, "G-1")
	revenue := amounts(t, env, known)
	assert.Nil(t, guest.ContactID, "a guest's Order has no Contact")
	assert.Equal(t, buyer.ID, lo.FromPtr(known.ContactID))
	assert.Equal(t, []int64{2500}, revenue, "the revenue of the Order is unchanged")
	assert.Nil(t, known.BroadcastID, "the move credits nothing")
	assert.Nil(t, known.AutomationID)
	assert.Nil(t, known.CreditedMessageID)
}

// The orders job may work the guest's Order Completed after the Identify, which found no Order to
// move: the Order is then recorded for the Contact the Event was stitched onto, still uncredited.
func TestAGuestOrderRecordedAfterTheIdentifyIsTheContacts(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the guest's Order Completed is the Event whose recording after the Identify is asserted
	sendOrder(t, env, "guest-2", "G-2")
	// test writes: the Identify of the guest is the step after which the Order's recording is asserted
	env.IdentifyVisitor(t, "guest-2", "late@example.com")

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	buyer := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email("late@example.com")).OnlyX(t.Context())
	known := acmeOrder(t, env, "G-2")
	revenue := amounts(t, env, known)
	assert.Equal(t, buyer.ID, lo.FromPtr(known.ContactID))
	assert.Equal(t, []int64{2500}, revenue)
	assert.Nil(t, known.CreditedMessageID, "an Order sent with no Contact takes no credit")
}

// A proven Identify moves Liam's Visitor to Bob, and stitches nothing of Liam's: Liam's Order,
// which the Visitor sent while it was his, stays his.
func TestAProvenIdentifyLeavesTheOrderOfTheVisitorsFormerContact(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: Liam's Order Completed records the Order the Identify is asserted to leave
	sendOrder(t, env, fixtures.VisitorLiamVisitorID, "L-1")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	token := signed(t, fixtures.IdentitySecretAcmeSecret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()})

	err := identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorId:     fixtures.VisitorLiamVisitorID,
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token)),
	})

	require.NoError(t, err)
	bound := visitorContact(t, env, fixtures.VisitorLiamVisitorID)
	liams := acmeOrder(t, env, "L-1")
	require.EqualValues(t, fixtures.ContactBobID, bound)
	assert.EqualValues(t, fixtures.ContactLiamID, lo.FromPtr(liams.ContactID))
}

// A claim leaves a Visitor of another Contact where it is, and its Orders too.
func TestAClaimOfAnotherContactsVisitorMovesNoOrder(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: Liam's Order Completed records the Order the claim is asserted to leave
	sendOrder(t, env, fixtures.VisitorLiamVisitorID, "L-2")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	// test writes: the claim of Liam's Visitor is the operation asserted to move no Order
	env.IdentifyVisitor(t, fixtures.VisitorLiamVisitorID, "claimant@example.com")

	liams := acmeOrder(t, env, "L-2")
	assert.EqualValues(t, fixtures.ContactLiamID, lo.FromPtr(liams.ContactID))
}
