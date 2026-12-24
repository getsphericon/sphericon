package confirmationrequests_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestPreferenceConfirmationRequestIsOnlyForAnUnprovenDestinationThatLeftEverything(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.SqConfirmerID)
	requests := testhelper.Module[*confirmationrequests.Module](env)
	target := linktarget.Unsubscribe{WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerLeftEmail}
	proof := env.PreferenceProof(t, scope, linktarget.Preference{WorkspaceID: target.WorkspaceID, Channel: target.Channel, Destination: target.Destination})
	require.NoError(t, requests.AskFromPreference(ctx, scope, target, proof))
	other := target
	other.Destination = fixtures.ContactSqConfirmerAliceEmail
	require.NoError(t, requests.AskFromPreference(ctx, scope, other, destinationproof.Proof{}))

	// test writes: the older Preference link requests the only confirmation in the outbox.
	require.NoError(t, requests.AskFromPreference(ctx, scope, target, destinationproof.Proof{}))
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Equal(t, []string{fixtures.ContactSqConfirmerLeftEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

// spendInstanceCap takes the ten confirmation emails the Instance allows address in a day, for
// Workspaces other than the one under test.
func spendInstanceCap(t *testing.T, env *testhelper.TestEnv, address emailaddress.Address) {
	t.Helper()
	budget := testhelper.Module[*throttle.Attempts](env)
	for _, workspaceID := range []int64{1, 1, 1, 2, 2, 2, 3, 3, 3, 4} {
		// test writes: other Workspaces spend the Instance-wide cap of the address under test.
		refusal, err := budget.TakeConfirmation(t.Context(), workspaceID, address)
		require.NoError(t, err)
		require.Zero(t, refusal)
	}
}

func TestARequestFromALinkPassesTheSpentInstanceCapUpToTheWorkspaceCap(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.SqConfirmerID)
	requests := testhelper.Module[*confirmationrequests.Module](env)
	spendInstanceCap(t, env, fixtures.ContactSqConfirmerAliceEmail)
	link := linktarget.Confirmation{
		WorkspaceID: fixtures.SqConfirmerID, Destination: fixtures.ContactSqConfirmerAliceEmail, ContactID: fixtures.ContactSqConfirmerAliceID,
	}

	for range 4 {
		// test writes: the fourth request is one past the Workspace's cap.
		status, err := requests.AskByPerson(ctx, scope, link)
		require.NoError(t, err)
		assert.Equal(t, confirmationrequests.Accepted, status)
	}

	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	const to = fixtures.ContactSqConfirmerAliceEmail
	assert.Equal(t, []string{to, to, to}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

func TestAMembersRequestIsRefusedByTheSpentInstanceCap(t *testing.T) {
	env := testhelper.Setup(t)
	scope := env.DB.Scoped(fixtures.SqConfirmerID)
	requests := testhelper.Module[*confirmationrequests.Module](env)
	spendInstanceCap(t, env, fixtures.ContactSqConfirmerAliceEmail)

	// test writes: the request the spent cap refuses.
	_, err := requests.AskByWorkspace(t.Context(), scope, fixtures.ContactSqConfirmerAliceID)

	var wait *ratelimit.WaitError
	require.ErrorAs(t, err, &wait)
	assert.Equal(t, throttle.ConfirmationsPerDestinationInstanceDay, wait.Limit)
}
