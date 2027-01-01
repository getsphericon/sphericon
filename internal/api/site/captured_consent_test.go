package site_test

import (
	"regexp"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The links of a Captured message work, and say that they were captured (ADR 0058): a return through one
// reaches the Test inbox's own sends alone. Kanto and Quill send through their Test inboxes. In Quill
// Lee left everything, and Ivy left it too and returned by a captured link.

// The person's request for a new link is mailed through the Test inbox, and its link says so.
func TestARenewedConfirmationLinkSaysItsMessageWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsCreateRenewalParams{Token: env.ExpiredConfirmToken(t, linktarget.Confirmation{
		Destination: fixtures.ContactKantoReaderEmail, WorkspaceID: fixtures.KantoID, ContactID: fixtures.ContactKantoReaderID,
	})}

	result, err := reader.SitePublicConfirmationsCreateRenewal(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConfirmationRequestOutcomeSent, result.Outcome)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	captured := newCapturesIn(t, env, fixtures.KantoID)
	require.Equal(t, []string{fixtures.ContactKantoReaderEmail}, capturedRecipients(captured))
	token, err := lo.Nth(confirmLinkToken.FindStringSubmatch(captured[0].HTML), 1)
	require.NoError(t, err)
	target, err := env.Tracker.DecodeConfirm(token)
	require.NoError(t, err)
	assert.True(t, target.Captured)
}

// Confirming by a captured link records a captured Confirmation, and marks the opt-out returned instead
// of lifting it.
func TestConfirmingByACapturedLinkReturnsForCapturedSendsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.SiteAnonymous(t)
	link, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: fixtures.ContactQuillLeeEmail, WorkspaceID: fixtures.QuillID, ContactID: fixtures.ContactQuillLeeID, Captured: true,
	})
	require.NoError(t, err)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: tokenAfter(t, link, "/e/confirm/")}

	err = reader.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	quill := scoped.New(env.DB, fixtures.QuillID)
	given := quill.Confirmation().Query().Where(confirmation.Destination(fixtures.ContactQuillLeeEmail)).OnlyX(t.Context())
	assert.True(t, given.Captured)
	assert.Equal(t, new(int64(fixtures.ContactQuillLeeID)), given.ContactID)
	optOut, err := quill.Unsubscribe().Get(t.Context(), fixtures.UnsubscribeQuillLeeID)
	require.NoError(t, err)
	assert.True(t, optOut.ReturnedByCapture)
}

// A read that is no send counts no captured return: Ivy reads opted out, beside what the captured link gave.
func TestTheConsentReadSaysAReturnWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.QuillID), ContactID: eid(fixtures.ContactQuillIvyID)}

	consents, err := quinn.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	email := consents.Channels[0]
	assert.Equal(t, siteapi.ChannelStateChannelEmail, email.Channel)
	assert.Equal(t, siteapi.ChannelStateOptedOut, email.State)
	assert.True(t, email.Confirmation.Value.Captured)
	returned := lo.Map(email.OptOuts, func(o siteapi.StandingOptOut, _ int) bool { return o.ReturnedByCapture })
	assert.Equal(t, []bool{true}, returned)
}

func TestTheDataExportSaysAReturnWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteContactDataExportsCreateParams{WorkspaceID: eid(fixtures.QuillID), ContactID: eid(fixtures.ContactQuillIvyID)}

	exported, err := quinn.SiteContactDataExportsCreate(t.Context(), params)

	require.NoError(t, err)
	document := readSiteExport(t, exported)
	confirmations := lo.Map(document.Confirmations, func(c siteapi.ContactExportConfirmation, _ int) bool { return c.Captured })
	assert.Equal(t, []bool{true}, confirmations)
	returns := lo.Map(document.Unsubscribes, func(u siteapi.ContactExportUnsubscribe, _ int) bool { return u.ReturnedByCapture })
	assert.Equal(t, []bool{true}, returns)
}

// The Test inbox's own Broadcast reaches Ivy, who returned by a captured link, and not Lee, who did not.
// The footer's link says the message was captured.
func TestABroadcastThroughTheTestInboxReachesACapturedReturnAlone(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.QuillID), BroadcastID: eid(fixtures.BroadcastQuillDraftID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := quinn.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	captured := newCapturesIn(t, env, fixtures.QuillID)
	require.Equal(t, []string{fixtures.ContactQuillIvyEmail}, capturedRecipients(captured))
	token, err := lo.Nth(regexp.MustCompile(`/e/u/([A-Za-z0-9_\-.]+)`).FindStringSubmatch(captured[0].HTML), 1)
	require.NoError(t, err)
	target, err := env.Tracker.DecodeUnsub(token)
	require.NoError(t, err)
	assert.True(t, target.Captured)
}
