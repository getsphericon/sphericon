package tracking_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/capturedmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Engagement tracking consent decides at render and at recording (ADR 0120): a Broadcast email to a
// Destination that is not tracked carries no pixel and its links as written, and an open or a
// click of a message that is not tracked records nothing, while the pixel is served and the link
// redirects.

// readerLink is the link of the Globex Broadcast these tests send to Globex's reader.
const readerLink = "https://dest.test/a"

// recordTracking records an Engagement tracking observation of an address of the Workspace through
// /api, as the customer does: a refusal or grant that arrives after a message went out.
func recordTracking(t *testing.T, env *testhelper.TestEnv, workspaceID int64, address string, state externalapi.EngagementTrackingState) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeContactsWrite))
	// test writes: the observation recorded after the send is the operation under test: its effect on the message already sent
	_, err := c.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: address, State: state,
	}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
}

// setGlobexDefault sets Globex's Engagement tracking default through /site, as its Owner does.
func setGlobexDefault(t *testing.T, env *testhelper.TestEnv, d siteapi.EngagementTrackingDecision) {
	t.Helper()
	setDefaultOf(t, env, globexShop, d)
}

// setDefaultOf sets the shop's Engagement tracking default through /site, as its Owner does.
func setDefaultOf(t *testing.T, env *testhelper.TestEnv, shop consentShop, d siteapi.EngagementTrackingDecision) {
	t.Helper()
	owner := env.SiteActor(t, shop.owner)
	// test writes: changing the Workspace default is the operation whose effect on the messages the test asserts
	_, err := owner.SiteWorkspacesSetEngagementTrackingDefault(t.Context(), &siteapi.SiteSetEngagementTrackingDefaultInput{
		EngagementTrackingDefault: d,
	}, siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceId: testhelper.EID[siteapi.EntityId](shop.workspace)})
	require.NoError(t, err)
}

// consentShop is a Workspace of the consent scenarios: its reader, and the draft Broadcast with one
// link that goes through its Test inbox to the reader.
type consentShop struct {
	owner     string
	broadcast int64
	workspace int64
	reader    string
}

var (
	// globexShop is Globex's reader and Broadcast, whose settings the tests change as they go.
	globexShop = consentShop{fixtures.OwnerJaneEmail, fixtures.BroadcastGlobexReaderLinkID, fixtures.GlobexID, fixtures.ContactGlobexReaderEmail}
	// deniedShop's reader refused tracking.
	deniedShop = consentShop{fixtures.SqConsentOwnerEmail, fixtures.BroadcastSqConsentDeniedReaderLinkID, fixtures.SqConsentDeniedID, fixtures.ContactSqConsentDeniedReaderEmail}
	// dontTrackShop's default is dont_track and its reader has no consent recorded.
	dontTrackShop = consentShop{fixtures.SqConsentOwnerEmail, fixtures.BroadcastSqConsentDontTrackReaderLinkID, fixtures.SqConsentDontTrackID, fixtures.ContactSqConsentDontTrackReaderEmail}
	// withdrawShop's default is track and its reader granted its consent; its usage email went to
	// another Destination (fixtures.OutboundMessageSqWithdrawUsageID).
	withdrawShop = consentShop{fixtures.SqWithdrawOwnerEmail, fixtures.BroadcastSqWithdrawReaderLinkID, fixtures.SqWithdrawID, fixtures.ContactSqWithdrawReaderEmail}
	// grantedShop's default is dont_track and its reader granted its consent.
	grantedShop = consentShop{fixtures.SqConsentOwnerEmail, fixtures.BroadcastSqConsentGrantedReaderLinkID, fixtures.SqConsentGrantedID, fixtures.ContactSqConsentGrantedReaderEmail}
)

// sendToReader sends the shop's Broadcast, as its Owner does, and returns the HTML its reader
// received.
func sendToReader(t *testing.T, env *testhelper.TestEnv, shop consentShop) string {
	t.Helper()
	ctx := t.Context()
	owner := env.SiteActor(t, shop.owner)
	// test writes: the send is the step whose message the callers assert on: its tracked HTML, the open it takes, or its place in the report's tracked cohort
	_, err := owner.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, shop.broadcast))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](shop.workspace), BroadcastId: testhelper.EID[siteapi.EntityId](shop.broadcast),
	})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	kept := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.Recipient(shop.reader)).OnlyX(ctx)
	return kept.HTML
}

// figuresOf is the shop's Broadcast's opened and clicked figures, once the stamps' projection ran.
func figuresOf(t *testing.T, env *testhelper.TestEnv, shop consentShop) (opened, clicked int) {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	got, err := testhelper.Module[*broadcasts.Module](env).StatsOf(t.Context(), env.DB.Scoped(shop.workspace), shop.broadcast)
	require.NoError(t, err)
	return got[shop.broadcast].Opened, got[shop.broadcast].Clicked
}

// A Destination that refused tracking gets the next Broadcast email with no pixel and its link as
// written, and keeps its unsubscribe footer.
func TestABroadcastEmailToADestinationThatRefusedTrackingIsNotTracked(t *testing.T) {
	env := testhelper.Setup(t)

	html := sendToReader(t, env, deniedShop)

	assert.Empty(t, capturedPixel.FindString(html), "no open pixel")
	assert.Empty(t, capturedClick.FindString(html), "no rewritten link")
	assert.Contains(t, html, `href="`+readerLink+`"`, "the link as written")
	assert.Contains(t, html, "/e/u/", "the unsubscribe footer stays")
}

// A refusal recorded after a message went out reaches it: opening it and following its link record
// nothing, while the pixel is served and the link redirects.
func TestARefusalRecordedAfterASendRecordsNothingOfThatMessage(t *testing.T) {
	env := testhelper.Setup(t)
	const sent = fixtures.OutboundMessageGlobexAutomationCapturedID
	pixel := openPath(t, env, sent)
	click := clickPathTo(t, env, sent, readerLink)

	recordTracking(t, env, fixtures.GlobexID, fixtures.ContactGlobexReaderEmail, externalapi.EngagementTrackingStateDenied)
	opened := trackingGet(t, env, pixel)
	followed := trackingGet(t, env, click)

	assert.Equal(t, http.StatusOK, opened.Code, "the pixel is served")
	assert.Equal(t, http.StatusFound, followed.Code, "the link redirects")
	assert.Equal(t, readerLink, followed.Header().Get("Location"))
	opens := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opens, "no open is recorded")
	clicks := env.QueuedEvents(t, systemevent.MessageClicked)
	assert.Empty(t, clicks, "no click is recorded")
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), sent)
	assert.Nil(t, message.OpenedAt)
	assert.Nil(t, message.ClickedAt)
}

// Under a default of dont_track, a Destination with no consent gets an untracked email.
func TestUnderDontTrackADestinationWithNoConsentIsNotTracked(t *testing.T) {
	env := testhelper.Setup(t)

	html := sendToReader(t, env, dontTrackShop)

	assert.Empty(t, capturedPixel.FindString(html))
	assert.Contains(t, html, `href="`+readerLink+`"`)
}

// Under a default of dont_track, a Destination that granted its consent is tracked: its open and
// its click are recorded and counted.
func TestUnderDontTrackADestinationThatGrantedIsTracked(t *testing.T) {
	env := testhelper.Setup(t)

	html := sendToReader(t, env, grantedShop)
	pixel := capturedPixel.FindString(html)
	click := capturedClick.FindString(html)
	require.NotEmpty(t, pixel)
	require.NotEmpty(t, click)
	trackingGet(t, env, pixel)
	trackingGet(t, env, click)

	opened, clicked := figuresOf(t, env, grantedShop)
	assert.Equal(t, 1, opened)
	assert.Equal(t, 1, clicked)
}

// The default is read when a hit arrives: a message that went out tracked records nothing once
// the default turned to dont_track, before any withdrawal reached it.
func TestAMessageSentUnderTrackRecordsNothingOnceTheDefaultIsDontTrack(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageGlobexAutomationCapturedID)

	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionDontTrack)
	opened := trackingGet(t, env, pixel)

	assert.Equal(t, http.StatusOK, opened.Code)
	opens := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opens)
}

// The open's Event names the address the message went to, not the one its Contact has since.
func TestAnOpenNamesTheAddressTheMessageWentToAfterItsContactChangedEmail(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	pixel := openPath(t, env, fixtures.OutboundMessageGlobexAutomationCapturedID)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	body := testhelper.SiteContactEdit(ctx, t, jane, fixtures.GlobexID, fixtures.ContactGlobexReaderID, func(in *siteapi.SiteUpdateContactInput) {
		in.Email = "moved@globex.test"
	})
	// test writes: changing the Contact's email is the operation whose effect on the open Event the test asserts
	_, err := jane.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ContactId: testhelper.EID[siteapi.EntityId](fixtures.ContactGlobexReaderID)})
	require.NoError(t, err)

	trackingGet(t, env, pixel)

	opens := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	openedBy := lo.Map(opens, func(e *sendingevents.EmailEngagement, _ int) int64 { return e.ContactID })
	require.Equal(t, []int64{fixtures.ContactGlobexReaderID}, openedBy)
	assert.Equal(t, fixtures.ContactGlobexReaderEmail, opens[0].Email, "the address the message went to")
	assert.EqualValues(t, fixtures.ContactGlobexReaderID, opens[0].ContactID)
}

// A message whose tracking was withdrawn records nothing, whatever its Destination's consent.
func TestAMessageWhoseTrackingWasWithdrawnRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	opened := trackingGet(t, env, openPath(t, env, fixtures.OutboundMessageTrackingWithdrawnID))
	followed := trackingGet(t, env, clickPath(t, env, fixtures.OutboundMessageTrackingWithdrawnID))

	assert.Equal(t, http.StatusOK, opened.Code)
	assert.Equal(t, http.StatusFound, followed.Code)
	opens := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opens)
	clicks := env.QueuedEvents(t, systemevent.MessageClicked)
	assert.Empty(t, clicks)
}
