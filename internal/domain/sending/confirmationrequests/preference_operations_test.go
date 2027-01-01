package confirmationrequests_test

import (
	"net/url"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestPreferenceConfirmationRequestIsOnlyForAnUnprovenDestinationThatLeftEverything(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.SqConfirmerID)
	requests := testhelper.Module[*confirmationrequests.Module](env)
	target := linktarget.Unsubscribe{WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: fixtures.ContactSqConfirmerLeftEmail}
	proof := env.PreferenceProof(t, scope, linktarget.Preference{WorkspaceID: target.WorkspaceID, Channel: target.Channel, Destination: target.Destination})
	require.NoError(t, requests.AskFromPreference(ctx, scope, confirmationrequests.PreferenceInput{Target: target, Proof: proof}))
	other := target
	other.Destination = fixtures.ContactSqConfirmerAliceEmail
	require.NoError(t, requests.AskFromPreference(ctx, scope, confirmationrequests.PreferenceInput{Target: other}))

	// test writes: the older Preference link requests the only confirmation in the outbox.
	require.NoError(t, requests.AskFromPreference(ctx, scope, confirmationrequests.PreferenceInput{Target: target}))
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Equal(t, []string{fixtures.ContactSqConfirmerLeftEmail}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

func TestARequestFromALinkPassesTheSpentInstanceCapUpToTheWorkspaceCap(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.SqConfirmerID)
	requests := testhelper.Module[*confirmationrequests.Module](env)
	link := linktarget.Confirmation{
		WorkspaceID: fixtures.SqConfirmerID, Destination: fixtures.ContactSqConfirmerCappedEmail, ContactID: fixtures.ContactSqConfirmerCappedID,
	}

	for range 4 {
		// test writes: the fourth request is one past the Workspace's cap.
		status, err := requests.AskByPerson(ctx, scope, link)
		require.NoError(t, err)
		assert.Equal(t, confirmationrequests.Accepted, status)
	}

	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	const to = fixtures.ContactSqConfirmerCappedEmail
	assert.Equal(t, []string{to, to, to}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

func TestAMembersRequestIsRefusedByTheSpentInstanceCap(t *testing.T) {
	env := testhelper.Setup(t)
	scope := scoped.New(env.DB, fixtures.SqConfirmerID)
	requests := testhelper.Module[*confirmationrequests.Module](env)

	// test writes: the request the spent cap refuses.
	_, err := requests.AskByWorkspace(t.Context(), scope, fixtures.ContactSqConfirmerCappedID)

	var wait *ratelimit.WaitError
	require.ErrorAs(t, err, &wait)
	assert.Equal(t, 10, wait.Limit)
}

// A Preference page link the external API made is the API's request (ADR 0315).
func TestARequestFromAnAPIMadeLinkIsRefusedByTheSpentInstanceCap(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.SqConfirmerID)
	const address = fixtures.ContactSqConfirmerCappedLeftEmail
	made, err := testhelper.Module[*outboundmessages.Module](env).NarrowingLink(ctx, scope, address)
	require.NoError(t, err)
	madeURL, err := url.Parse(made.URL)
	require.NoError(t, err)
	link, err := env.Tracker.ReadPreference(path.Base(madeURL.Path))
	require.NoError(t, err)
	target := linktarget.Unsubscribe{WorkspaceID: fixtures.SqConfirmerID, Channel: channels.Email, Destination: address}

	// test writes: the two requests of the API-made link that the spent cap refuses.
	require.NoError(t, testhelper.Module[*confirmationrequests.Module](env).AskFromPreference(ctx, scope, confirmationrequests.PreferenceInput{Link: link, Target: target}))
	require.NoError(t, testhelper.Module[*preferencerequests.Module](env).AskFromLink(ctx, scope,
		preferencerequests.LinkInput{Link: link, Target: target}, destinationproof.Proof{}))

	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{}, preferencerequests.SendArgs{})
	assert.Empty(t, env.CustomerMail.Messages())
}
