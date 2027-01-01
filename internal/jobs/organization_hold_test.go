package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// dispatchOrganizationID is the Organization of Dispatch, whose Broadcasts are sent, and of
// TrackConsentAutomation, whose Automation stands on its email (fixtures/organizations).
const dispatchOrganizationID = 903100

// transactionalTo sends a Transactional email of the Workspace, as the send API does.
func transactionalTo(ctx context.Context, env *testhelper.TestEnv, mod *outboundmessages.Module, workspaceID int64, key string) (outboundmessages.Result, error) {
	// Dispatch sends only from a domain it has verified; the others from their Integration's From.
	var from emailaddress.Address
	if workspaceID == fixtures.DispatchID {
		from = "hello@mail.dispatch.test"
	}
	// test writes: the Transactional send is one of the surfaces under test
	return mod.Send(ctx, scoped.New(env.DB, workspaceID), outboundmessages.Request{
		Key: key, Destination: "receipt@example.com",
		Ref: outboundmessages.TransactionalRef{}, Content: outboundmessages.EmailContent{Subject: "Receipt", Body: "<p>Received</p>", FromEmail: from},
	})
}

// A hold set once on an Organization stops all three send surfaces in every Workspace of it, and
// nothing that waited is lost: it goes out once the hold is cleared, and once it lapses.
func TestAnOrganizationHoldMakesEverySurfaceOfItsWorkspacesWait(t *testing.T) {
	lifts := map[string]func(t *testing.T, m *holds.Holds, clock *testhelper.Clock){
		"cleared": func(t *testing.T, m *holds.Holds, _ *testhelper.Clock) {
			t.Helper()
			// test writes: clearing the hold is the transition under test
			_, err := m.ClearOnOrganization(t.Context(), holds.ClearOnOrganizationInput{
				OrganizationID: dispatchOrganizationID, Hold: holds.ClearInput{Key: "review"},
			})
			require.NoError(t, err)
		},
		"lapsed": func(_ *testing.T, _ *holds.Holds, clock *testhelper.Clock) { clock.Advance(2 * time.Hour) },
	}
	for name, lift := range lifts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			clock := testhelper.NewClock(env.FixturesNow())
			fs := newMailbox()
			mod := heldMod(env, clock, resolvingTo(fs.sender))
			module := holds.New(env.Unscoped, env.Bus, testhelper.Module[*organizations.Module](env), func() bool { return true }, clock.Now)
			recipient := env.RecipientOf(ctx, fixtures.BroadcastDispatchACID, fixtures.ContactDispatchAliceID)
			standingOn(t, env, fixtures.AutomationTcSingleEmailID, fixtures.ContactTrackConsentTessID)
			stepper := stepperAt(env, mod, clock.Now)
			// test writes: an Edition sets the hold, and what waits under it is under test
			_, err := module.SetOnOrganization(ctx, holds.SetOnOrganizationInput{
				OrganizationID: dispatchOrganizationID, Actor: events.Actor{Kind: events.ActorStaff, ID: "1"},
				Hold: holds.SetInput{Key: "review", SetBy: "service-a", Hold: holds.Input{ReasonCode: "review", Message: "Paused", ExpiresAt: clock.Now().Add(time.Hour)}},
			})
			require.NoError(t, err)

			var held *broadcasts.HeldError
			require.ErrorAs(t, deliverRecipient(ctx, env, mod, recipient), &held)
			assert.Equal(t, holdreason.StaffHold, held.Reason)
			ran := env.RunNextStep(t, stepper)
			require.True(t, ran)
			for _, id := range []int64{fixtures.DispatchID, fixtures.TrackConsentAutomationID} {
				res, err := transactionalTo(ctx, env, mod, id, "held")
				require.NoError(t, err)
				assert.Equal(t, outboundmessages.Held, res.Outcome, "workspace %d", id)
				assert.Equal(t, holdreason.StaffHold, res.Hold)
			}
			elsewhere, err := transactionalTo(ctx, env, mod, fixtures.AcmeID, "elsewhere")
			require.NoError(t, err)
			assert.Equal(t, outboundmessages.Sent, elsewhere.Outcome, "a Workspace of another Organization sends")
			whileHeld := fs.recipients()
			assert.Equal(t, []string{"receipt@example.com"}, whileHeld, "nothing of the held Organization went out")

			lift(t, module, clock)

			require.NoError(t, deliverRecipient(ctx, env, mod, recipient))
			env.RunQueuedSteps(t, stepper)
			for _, id := range []int64{fixtures.DispatchID, fixtures.TrackConsentAutomationID} {
				res, err := transactionalTo(ctx, env, mod, id, "held")
				require.NoError(t, err)
				assert.Equal(t, outboundmessages.Sent, res.Outcome, "workspace %d: %s", id, res.Hold)
			}
			sent := fs.recipients()
			// The other Organization's email, the Broadcast's, the Automation's and one Transactional of each Workspace.
			assert.ElementsMatch(t, []string{
				"receipt@example.com", fixtures.ContactDispatchAliceEmail, fixtures.ContactTrackConsentTessEmail,
				"receipt@example.com", "receipt@example.com",
			}, sent)
		})
	}
}
