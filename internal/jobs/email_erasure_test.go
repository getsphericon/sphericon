package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An email delivery notice is stored under the provider's event id and the address it names
// (callbackinterpretation), so the Erasure that keeps the notice as an anonymous count clears its
// source id as well: no Event outlives the Contact with the address in it (ADR 0021).
func TestErasingAContactLeavesItsAddressInNoSourceIdOfItsDeliveryNotices(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	address := fixtures.ContactBobEmail
	require.NoError(t, env.Bus.Publish(ctx, &sendingevents.MessageDelivery{
		Action: systemevent.EmailBounced, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactBobID,
		Email: address, Provider: "ses", BounceKind: systemevent.BounceKindHard, DedupID: "sns-erasure/" + address,
	}))
	bounce := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactBobID), event.Action(systemevent.EmailBounced)).OnlyIDX(ctx)

	eraseContact(t, env, fixtures.ContactBobID)

	kept := env.Unscoped.Event.GetX(ctx, bounce)
	assert.Nil(t, kept.ContactID, "the bounce outlives the Contact as an anonymous count")
	assert.Nil(t, kept.SourceID, "its source id, which names the address, is gone")
	naming := env.Unscoped.Event.Query().Where(event.SourceIDContains(address)).IDsX(ctx)
	assert.Empty(t, naming, "no Event's source id names the address")
}
