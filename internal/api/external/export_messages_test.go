package external_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func readExportMessages(t *testing.T, c *externalapi.Client, cursor string) exportPage {
	t.Helper()
	return readExportStream(t, c, messagesStream, cursor, 0)
}

func TestExportMessagesReadsDeliveryMetadataWithoutContent(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.InitechID)

	page := readExportMessages(t, c, "")

	require.NotEmpty(t, page.cursor)
	broadcast := page.row(fixtures.OutboundMessageErasableBroadcastID)
	require.NotNil(t, broadcast)
	assert.Equal(t, "broadcast", broadcast["kind"])
	assert.Equal(t, "email", broadcast["channel"])
	assert.Equal(t, fixtures.OutboundMessageErasableBroadcastDestination, broadcast["destination"])
	assert.Equal(t, "sent", broadcast["deliveryState"])
	assert.Equal(t, "mail.initech.test", broadcast["sendingDomain"])
	assert.NotNil(t, broadcast["contactId"])
	assert.NotNil(t, broadcast["broadcastId"])
	assert.NotNil(t, broadcast["sentAt"])
	assert.NotContains(t, broadcast, "subject")
	assert.NotContains(t, broadcast, "body")
	stranger := page.row(fixtures.OutboundMessageStrangerID)
	require.NotNil(t, stranger)
	assert.Nil(t, stranger["contactId"])
}

// A pending claim is not in the stream (ADR 0246) and appears once it has an Outcome.
func TestExportMessagesCarriesAMessageOnceItHasAnOutcome(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	c := exportClient(t, env, fixtures.GlobexID)
	before := readExportMessages(t, c, "")
	require.Nil(t, before.row(fixtures.OutboundMessageGlobexID), "a pending claim is not exported")

	// test writes: a change to a row after the export cursor was taken is the concurrent writer the cursor is tested against
	require.NoError(t, env.DB.Scoped(fixtures.GlobexID).OutboundMessage().
		UpdateOneID(fixtures.OutboundMessageGlobexID).
		SetDeliveryState(outboundmessage.DeliveryStateSent).
		Exec(t.Context()))

	after := readExportMessages(t, c, before.cursor)
	changed := after.row(fixtures.OutboundMessageGlobexID)
	require.NotNil(t, changed, "the message comes once it is sent")
	assert.Equal(t, "sent", changed["deliveryState"])
}

// A claim a Deferral, a Hold or a stopped source deletes was never exported.
func TestExportMessagesNeverCarryADeletedPendingClaim(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.GlobexID)
	// test writes: the deletion of a pending claim is what dropClaim does
	require.NoError(t, env.DB.Scoped(fixtures.GlobexID).OutboundMessage().
		DeleteOneID(fixtures.OutboundMessageGlobexID).Exec(t.Context()))

	page := readExportMessages(t, c, "")

	assert.Nil(t, page.row(fixtures.OutboundMessageGlobexID))
	for _, row := range page.rows {
		assert.NotEqual(t, "pending", row["deliveryState"])
	}
}

func TestExportMessagesDeliversAnErasedDestinationAnonymized(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	c := exportClient(t, env, fixtures.InitechID)
	before := readExportMessages(t, c, "")
	require.Equal(t, fixtures.OutboundMessageErasableBroadcastDestination,
		before.row(fixtures.OutboundMessageErasableBroadcastID)["destination"])

	eraseErasable(t, env)

	after := readExportMessages(t, c, before.cursor)
	for _, id := range []int64{fixtures.OutboundMessageErasableBroadcastID, fixtures.OutboundMessageErasableTransactionalID} {
		row := after.row(id)
		require.NotNilf(t, row, "message %d comes again", id)
		assert.Nil(t, row["destination"])
		assert.Nil(t, row["contactId"])
	}
	assert.Nil(t, after.row(fixtures.OutboundMessageBystanderID), "an unrelated message is not redelivered")
}

func TestExportMessagesNeedsTheExportReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	for _, scopes := range [][]apitokens.Scope{{}, {apitokens.ScopeContactsRead}, {apitokens.ScopeContactsRead, apitokens.ScopeEventsRead, apitokens.ScopeAuditRead}} {
		c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, scopes...))
		_, err := c.ExportMessages(t.Context(), externalapi.ExportMessagesParams{})
		testhelper.ExternalRefusal(t, err, http.StatusForbidden, "scopes %v are refused", scopes)
	}
}

func TestExportMessagesAnswers404WithoutTheLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	c := exportClient(t, env, fixtures.InitechID)

	_, err := c.ExportMessages(t.Context(), externalapi.ExportMessagesParams{})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExportMessagesNeverReadsAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	globex := readExportMessages(t, exportClient(t, env, fixtures.GlobexID), "")
	initech := readExportMessages(t, exportClient(t, env, fixtures.InitechID), "")

	require.NotNil(t, globex.row(fixtures.OutboundMessageGlobexUsageID))
	assert.Nil(t, initech.row(fixtures.OutboundMessageGlobexUsageID))
	assert.Nil(t, globex.row(fixtures.OutboundMessageErasableBroadcastID))
}

func TestExportMessagesRefuseAMalformedCursor(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.InitechID)

	_, err := c.ExportMessages(t.Context(), externalapi.ExportMessagesParams{
		Cursor: externalapi.NewOptString("not-a-cursor"),
	})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// A skipped message carries its Skipped reason and a failed one its failure text, each null on the
// other (ADR 0178).
func TestExportMessagesCarriesTheSkippedReasonAndTheFailureApart(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.AcmeID)

	page := readExportMessages(t, c, "")

	skipped := page.row(fixtures.OutboundMessageSkippedID)
	require.NotNil(t, skipped)
	assert.Equal(t, "skipped", skipped["deliveryState"])
	assert.Equal(t, "suppressed", skipped["skippedReason"])
	assert.Contains(t, skipped, "failure")
	assert.Nil(t, skipped["failure"])
	failed := page.row(fixtures.OutboundMessageFailedID)
	require.NotNil(t, failed)
	assert.Equal(t, "failed", failed["deliveryState"])
	assert.Equal(t, "provider timeout", failed["failure"])
	assert.Contains(t, failed, "skippedReason")
	assert.Nil(t, failed["skippedReason"])
	assert.NotContains(t, failed, "reason")
}

// A message row says whether the message went out tracked and when its tracking was withdrawn
// (ADR 0120): Umbrella's tracking mix Broadcast has one tracked message, one withdrawn since and
// one sent untracked.
func TestExportMessagesCarryWhetherAMessageIsTracked(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.UmbrellaID)

	page := readExportMessages(t, c, "")

	tracked := page.row(fixtures.OutboundMessageUmbrellaTrackedID)
	withdrawn := page.row(fixtures.OutboundMessageUmbrellaWithdrawnID)
	untracked := page.row(fixtures.OutboundMessageUmbrellaUntrackedID)
	require.NotNil(t, tracked)
	require.NotNil(t, withdrawn)
	require.NotNil(t, untracked)
	assert.Equal(t, true, tracked["tracked"])
	assert.Nil(t, tracked["trackingWithdrawnAt"])
	assert.Equal(t, true, withdrawn["tracked"], "it went out tracked")
	assert.NotNil(t, withdrawn["trackingWithdrawnAt"])
	assert.Equal(t, false, untracked["tracked"])
	assert.Nil(t, untracked["trackingWithdrawnAt"])
}

// A message no render decided is not tracked and says so (ADR 0120): one skipped before its render,
// has no moment of decision and reads `tracked` false.
func TestExportMessagesReadAMessageNoRenderDecidedAsNeither(t *testing.T) {
	env := testhelper.Setup(t)

	acme := readExportMessages(t, exportClient(t, env, fixtures.AcmeID), "")

	skipped := acme.row(fixtures.OutboundMessageSkippedID)
	require.NotNil(t, skipped)
	assert.Nil(t, skipped["trackingDecidedAt"])
	assert.Equal(t, false, skipped["tracked"])
}

// A refusal's reach-back withdraws the tracking of the Destination's message (ADR 0120), and the
// stream delivers the message again with the moment of the withdrawal.
func TestExportMessagesDeliversAWithdrawnMessageAgain(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	const usage = 901 // Globex's one Broadcast message in every analytics window, to usage@globex.test
	c := exportClient(t, env, fixtures.GlobexID)
	before := readExportMessages(t, c, "")
	require.Nil(t, before.row(usage)["trackingWithdrawnAt"])

	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeContactsWrite))
	_, err := api.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: "usage@globex.test", State: externalapi.EngagementTrackingStateDenied,
	}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})

	after := readExportMessages(t, c, before.cursor)
	withdrawn := after.row(usage)
	require.NotNil(t, withdrawn, "the withdrawn message comes again from the cursor taken before")
	assert.NotNil(t, withdrawn["trackingWithdrawnAt"])
}

// The withdrawal of a default turned to dont_track (ADR 0120) delivers the messages it reached
// again, with the moment their tracking was withdrawn.
func TestExportMessagesDeliversAMessageWithdrawnByTheDefaultAgain(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	c := exportClient(t, env, fixtures.GlobexID)
	before := readExportMessages(t, c, "")
	require.Nil(t, before.row(fixtures.OutboundMessageGlobexUsageID)["trackingWithdrawnAt"])

	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	// test writes: withdrawing tracking by the default is the operation whose redelivery the test asserts
	_, err := jane.SiteWorkspacesSetEngagementTrackingDefault(ctx, &siteapi.SiteSetEngagementTrackingDefaultInput{
		EngagementTrackingDefault: siteapi.EngagementTrackingDecisionDontTrack,
	}, siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})

	after := readExportMessages(t, c, before.cursor)
	withdrawn := after.row(fixtures.OutboundMessageGlobexUsageID)
	require.NotNil(t, withdrawn, "the withdrawn row comes again from the cursor taken before")
	assert.Equal(t, true, withdrawn["tracked"], "it went out tracked")
	assert.NotNil(t, withdrawn["trackingWithdrawnAt"])
}

// Deleting a Template discards it (ADR 0246): the message rendered from it keeps its id, in the
// stream, and the Template leaves the list.
// An Erasure clears the message's Contact and its Enrollment through ent before it deletes the rows
// they point to, so the stream delivers the message again with both cleared (ADR 0246).
func TestExportMessagesDeliversAnErasedContactsMessageWithItsEnrollmentCleared(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	c := exportClient(t, env, fixtures.InitechID)
	before := readExportMessages(t, c, "")
	sent := before.row(fixtures.OutboundMessageErasableAutomationID)
	require.NotNil(t, sent)
	require.NotNil(t, sent["contactId"])
	require.NotNil(t, sent["automationRunId"])

	eraseErasable(t, env)

	after := readExportMessages(t, c, before.cursor)
	row := after.row(fixtures.OutboundMessageErasableAutomationID)
	require.NotNil(t, row, "the message comes again")
	assert.Nil(t, row["contactId"])
	assert.Nil(t, row["automationRunId"])
}

func TestExportMessagesKeepTheTemplateIDOfADeletedTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportClient(t, env, fixtures.AcmeID)
	api := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	before := readExportMessages(t, c, "")
	require.EqualValues(t, strconv.Itoa(fixtures.TemplateWelcomeID), before.row(fixtures.OutboundMessageWelcomeID)["templateId"])

	require.NoError(t, api.TemplatesDelete(t.Context(), externalapi.TemplatesDeleteParams{ID: entityIDString(fixtures.TemplateWelcomeID)}))

	list, err := api.TemplatesList(t.Context(), externalapi.TemplatesListParams{})
	require.NoError(t, err)
	for _, it := range list.Items {
		assert.NotEqual(t, "Welcome", it.Name, "a deleted Template leaves the list")
	}
	after := readExportMessages(t, c, "")
	assert.EqualValues(t, strconv.Itoa(fixtures.TemplateWelcomeID), after.row(fixtures.OutboundMessageWelcomeID)["templateId"],
		"the message keeps the Template it was rendered from")
}
