package preferencerequests_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestPreferenceRequestFromLinkChecksProofAndDeliverability(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.SqConfirmerID)
	requests := testhelper.Module[*preferencerequests.Module](env)
	target := linktarget.Unsubscribe{WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerLeftEmail}
	link := preferencerequests.LinkInput{Target: target}

	available, err := requests.AvailabilityFromLink(ctx, scope, link)
	require.NoError(t, err)
	assert.Equal(t, preferencerequests.Available, available)
	proof := env.PreferenceProof(t, scope, linktarget.Preference{WorkspaceID: target.WorkspaceID, Channel: target.Channel, Destination: target.Destination})
	require.NoError(t, requests.AskFromLink(ctx, scope, link, proof))

	blocked := preferencerequests.LinkInput{Target: linktarget.Unsubscribe{
		WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerBouncedEmail,
	}}
	available, err = requests.AvailabilityFromLink(ctx, scope, blocked)
	require.NoError(t, err)
	assert.Equal(t, preferencerequests.CannotDeliver, available)
	require.NoError(t, requests.AskFromLink(ctx, scope, blocked, destinationproof.Proof{}))

	// test writes: this request queues the only fresh link the test expects to send.
	require.NoError(t, requests.AskFromLink(ctx, scope, link, destinationproof.Proof{}))
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	assert.Equal(t, []string{fixtures.ContactSqConfirmerLeftEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}
