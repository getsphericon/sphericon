package visitors_test

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A purchase made as a guest belongs to the person once they are known (#2473): the bind of an Event
// source's Visitor gives its Orders of no Contact to the Contact, in the transaction that stitches its
// Events, and leaves their amounts and their credit as they were. The Workspace GuestOrders holds a
// guest Visitor whose Order Completed recorded an Order of no Contact, and Ava's laptop, which sent the
// Order Completed of hers.

// bind binds a Visitor of GuestOrders to Bob, as an Identify that names him does.
func bind(t *testing.T, env *testhelper.TestEnv, visitor visitors.Ref, claimed bool) {
	t.Helper()
	err := env.Bus.WithinScopedTx(t.Context(), env.DB.Scoped(fixtures.GuestOrdersID), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the bind is the operation under test: each caller asserts whose the Orders are after it
		_, err := testhelper.Module[*visitors.Module](env).BindIn(t.Context(), ts, visitors.BindInput{
			Visitor: visitor, ContactID: fixtures.ContactGuestOrdersBobID, Claimed: claimed,
		})
		return err
	})
	require.NoError(t, err)
}

func forwarded(visitorID string) visitors.Ref {
	return visitors.Ref{EventSourceID: new(int64(fixtures.EventSourceGuestOrdersSegmentID)), VisitorID: visitorID}
}

func TestABindGivesTheVisitorsGuestOrderToTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	bind(t, env, forwarded(fixtures.VisitorGuestOrdersGuestVisitorID), true)

	guest, err := env.Unscoped.Order.Get(ctx, fixtures.OrderGuestOrdersGuestID)
	require.NoError(t, err)
	movement, err := env.Unscoped.OrderMovement.Get(ctx, fixtures.OrderMovementGuestOrdersGuestID)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.ContactGuestOrdersBobID, lo.FromPtr(guest.ContactID), "the guest's Order is the Contact's")
	assert.EqualValues(t, 2500, movement.Amount, "the revenue of the Order is unchanged")
	assert.Nil(t, guest.BroadcastID, "the move credits nothing")
	assert.Nil(t, guest.AutomationID)
	assert.Nil(t, guest.CreditedMessageID)
}

// A proven bind moves Ava's laptop to Bob and stitches nothing of Ava's: her Order, which the laptop
// sent while it was hers, stays hers.
func TestAProvenBindLeavesTheOrderOfTheVisitorsFormerContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	bind(t, env, forwarded(fixtures.VisitorGuestOrdersAvaLaptopVisitorID), false)

	laptop, err := env.Unscoped.Visitor.Get(ctx, fixtures.VisitorGuestOrdersAvaLaptopID)
	require.NoError(t, err)
	avas, err := env.Unscoped.Order.Get(ctx, fixtures.OrderGuestOrdersAvaID)
	require.NoError(t, err)
	require.EqualValues(t, fixtures.ContactGuestOrdersBobID, lo.FromPtr(laptop.ContactID), "the laptop is Bob's")
	assert.EqualValues(t, fixtures.ContactGuestOrdersAvaID, lo.FromPtr(avas.ContactID))
}

// A claim leaves a Visitor of another Contact where it is (ADR 0171), and its Orders too.
func TestAClaimOfAnotherContactsVisitorMovesNoOrder(t *testing.T) {
	env := testhelper.Setup(t)

	bind(t, env, forwarded(fixtures.VisitorGuestOrdersAvaLaptopVisitorID), true)

	avas, err := env.Unscoped.Order.Get(t.Context(), fixtures.OrderGuestOrdersAvaID)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.ContactGuestOrdersAvaID, lo.FromPtr(avas.ContactID))
}

// An order Event of the tracker reports no Order (ADR 0355), so its Visitor has none to be given,
// whatever order_id the Event names.
func TestABindOfATrackerVisitorGivesNoOrder(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	collect(t, env, fixtures.GuestOrdersID, visitors.CollectEventInput{
		VisitorID: "vis-browser", Action: orders.ActionCompleted, Properties: map[string]any{"order_id": "guest-order-1"},
	})

	bind(t, env, visitors.Ref{VisitorID: "vis-browser"}, true)

	guest, err := env.Unscoped.Order.Get(ctx, fixtures.OrderGuestOrdersGuestID)
	require.NoError(t, err)
	assert.Nil(t, guest.ContactID, "the guest's Order stays of no Contact")
}

// Another forwarded Visitor that repeats the guest's Order Completed is not the one that reported the
// Order, so an Identify of it is given nothing.
func TestAnotherForwardedVisitorRepeatingTheGuestsOrderIsNotGivenIt(t *testing.T) {
	env := testhelper.Setup(t)
	scope := env.DB.Scoped(fixtures.GuestOrdersID)
	input, err := scope.EventSourceInput().Get(t.Context(), fixtures.EventSourceInputGuestOrdersSegmentID)
	require.NoError(t, err)
	// test writes: the repeat of the guest's order from another Visitor is the one asserted to give nothing
	err = testhelper.Module[*eventrecording.Module](env).RecordAnonymous(t.Context(), scope,
		eventrecording.SourceDelivery{Input: input, Platform: "segment", Admit: func(context.Context, *ent.Scoped) error { return nil }},
		eventrecording.AnonymousInput{
			VisitorID: "vis-repeater", Action: orders.ActionCompleted, ClientEventID: "repeat-1",
			Properties: map[string]any{"order_id": "guest-order-1", "total": "25.00", "currency": "USD"},
		})
	require.NoError(t, err)

	bind(t, env, forwarded("vis-repeater"), true)

	guest, err := env.Unscoped.Order.Get(t.Context(), fixtures.OrderGuestOrdersGuestID)
	require.NoError(t, err)
	assert.Nil(t, guest.ContactID)
}
