package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// heldMod is an Outbound module whose send gate reads Staff holds on the test clock, as the
// running application's does.
func heldMod(env *testhelper.TestEnv, clock *testhelper.Clock, resolver outboundmessages.Senders) *outboundmessages.Module {
	return outboundmessages.New(
		outboundmessages.NewRouting(resolver, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](env), time.Now),
		outboundmessages.NewWorkspacePolicy(holds.New(env.Unscoped, env.Bus, testhelper.Module[*organizations.Module](env), func() bool { return true }, clock.Now), testhelper.Module[*workspaces.Module](env), false, false),
	)
}

// holdWindow is a moment inside the window of the fixture Staff holds, when Acme and Dispatch are frozen.
func holdWindow(env *testhelper.TestEnv) time.Time {
	return env.FixturesNow().Add(-testhelper.StaffHoldWindowAgo)
}

// A hold mid-Broadcast pauses it with its remaining recipients still pending, nobody is
// failed or consumed, and it resumes by itself once the hold lapses.
func TestAnStaffHoldMidBroadcastPausesRecipientsAndResumesOnItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	clock := testhelper.NewClock(time.Now())
	fs := newMailbox()
	mod := heldMod(env, clock, resolvingTo(fs.sender))

	ids := []int64{
		env.RecipientOf(ctx, fixtures.BroadcastDispatchACID, fixtures.ContactDispatchAliceID),
		env.RecipientOf(ctx, fixtures.BroadcastDispatchACID, fixtures.ContactDispatchCarolID),
	}
	require.NoError(t, deliverRecipient(ctx, env, mod, ids[0]))

	clock.Set(holdWindow(env)) // inside the window of the fixture Staff holds: Acme is frozen
	err := deliverRecipient(ctx, env, mod, ids[1])
	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.StaffHold, held.Reason)
	pending := stillPending(ctx, env.Unscoped, ids[1])
	assert.True(t, pending, "the recipient is neither failed nor consumed")
	sentBeforeTheHold := fs.recipients()
	assert.Equal(t, []string{fixtures.ContactDispatchAliceEmail}, sentBeforeTheHold)

	clock.Set(env.FixturesNow()) // the fixture holds have lapsed
	retryErr := deliverRecipient(ctx, env, mod, ids[1])
	require.NoError(t, retryErr, "the retry goes through with no one clearing anything")
	pending = stillPending(ctx, env.Unscoped, ids[1])
	assert.False(t, pending)
	sent := fs.recipients()
	assert.Equal(t, []string{fixtures.ContactDispatchAliceEmail, fixtures.ContactDispatchCarolEmail}, sent)
}
