package tracking_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/capturedmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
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

// consentShop is a Workspace of the consent scenarios: its reader, and the draft Broadcast with one
// link that goes through its Test inbox to the reader.
type consentShop struct {
	owner     string
	broadcast int64
	workspace int64
	reader    string
}

var (
	// deniedShop's reader refused tracking.
	deniedShop = consentShop{fixtures.SqConsentOwnerEmail, fixtures.BroadcastSqConsentDeniedReaderLinkID, fixtures.SqConsentDeniedID, fixtures.ContactSqConsentDeniedReaderEmail}
	// dontTrackShop's default is dont_track and its reader has no consent recorded.
	dontTrackShop = consentShop{fixtures.SqConsentOwnerEmail, fixtures.BroadcastSqConsentDontTrackReaderLinkID, fixtures.SqConsentDontTrackID, fixtures.ContactSqConsentDontTrackReaderEmail}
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
		WorkspaceID: testhelper.EID[siteapi.EntityID](shop.workspace), BroadcastID: testhelper.EID[siteapi.EntityID](shop.broadcast),
	})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	kept := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.Recipient(shop.reader)).OnlyX(ctx)
	return kept.HTML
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

// A refusal recorded after a message went out reaches it: opening it records nothing, while the
// pixel is served. The message and the refusal are rows.
func TestARefusalRecordedAfterASendOpensNothingOfThatMessage(t *testing.T) {
	env := testhelper.Setup(t)
	const sent = fixtures.OutboundMessageSqConsentDeniedReaderID
	pixel := openPath(t, env, sent)

	opened := trackingGet(t, env, pixel)

	assert.Equal(t, http.StatusOK, opened.Code, "the pixel is served")
	opens := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opens, "no open is recorded")
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), sent)
	assert.Nil(t, message.OpenedAt)
}

// Following its link records nothing, while the link redirects.
func TestARefusalRecordedAfterASendCountsNoClickOfThatMessage(t *testing.T) {
	env := testhelper.Setup(t)
	const sent = fixtures.OutboundMessageSqConsentDeniedReaderID
	click := clickPathTo(t, env, sent, readerLink)

	followed := trackingGet(t, env, click)

	assert.Equal(t, http.StatusFound, followed.Code, "the link redirects")
	assert.Equal(t, readerLink, followed.Header().Get("Location"))
	clicks := env.QueuedEvents(t, systemevent.MessageClicked)
	assert.Empty(t, clicks, "no click is recorded")
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), sent)
	assert.Nil(t, message.ClickedAt)
}

// Under a default of dont_track, a Destination with no consent gets an untracked email.
func TestUnderDontTrackADestinationWithNoConsentIsNotTracked(t *testing.T) {
	env := testhelper.Setup(t)

	html := sendToReader(t, env, dontTrackShop)

	assert.Empty(t, capturedPixel.FindString(html))
	assert.Contains(t, html, `href="`+readerLink+`"`)
}

// Under a default of dont_track, a Destination that granted its consent gets a tracked email: the
// mail carries the pixel and the rewritten link.
func TestUnderDontTrackADestinationThatGrantedGetsATrackedEmail(t *testing.T) {
	env := testhelper.Setup(t)

	html := sendToReader(t, env, grantedShop)

	assert.Regexp(t, capturedPixel, html)
	assert.Regexp(t, capturedClick, html)
}

// An open of a message of a Destination that granted is recorded under dont_track.
func TestUnderDontTrackAnOpenOfAGrantedDestinationIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	const sent = fixtures.OutboundMessageSqConsentGrantedReaderID
	pixel := openPath(t, env, sent)

	trackingGet(t, env, pixel)

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), sent)
	assert.NotNil(t, message.OpenedAt)
}

func TestUnderDontTrackAClickOfAGrantedDestinationIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	const sent = fixtures.OutboundMessageSqConsentGrantedReaderID
	click := clickPathTo(t, env, sent, readerLink)

	trackingGet(t, env, click)

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), sent)
	assert.NotNil(t, message.ClickedAt)
}

// The open's Event names the address the message went to, not the one its Contact has since.
func TestAnOpenNamesTheAddressTheMessageWentToAfterItsContactChangedEmail(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageScannedMovedID)

	trackingGet(t, env, pixel)

	opens := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	openedBy := lo.Map(opens, func(e *sendingevents.EmailEngagement, _ int) int64 { return e.ContactID })
	require.Equal(t, []int64{fixtures.ContactScannedMovedID}, openedBy)
	assert.Equal(t, "before@scanned.test", opens[0].Email, "the address the message went to")
}

// A message whose tracking was withdrawn records nothing, whatever its Destination's consent.
func TestAnOpenOfAMessageWhoseTrackingWasWithdrawnRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageTrackingWithdrawnID)

	opened := trackingGet(t, env, pixel)

	assert.Equal(t, http.StatusOK, opened.Code)
	opens := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opens)
}

func TestAClickOfAMessageWhoseTrackingWasWithdrawnRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	click := clickPath(t, env, fixtures.OutboundMessageTrackingWithdrawnID)

	followed := trackingGet(t, env, click)

	assert.Equal(t, http.StatusFound, followed.Code)
	clicks := env.QueuedEvents(t, systemevent.MessageClicked)
	assert.Empty(t, clicks)
}
