package tracking_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

func trackingPost(t *testing.T, env *testhelper.TestEnv, path string) *httptest.ResponseRecorder {
	t.Helper()
	return env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil))
}

// unsubPath turns a tracker UnsubscribeURL into the local "/e/u/<token>" path the
// in-memory test server dispatches on.
func unsubPath(t *testing.T, tr *messagetoken.Tracker, target linktarget.Unsubscribe) string {
	t.Helper()
	full, err := tr.UnsubscribeURL(target)
	require.NoError(t, err)
	_, token, ok := strings.Cut(full, "/e/u/")
	require.True(t, ok, "url %q lacks /e/u/", full)
	return paths.UnsubscribeEndpoint.Link(token).String()
}

// confirmPath turns a tracker ConfirmURL into the local "/e/confirm/<token>" path
// the in-memory test server dispatches on.
func confirmPath(t *testing.T, tr *messagetoken.Tracker, target linktarget.Confirmation) string {
	t.Helper()
	full, err := tr.ConfirmURL(target)
	require.NoError(t, err)
	_, token, ok := strings.Cut(full, "/e/confirm/")
	require.True(t, ok, "url %q lacks /e/confirm/", full)
	return paths.ConfirmEndpoint.Link(token).String()
}

// aliceConfirmPath is the confirm link of Alice's address.
func aliceConfirmPath(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	return confirmPath(t, env.Tracker, linktarget.Confirmation{
		Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	})
}

// aliceConfirmations are the Confirmations of Alice's address.
func aliceConfirmations(t *testing.T, env *testhelper.TestEnv) []*ent.Confirmation {
	t.Helper()
	rows, err := env.Unscoped.Confirmation.Query().Where(
		confirmation.WorkspaceID(fixtures.AcmeID), confirmation.ChannelEQ(channels.Email),
		confirmation.DestinationEQ(fixtures.ContactAliceEmail),
	).All(t.Context())
	require.NoError(t, err)
	return rows
}

// Double opt-in (ADR 0013): GET /e/confirm/{token} renders the SPA page and records nothing
// (scanner-safe); only the site API's POST /ui/confirmations/{token} records the confirmation.
func TestAConfirmLinkOpensThePageAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	path := aliceConfirmPath(t, env)

	resp := trackingGet(t, env, path)

	assert.Equal(t, http.StatusSeeOther, resp.Code)
	assert.Equal(t, pagelinks.Confirm().With(url.Values{"token": {strings.TrimPrefix(path, paths.LinkConfirm)}}).On(origin.Origin(env.AppURL)),
		resp.Header().Get("Location"))
	rows := aliceConfirmations(t, env)
	assert.Empty(t, rows)
}

// A stray POST from a scanner or a stale client records nothing.
func TestAConfirmLinkTakesNoPost(t *testing.T) {
	env := testhelper.Setup(t)
	path := aliceConfirmPath(t, env)

	resp := trackingPost(t, env, path)

	assert.Equal(t, http.StatusMethodNotAllowed, resp.Code)
	rows := aliceConfirmations(t, env)
	assert.Empty(t, rows)
}

// refusedTokens are tokens no destination route takes: an altered one, one of another purpose, and
// one signed the way the links once were.
func refusedTokens(t *testing.T, env *testhelper.TestEnv) map[string]struct{ unsub, confirm string } {
	t.Helper()
	cfg := testhelper.Module[*config.Config](env)
	unsub := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	})
	unsubToken := strings.TrimPrefix(unsub, paths.UnsubscribeEndpoint.Link("").String())
	confirmToken := strings.TrimPrefix(aliceConfirmPath(t, env), paths.ConfirmEndpoint.Link("").String())
	legacyUnsub, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"ch": "email", "src": "broadcasts", "dest": fixtures.ContactAliceEmail,
		"ws": testhelper.ID(fixtures.AcmeID), "cid": testhelper.ID(fixtures.ContactAliceID),
	}).SignedString([]byte(cfg.JWTSecret))
	require.NoError(t, err)
	legacyConfirm, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"dest": fixtures.ContactAliceEmail, "ws": testhelper.ID(fixtures.AcmeID),
		"cid": testhelper.ID(fixtures.ContactAliceID), "exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(cfg.JWTSecret))
	require.NoError(t, err)
	return map[string]struct{ unsub, confirm string }{
		"altered":       {alteredToken(t, unsubToken), alteredToken(t, confirmToken)},
		"wrong purpose": {confirmToken, unsubToken},
		"former signed": {legacyUnsub, legacyConfirm},
	}
}

// refusedTokenNames are the keys of refusedTokens.
var refusedTokenNames = []string{"altered", "wrong purpose", "former signed"}

func TestTheOneClickRouteRefusesAlteredWrongPurposeAndFormerSignedTokens(t *testing.T) {
	for _, name := range refusedTokenNames {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := refusedTokens(t, env)[name].unsub
			before := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())

			resp := trackingPost(t, env, paths.UnsubscribeEndpoint.Link(token).String())

			assert.Equal(t, http.StatusBadRequest, resp.Code)
			after := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())
			assert.ElementsMatch(t, before, after)
		})
	}
}

func TestTheConfirmRouteShowsNoConfirmationForAlteredWrongPurposeAndFormerSignedTokens(t *testing.T) {
	for _, name := range refusedTokenNames {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := refusedTokens(t, env)[name].confirm

			resp := trackingGet(t, env, paths.ConfirmEndpoint.Link(token).String())

			assert.Equal(t, http.StatusSeeOther, resp.Code)
			assert.Equal(t, pagelinks.Confirm().On(testhelper.Module[*config.Config](env).AppURL), resp.Header().Get("Location"))
		})
	}
}

func TestTheConfirmationOperationRefusesAlteredWrongPurposeAndFormerSignedTokens(t *testing.T) {
	for _, name := range refusedTokenNames {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := refusedTokens(t, env)[name].confirm
			anon := env.SiteAnonymous(t)

			// test writes: the confirmation operation must refuse an invalid token before recording consent.
			err := anon.SitePublicConfirmationsPerform(t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: token})

			testhelper.SiteRefusal(t, err, http.StatusBadRequest, "the confirmation operation refuses the link")
			rows := aliceConfirmations(t, env)
			assert.Empty(t, rows)
		})
	}
}

func alteredToken(t *testing.T, token string) string {
	t.Helper()
	raw, err := base64.RawURLEncoding.DecodeString(token)
	require.NoError(t, err)
	raw[len(raw)-1] ^= 1
	return base64.RawURLEncoding.EncodeToString(raw)
}

// A link names a Contact that has since been erased, so neither the Contact nor its address is one the
// Workspace has.
func TestOneClickUnsubscribeStillRecordsTheDestinationAfterErasure(t *testing.T) {
	env := testhelper.Setup(t)
	const erased = "erased@leaving.test"
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: erased,
		WorkspaceID: fixtures.LeavingID, ContactID: 4800000,
		BroadcastID: fixtures.BroadcastLeavingID, OutboundMessageID: fixtures.OutboundMessageLeavingErasedID,
	})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader("List-Unsubscribe=One-Click"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp := env.Serve(req)

	require.Equal(t, http.StatusNoContent, resp.Code)
	row, err := scoped.New(env.DB, fixtures.LeavingID).Unsubscribe().Query().Where(
		unsubscribe.Destination(erased), unsubscribes.FromSource(sendingsource.Broadcasts()),
	).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, row.ContactID)
}

// The deliberate "unsubscribe from everything" invalidates a confirmation (ADR 0013): it deletes the
// derived Confirmation row so returning requires re-confirmation. A narrower per-source opt-out
// leaves the confirmation intact.
func TestOnlyUnsubscribingFromEverythingInvalidatesAConfirmation(t *testing.T) {
	for name, tc := range map[string]struct {
		source    sendingsource.Source
		confirmed bool
	}{
		"from Broadcasts": {sendingsource.Broadcasts(), true},
		"from everything": {sendingsource.Everything(), false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactLiamID)
			path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
				Channel: channels.Email, Source: tc.source, Destination: c.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
			})

			resp := trackingPost(t, env, path)

			require.Equal(t, http.StatusNoContent, resp.Code)
			confirmed, err := env.Unscoped.Confirmation.Query().Where(
				confirmation.WorkspaceID(fixtures.AcmeID), confirmation.DestinationEQ(c.Email.String()),
			).Exist(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tc.confirmed, confirmed)
		})
	}
}

// The public /e/* endpoints record opens, clicks and unsubscribes against a per-recipient token and
// feed first-class engagement events. Alice is not already unsubscribed from broadcasts (bob is, in
// the fixtures).

// publishedFor are the names of the queued messages about the Contact.
func publishedFor(t *testing.T, env *testhelper.TestEnv, contactID int64) []string {
	t.Helper()
	about := lo.Filter(env.QueuedMessages(t), func(m testhelper.QueuedMessage, _ int) bool {
		return fmt.Sprint(m.Data["contactId"]) == strconv.FormatInt(contactID, 10)
	})
	return lo.Map(about, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.Name })
}

func TestAnOpenReturnsThePixelAndIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageTrackingSampleID)

	resp := trackingGet(t, env, pixel)

	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, "image/gif", resp.Header().Get("Content-Type"))
	after := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, after.Opened)
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	assert.NotNil(t, msg.OpenedAt)
	published := publishedFor(t, env, fixtures.ContactAliceID)
	assert.Equal(t, []string{systemevent.EmailOpened}, published)
}

func TestAClickRedirectsToItsDestinationAndIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	link := clickPath(t, env, fixtures.OutboundMessageTrackingSampleID)

	resp := trackingGet(t, env, link)

	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, clickDest, resp.Header().Get("Location"))
	after := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, after.Clicked)
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	assert.NotNil(t, msg.ClickedAt)
	published := publishedFor(t, env, fixtures.ContactAliceID)
	assert.Equal(t, []string{systemevent.MessageClicked}, published)
}

// aliceUnsubscribePath is the broadcast footer link of the tracking sample message to Alice.
func aliceUnsubscribePath(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	return unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
		BroadcastID: fixtures.BroadcastSentUntrackedID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID,
	})
}

// aliceOptedOut says whether Alice's address is opted out of Broadcasts.
func aliceOptedOut(t *testing.T, env *testhelper.TestEnv) bool {
	t.Helper()
	ok, err := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.WorkspaceID(fixtures.AcmeID), unsubscribe.ChannelEQ(channels.Email),
		unsubscribe.DestinationEQ(fixtures.ContactAliceEmail), unsubscribes.FromSource(sendingsource.Broadcasts()),
	).Exist(t.Context())
	require.NoError(t, err)
	return ok
}

// Unsubscribe (ADR 0012 / RFC 8058): GET is safe, it redirects to the SPA confirm page with the
// link's token and records nothing (a link scanner's GET must not opt anyone out).
func TestFollowingAnUnsubscribeLinkRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	path := aliceUnsubscribePath(t, env)

	resp := trackingGet(t, env, path)

	assert.Equal(t, http.StatusSeeOther, resp.Code)
	token := strings.TrimPrefix(path, paths.UnsubscribeEndpoint.Link("").String())
	assert.Equal(t, pagelinks.Preferences().With(url.Values{"token": {token}}).On(origin.Origin(env.AppURL)), resp.Header().Get("Location"))
	optedOut := aliceOptedOut(t, env)
	assert.False(t, optedOut)
	after := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 0, after.Unsubscribed)
}

func TestTheOneClickPostOptsOutAndIsCountedOnTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	path := aliceUnsubscribePath(t, env)

	resp := trackingPost(t, env, path)

	assert.Equal(t, http.StatusNoContent, resp.Code)
	optedOut := aliceOptedOut(t, env)
	assert.True(t, optedOut, "POST writes a broadcasts-scoped opt-out")
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
	after := figures(t, env, fixtures.BroadcastSentUntrackedID)
	assert.Equal(t, 1, after.Unsubscribed)
	rec := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientUntrackedID)
	assert.NotNil(t, rec.UnsubscribedAt, "the recipient records the unsubscribe")
	published := publishedFor(t, env, fixtures.ContactAliceID)
	assert.Contains(t, published, systemevent.EmailUnsubscribed)
}

// Leaving's recipient already unsubscribed from the Broadcast: the one-click POST again (a mailbox
// retry, a double click) is accepted and changes neither the stamp nor the opt-out.
func TestARepeatedOneClickPostIsCountedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.OutboundMessageLeavingLeftDestination,
		WorkspaceID: fixtures.LeavingID, ContactID: fixtures.ContactLeavingLeftID,
		BroadcastID: fixtures.BroadcastLeavingID, OutboundMessageID: fixtures.OutboundMessageLeavingLeftID,
	})

	resp := trackingPost(t, env, path)

	assert.Equal(t, http.StatusNoContent, resp.Code)
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	stats, err := testhelper.Module[*broadcasts.Module](env).StatsOf(t.Context(), scoped.New(env.DB, fixtures.LeavingID), fixtures.BroadcastLeavingID)
	require.NoError(t, err)
	recipient := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientLeavingLeftID)
	optOuts := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.WorkspaceID(fixtures.LeavingID), unsubscribes.FromSource(sendingsource.Broadcasts()),
	).IDsX(t.Context())
	assert.Equal(t, 1, stats[fixtures.BroadcastLeavingID].Unsubscribed)
	require.NotNil(t, recipient.UnsubscribedAt)
	assert.True(t, time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).Equal(*recipient.UnsubscribedAt), "set once: %s", recipient.UnsubscribedAt)
	assert.Equal(t, []int64{fixtures.UnsubscribeLeavingBroadcastsID}, optOuts)
}

// The unsubscribe link names the email it sits in, so the email.unsubscribed Event is about that
// message and a feed can show its subject (#899); the everything-scoped escalation offered after
// it is about the same message.
func TestUnsubscribeEventNamesTheEmailTheLinkWasIn(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	tr := env.Tracker
	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: c.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID, OutboundMessageID: fixtures.OutboundMessageWelcomeID,
	}

	decoded, err := tr.DecodeUnsub(strings.TrimPrefix(unsubPath(t, tr, target), "/e/u/"))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.OutboundMessageWelcomeID), decoded.OutboundMessageID)

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, unsubPath(t, tr, target), nil)
	w := env.Serve(req)
	require.Equal(t, http.StatusNoContent, w.Code)

	unsubscribed := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	aboutMessages := lo.Map(unsubscribed, func(m testhelper.QueuedMessage, _ int) any { return m.Data["outboundMessageId"] })
	assert.Equal(t, []any{json.Number(strconv.Itoa(fixtures.OutboundMessageWelcomeID))}, aboutMessages)
}

// A mailbox provider's one-click request (RFC 8058) is the POST of the link: the opt-out and its
// email.unsubscribed say the person stopped by `one_click`, not by the page's link.
func TestAOneClickUnsubscribeIsRecordedAsOneClick(t *testing.T) {
	env := testhelper.Setup(t)
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, OutboundMessageID: fixtures.OutboundMessageWelcomeID,
	})

	w := trackingPost(t, env, path)

	require.Equal(t, http.StatusNoContent, w.Code)
	row, err := scoped.New(env.DB, fixtures.AcmeID).Unsubscribe().Query().Where(
		unsubscribe.Destination(fixtures.ContactAliceEmail), unsubscribes.FromSource(sendingsource.Broadcasts()),
	).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new(unsubscribevia.OneClick), row.Via)
	unsubscribed := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	vias := lo.Map(unsubscribed, func(m testhelper.QueuedMessage, _ int) any { return m.Data["via"] })
	assert.Equal(t, []any{events.UnsubscribedByOneClick}, vias)
}

// A Webhook endpoint that selects email.unsubscribed learns how the person stopped: a one-click
// request reaches it as `one_click` in the delivery's data.
func TestAOneClickUnsubscribeReachesAWebhookWithHowThePersonStopped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactUnsubscribingUnaEmail,
		WorkspaceID: fixtures.UnsubscribingID, ContactID: fixtures.ContactUnsubscribingUnaID,
	})
	require.Equal(t, http.StatusNoContent, env.Serve(httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil)).Code)

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	d, ok := lo.Find(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery) bool { return d.EndpointID == fixtures.WebhookUnsubscribingID })
	require.True(t, ok, "a delivery to the endpoint")
	assert.Equal(t, systemevent.EmailUnsubscribed, d.EventName)
	var body struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(d.Body, &body))
	assert.Equal(t, events.UnsubscribedByOneClick, body.Data["via"])
}

// An Automation email link records the opt-out and keeps an Enrollment active by default.
func TestUnsubscribeAutomationKeepsTheEnrollmentActive(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	tr := env.Tracker

	post := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil)
		return env.Serve(req)
	}

	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	a := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationTagOnEngagementID)
	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunTagOnEngagementAliceID)
	require.Equal(t, c.ID, run.ContactID, "Alice is enrolled")

	// POST performs the opt-out (GET only renders the confirm page — ADR 0012).
	resp := post(unsubPath(t, tr, linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Automation(a.ID), Destination: c.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	}))
	assert.Equal(t, http.StatusNoContent, resp.Code)

	optedOut, err := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.WorkspaceID(fixtures.AcmeID),
		unsubscribe.DestinationEQ(c.Email.String()),
		unsubscribes.FromSource(sendingsource.Automation(a.ID)),
	).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, optedOut, "records the automation-scoped opt-out")
	assert.Equal(t, runstate.ProgressStateActive, env.Unscoped.AutomationRun.GetX(ctx, run.ID).ProgressState,
		"the Enrollment stays active")
}

// A link opt-out publishes email.unsubscribed with the Sending source and message attribution.
func TestUnsubscribeFromAnAutomationPublishesTheEmailOptOutWithItsSourceAndMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	message := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageAutomationTrackedID)
	require.NotNil(t, message.AutomationID)
	require.NotNil(t, message.ContactID)

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Automation(*message.AutomationID), Destination: message.Destination,
		WorkspaceID: fixtures.AcmeID, ContactID: *message.ContactID, OutboundMessageID: message.ID,
	}), nil)
	resp := env.Serve(req)
	published := lo.Map(env.QueuedEnvelopes(t, systemevent.AutomationExited, systemevent.EmailUnsubscribed),
		func(e events.Envelope, _ int) string { return e.Name })

	assert.Equal(t, http.StatusNoContent, resp.Code)
	assert.Equal(t, []string{systemevent.EmailUnsubscribed}, published)
	env.QueuedOne(t, systemevent.EmailUnsubscribed, map[string]any{
		"sendingSource": string(sendingsource.KindAutomation), "automationId": *message.AutomationID,
		"outboundMessageId": message.ID,
	})
}

func TestInvalidUnsubscribeOpensTheInvalidPreferencePage(t *testing.T) {
	env := testhelper.Setup(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/e/u/forged", nil)
	resp := env.Serve(req)
	assert.Equal(t, http.StatusSeeOther, resp.Code)
	assert.Equal(t, pagelinks.Preferences().On(origin.Origin(env.AppURL)), resp.Header().Get("Location"))
}

func figures(t *testing.T, env *testhelper.TestEnv, broadcastID int64) broadcasts.Stats {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	got, err := testhelper.Module[*broadcasts.Module](env).StatsOf(t.Context(), scoped.New(env.DB, fixtures.AcmeID), broadcastID)
	require.NoError(t, err)
	return got[broadcastID]
}
