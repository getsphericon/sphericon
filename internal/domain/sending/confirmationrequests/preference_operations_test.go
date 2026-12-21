package confirmationrequests_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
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
