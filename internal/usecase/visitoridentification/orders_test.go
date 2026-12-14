package visitoridentification_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
)

// A purchase made as a guest belongs to the person once they are known (#2473): the Identify that
// binds the Visitor gives its Orders of no Contact to the Contact, in the transaction that stitches
// its Events, and leaves their amounts and their credit as they were. The Workspace GuestOrders
// holds a guest Visitor whose Order Completed recorded an Order of no Contact, and Ava's laptop,
// which sent the Order Completed of hers.

func TestIdentifyGivesTheVisitorsGuestOrderToTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, env.DB.Scoped(fixtures.GuestOrdersID), visitoridentification.Input{
		VisitorID: fixtures.VisitorGuestOrdersGuestVisitorID, Email: new("guest@example.com"),
	})
	require.NoError(t, err)

	buyer, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.GuestOrdersID), contact.Email("guest@example.com")).Only(ctx)
	require.NoError(t, err)
	guest, err := env.Unscoped.Order.Get(ctx, fixtures.OrderGuestOrdersGuestID)
	require.NoError(t, err)
	movement, err := env.Unscoped.OrderMovement.Get(ctx, fixtures.OrderMovementGuestOrdersGuestID)
	require.NoError(t, err)
	assert.Equal(t, buyer.ID, lo.FromPtr(guest.ContactID), "the guest's Order is the Contact's")
	assert.EqualValues(t, 2500, movement.Amount, "the revenue of the Order is unchanged")
	assert.Nil(t, guest.BroadcastID, "the move credits nothing")
	assert.Nil(t, guest.AutomationID)
	assert.Nil(t, guest.CreditedMessageID)
}

// A proven Identify moves Ava's laptop to Bob and stitches nothing of Ava's: her Order, which the
// laptop sent while it was hers, stays hers.
func TestAProvenIdentifyLeavesTheOrderOfTheVisitorsFormerContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": fixtures.ContactGuestOrdersBobEmail, "exp": time.Now().Add(time.Minute).Unix(),
	}).SignedString([]byte(fixtures.IdentitySecretGuestOrdersSecret))
	require.NoError(t, err)

	err = testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, env.DB.Scoped(fixtures.GuestOrdersID), visitoridentification.Input{
		VisitorID: fixtures.VisitorGuestOrdersAvaLaptopVisitorID, IdentityToken: token,
	})
	require.NoError(t, err)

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
	ctx := t.Context()

	err := testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, env.DB.Scoped(fixtures.GuestOrdersID), visitoridentification.Input{
		VisitorID: fixtures.VisitorGuestOrdersAvaLaptopVisitorID, Email: new("claimant@example.com"),
	})
	require.NoError(t, err)

	avas, err := env.Unscoped.Order.Get(ctx, fixtures.OrderGuestOrdersAvaID)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.ContactGuestOrdersAvaID, lo.FromPtr(avas.ContactID))
}

// Another device that repeats the guest's Order Completed records no Event of it, as a repeat of
// an accepted order fact is not published: its Identify finds no Order of its own to take.
func TestAnotherVisitorRepeatingTheGuestsOrderIsNotGivenIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.GuestOrdersID)
	// test writes: the other device's repeat of the guest's Order Completed is the intake asserted to give it nothing to take
	err := testhelper.Module[*visitors.Module](env).Collect(ctx, acme, []visitors.CollectEventInput{{
		VisitorID: "vis-intruder", Action: orders.ActionCompleted,
		Properties: map[string]any{"order_id": "guest-order-1", "total": json.Number("25.00"), "currency": "USD"},
	}})
	require.NoError(t, err)

	err = testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, acme, visitoridentification.Input{
		VisitorID: "vis-intruder", Email: new("intruder@example.com"),
	})
	require.NoError(t, err)

	guest, err := env.Unscoped.Order.Get(ctx, fixtures.OrderGuestOrdersGuestID)
	require.NoError(t, err)
	assert.Nil(t, guest.ContactID, "the guest's Order stays of no Contact")
}
