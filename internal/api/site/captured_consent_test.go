package site_test

import (
	"regexp"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// The links of a captured message work, and say that they were captured (ADR 0058): a return through
// one reaches the Test inbox's own Broadcast, and the Contact's consent says where it came from.
// Kanto sends through its Test inbox.
func TestAReturnThroughACapturedMessageReachesTheTestInboxAlone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	kenji := env.SiteActor(t, fixtures.KantoOwnerEmail)
	anon := env.SiteAnonymous(t)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.KantoID)
	// test writes: the opt-out of everything is what the captured return below meets
	err := kenji.SiteContactOptOutsCreate(ctx, optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Everything()),
		optOutParams(fixtures.KantoID, fixtures.ContactKantoReaderID))
	require.NoError(t, err)

	// test writes: the person's request for a new link is mailed through the Test inbox
	_, err = anon.SitePublicConfirmationsCreateRenewal(ctx, siteapi.SitePublicConfirmationsCreateRenewalParams{
		Token: env.ExpiredConfirmToken(t, linktarget.Confirmation{
			Destination: fixtures.ContactKantoReaderEmail, WorkspaceID: fixtures.KantoID, ContactID: fixtures.ContactKantoReaderID,
		}),
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	asked := newCapturesIn(t, env, fixtures.KantoID)
	require.Equal(t, []string{fixtures.ContactKantoReaderEmail}, capturedRecipients(asked))
	mail, err := kenji.SiteCapturedMessagesGet(ctx, siteapi.SiteCapturedMessagesGetParams{WorkspaceID: workspace, CapturedMessageID: idStr(asked[0].ID)})
	require.NoError(t, err)
	token, err := lo.Nth(confirmLinkToken.FindStringSubmatch(mail.HTML), 1)
	require.NoError(t, err)

	// test writes: following the captured link is the operation under test
	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: token})
	require.NoError(t, err)

	read, err := kenji.SiteContactConsentsGet(ctx, siteapi.SiteContactConsentsGetParams{
		WorkspaceID: workspace, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactKantoReaderID),
	})
	require.NoError(t, err)
	email := read.Channels[0]
	assert.Equal(t, siteapi.ChannelStateOptedOut, email.State, "a read that is no send counts no captured return")
	assert.True(t, email.Confirmation.Value.Captured)
	returned := lo.Map(email.OptOuts, func(o siteapi.StandingOptOut, _ int) bool { return o.ReturnedByCapture })
	assert.Equal(t, []bool{true}, returned)
	exported, err := kenji.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{
		WorkspaceID: workspace, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactKantoReaderID),
	})
	require.NoError(t, err)
	doc := readSiteExport(t, exported)
	confirmations := lo.Map(doc.Confirmations, func(c siteapi.ContactExportConfirmation, _ int) bool { return c.Captured })
	returns := lo.Map(doc.Unsubscribes, func(u siteapi.ContactExportUnsubscribe, _ int) bool { return u.ReturnedByCapture })
	assert.Equal(t, []bool{true}, confirmations)
	assert.Equal(t, []bool{true}, returns)

	_, err = kenji.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(idStr(fixtures.BroadcastKantoInboxID))))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceID: workspace, BroadcastID: idStr(fixtures.BroadcastKantoInboxID),
	})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)

	sent := newCapturesIn(t, env, fixtures.KantoID, asked[0].ID)
	require.Equal(t, []string{fixtures.ContactKantoReaderEmail}, capturedRecipients(sent))
	broadcast, err := kenji.SiteCapturedMessagesGet(ctx, siteapi.SiteCapturedMessagesGetParams{WorkspaceID: workspace, CapturedMessageID: idStr(sent[0].ID)})
	require.NoError(t, err)
	unsub := regexp.MustCompile(`/e/u/([A-Za-z0-9_\-.]+)`).FindStringSubmatch(broadcast.HTML)
	require.NotNil(t, unsub)
	target, err := env.Tracker.DecodeUnsub(unsub[1])
	require.NoError(t, err)
	assert.True(t, target.Captured, "the footer's link says the message was captured")
}
