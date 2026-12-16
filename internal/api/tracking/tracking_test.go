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

	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// unsubPath turns a tracker UnsubscribeURL into the local "/e/u/<token>" path the
// in-memory test server dispatches on.
func unsubPath(t *testing.T, tr *messagetoken.Tracker, target linktarget.Unsubscribe) string {
	t.Helper()
	full, err := tr.UnsubscribeURL(target)
	require.NoError(t, err)
	_, token, ok := strings.Cut(full, "/e/u/")
	require.True(t, ok, "url %q lacks /e/u/", full)
	return "/e/u/" + token
}

// confirmPath turns a tracker ConfirmURL into the local "/e/confirm/<token>" path
// the in-memory test server dispatches on.
func confirmPath(t *testing.T, tr *messagetoken.Tracker, target linktarget.Confirmation) string {
	t.Helper()
	full, err := tr.ConfirmURL(target)
	require.NoError(t, err)
	_, token, ok := strings.Cut(full, "/e/confirm/")
	require.True(t, ok, "url %q lacks /e/confirm/", full)
	return "/e/confirm/" + token
}

// Double opt-in (ADR 0013): GET /e/confirm/{token} renders the SPA page and records
// nothing (scanner-safe); only the site API's POST /site/confirmations/{token}
// records the confirmation, and it is idempotent and publishes exactly one
// marketing.confirmed event.
func TestConfirmEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	tr := env.Tracker

	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		return env.Serve(req)
	}
	post := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil)
		return env.Serve(req)
	}

	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	cPath := confirmPath(t, tr, linktarget.Confirmation{
		Destination: c.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	})
	confirmed := func() bool {
		ok, err := env.Unscoped.Confirmation.Query().Where(
			confirmation.WorkspaceID(fixtures.AcmeID),
			confirmation.ChannelEQ(channels.Email),
			confirmation.DestinationEQ(c.Email.String()),
		).Exist(ctx)
		require.NoError(t, err)
		return ok
	}

	// GET is safe: 303 to the SPA confirm page, records nothing.
	resp := get(cPath)
	assert.Equal(t, http.StatusSeeOther, resp.Code)
	assert.True(t, strings.HasPrefix(resp.Header().Get("Location"), env.AppURL+"/confirm?token="))
	assert.False(t, confirmed(), "GET records nothing")

	// The state change is not reachable through /e/confirm any more: POST there is
	// gone (the page's button performs it through the site API), so a stray POST
	// from a scanner or a stale client records nothing either.
	resp = post(cPath)
	assert.Equal(t, http.StatusMethodNotAllowed, resp.Code)
	assert.False(t, confirmed(), "POST /e/confirm records nothing")

	// Performing it through the site API records the confirmation with provenance
	// double_opt_in.
	sitePath := "/site/confirmations/" + strings.TrimPrefix(cPath, "/e/confirm/")
	resp = post(sitePath)
	assert.Equal(t, http.StatusNoContent, resp.Code)
	assert.True(t, confirmed(), "the site operation records the confirmation")
	row := env.Unscoped.Confirmation.Query().Where(confirmation.DestinationEQ(c.Email.String())).OnlyX(ctx)
	assert.Equal(t, confirmation.ProvenanceDoubleOptIn, row.Provenance)

	// A repeated POST is a complete no-op: still one row.
	post(sitePath)
	again, err := env.Unscoped.Confirmation.Query().Where(confirmation.DestinationEQ(c.Email.String())).Only(ctx)
	require.NoError(t, err, "repeated POST does not duplicate the confirmation")
	assert.Equal(t, row.ID, again.ID, "repeated POST does not duplicate the confirmation")

	// Exactly one marketing.confirmed event was published: one confirmation event, published once.
	env.QueuedOne(t, systemevent.MarketingConfirmed, map[string]any{"email": *c.Email})
}

func TestDestinationRoutesRefuseAlteredWrongPurposeAndFormerSignedTokens(t *testing.T) {
	env := testhelper.Setup(t)
	cfg := testhelper.Module[*config.Config](env)
	unsub := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	})
	confirm := confirmPath(t, env.Tracker, linktarget.Confirmation{
		Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	})
	unsubToken := strings.TrimPrefix(unsub, paths.UnsubscribeEndpoint.Link("").String())
	confirmToken := strings.TrimPrefix(confirm, paths.ConfirmEndpoint.Link("").String())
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

	cases := map[string]struct{ unsub, confirm string }{
		"altered":       {alteredToken(t, unsubToken), alteredToken(t, confirmToken)},
		"wrong purpose": {confirmToken, unsubToken},
		"former signed": {legacyUnsub, legacyConfirm},
	}
	for name, tokens := range cases {
		t.Run(name, func(t *testing.T) {
			optOut := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.UnsubscribeEndpoint.Link(tokens.unsub).String(), nil)
			resp := env.Serve(optOut)
			assert.Equal(t, http.StatusBadRequest, resp.Code)

			landing := httptest.NewRequestWithContext(t.Context(), http.MethodGet, paths.ConfirmEndpoint.Link(tokens.confirm).String(), nil)
			resp = env.Serve(landing)
			assert.Equal(t, http.StatusSeeOther, resp.Code)
			assert.Equal(t, pagelinks.Confirm().On(cfg.AppURL), resp.Header().Get("Location"))

			anon := env.SiteAnonymous(t)
			// test writes: the confirmation operation must refuse an invalid token before recording consent.
			err := anon.SitePublicConfirmationsPerform(t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: tokens.confirm})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest, "the confirmation operation refuses the link")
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

func TestOneClickUnsubscribeStillRecordsTheDestinationAfterErasure(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactErasableEmail,
		WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID,
		OutboundMessageID: fixtures.OutboundMessageErasableBroadcastID,
	})
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeContactsErase))
	// test writes: erasing the Contact between minting the link and following it is the behavior under test.
	err := client.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: testhelper.EID[externalapi.EntityId](fixtures.ContactErasableID)})
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, strings.NewReader("List-Unsubscribe=One-Click"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp := env.Serve(req)
	require.Equal(t, http.StatusNoContent, resp.Code)
	row, err := env.DB.Scoped(fixtures.InitechID).Unsubscribe().Query().Where(
		unsubscribe.Destination(fixtures.ContactErasableEmail), unsubscribes.FromSource(sendingsource.Broadcasts()),
	).Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, row.ContactID)
}

// The deliberate "unsubscribe from everything" invalidates a confirmation (ADR
// 0013): it deletes the derived Confirmation row so returning requires
// re-confirmation. A narrower per-source opt-out leaves the confirmation intact.
func TestUnsubscribeEverythingInvalidatesConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	tr := env.Tracker

	post := func(path string) {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil)
		env.Server.ServeHTTP(httptest.NewRecorder(), req)
	}

	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactLiamID)

	confExists := func() bool {
		ok, err := env.Unscoped.Confirmation.Query().Where(
			confirmation.WorkspaceID(fixtures.AcmeID),
			confirmation.DestinationEQ(c.Email.String()),
		).Exist(ctx)
		require.NoError(t, err)
		return ok
	}

	// A per-source (broadcasts) opt-out must NOT invalidate the confirmation.
	post(unsubPath(t, tr, linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Broadcasts(), Destination: c.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	}))
	assert.True(t, confExists(), "per-source opt-out leaves the confirmation")

	// The everything opt-out deletes the confirmation row.
	post(unsubPath(t, tr, linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Everything(), Destination: c.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	}))
	assert.False(t, confExists(), "everything opt-out invalidates the confirmation")
}

// The public /e/* endpoints record opens, clicks and unsubscribes against a
// per-recipient token and feed first-class engagement events.
func TestTrackingEndpoints(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	tr := env.Tracker

	// A recipient in fixture workspace Acme. Alice is not already
	// unsubscribed from broadcasts (bob is, in the fixtures).
	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	b := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastSentUntrackedID)
	rec := env.Unscoped.BroadcastRecipient.GetX(ctx, fixtures.BroadcastRecipientUntrackedID)

	token, err := tr.Token(env.Tracked(t, fixtures.OutboundMessageTrackingSampleID))
	require.NoError(t, err)

	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		return env.Serve(req)
	}
	post := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil)
		return env.Serve(req)
	}

	// Open: returns the pixel and records the open.
	resp := get("/e/o/" + token)
	assert.Equal(t, http.StatusOK, resp.Code)
	assert.Equal(t, "image/gif", resp.Header().Get("Content-Type"))

	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.NotNil(t, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageTrackingSampleID).OpenedAt)
	afterOpen := figures(t, env, b.ID)
	assert.Equal(t, 1, afterOpen.Opened)

	// Click: records the click and 302-redirects to the destination.
	clickLink, err := tr.ClickURL(env.Tracked(t, fixtures.OutboundMessageTrackingSampleID), "https://dest.test/x")
	require.NoError(t, err)
	_, clickToken, _ := strings.Cut(clickLink, "/e/c/")
	resp = get("/e/c/" + clickToken)
	assert.Equal(t, http.StatusFound, resp.Code)
	assert.Equal(t, "https://dest.test/x", resp.Header().Get("Location"))
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	assert.NotNil(t, env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageTrackingSampleID).ClickedAt)
	afterClick := figures(t, env, b.ID)
	assert.Equal(t, 1, afterClick.Clicked)

	// Unsubscribe (ADR 0012 / RFC 8058): the broadcast footer link is a
	// "broadcasts"-scoped token. GET is safe — it 303-redirects to the SPA confirm
	// page and records nothing (a link scanner's GET must not opt anyone out); only
	// POST performs the opt-out.
	uPath := unsubPath(t, tr, linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Broadcasts(), Destination: c.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID, BroadcastID: b.ID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID,
	})
	optedOut := func() bool {
		ok, err := env.Unscoped.Unsubscribe.Query().Where(
			unsubscribe.WorkspaceID(fixtures.AcmeID),
			unsubscribe.ChannelEQ(channels.Email),
			unsubscribe.DestinationEQ(c.Email.String()),
			unsubscribes.FromSource(sendingsource.Broadcasts()),
		).Exist(ctx)
		require.NoError(t, err)
		return ok
	}

	resp = get(uPath)
	assert.Equal(t, http.StatusSeeOther, resp.Code)
	assert.True(t, strings.HasPrefix(resp.Header().Get("Location"), env.AppURL+"/unsubscribe?"))
	assert.False(t, optedOut(), "GET records nothing")
	afterGet := figures(t, env, b.ID)
	assert.Equal(t, 0, afterGet.Unsubscribed)

	// POST performs the opt-out and queues attribution to the received message.
	resp = post(uPath)
	assert.Equal(t, http.StatusNoContent, resp.Code)
	assert.True(t, optedOut(), "POST writes a broadcasts-scoped opt-out")
	env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
	afterPost := figures(t, env, b.ID)
	assert.Equal(t, 1, afterPost.Unsubscribed)
	unsubscribedAt := env.Unscoped.BroadcastRecipient.GetX(ctx, rec.ID).UnsubscribedAt
	require.NotNil(t, unsubscribedAt, "the recipient records the unsubscribe")

	// A repeated POST (mailbox retry / double click) must not double-count.
	post(uPath)
	afterRepeat := figures(t, env, b.ID)
	assert.Equal(t, 1, afterRepeat.Unsubscribed)
	assert.True(t, unsubscribedAt.Equal(*env.Unscoped.BroadcastRecipient.GetX(ctx, rec.ID).UnsubscribedAt), "set once")

	// Each endpoint published an engagement event, which its consumers' jobs carry. Assert all
	// three events were published for this recipient (an open or a click names the address the
	// message went to, ADR 0120, and the unsubscribe the address it opts out: the Contact is theirs).
	forRecipient := lo.Filter(env.QueuedMessages(t), func(m testhelper.QueuedMessage, _ int) bool {
		return fmt.Sprint(m.Data["contactId"]) == strconv.FormatInt(c.ID, 10)
	})
	names := lo.Map(forRecipient, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.Name })
	assert.Contains(t, names, systemevent.EmailOpened)
	assert.Contains(t, names, systemevent.EmailClicked)
	assert.Contains(t, names, systemevent.EmailUnsubscribed)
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
	ctx := t.Context()
	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	path := unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: c.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID, OutboundMessageID: fixtures.OutboundMessageWelcomeID,
	})

	w := env.Serve(httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil))
	require.Equal(t, http.StatusNoContent, w.Code)

	read, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteContactConsentsGet(ctx, siteapi.SiteContactConsentsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: testhelper.EID[siteapi.EntityId](c.ID),
	})
	require.NoError(t, err)
	email, ok := lo.Find(read.Channels, func(e siteapi.ChannelConsent) bool { return e.Channel == siteapi.ChannelStateChannelEmail })
	require.True(t, ok)
	optOut, ok := lo.Find(email.OptOuts, func(o siteapi.StandingOptOut) bool {
		return o.SendingSource.Kind == siteapi.SendingSourceKindBroadcasts
	})
	require.True(t, ok, "the consent read lists the opt-out of Broadcasts")
	assert.Equal(t, siteapi.NewNilOptOutVia(siteapi.OptOutViaOneClick), optOut.Via)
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

	d, ok := lo.Find(env.QueuedDeliveries(t), func(d jobs.DeliverWebhookArgs) bool { return d.EndpointID == fixtures.WebhookUnsubscribingID })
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
	assert.Equal(t, automationrun.ProgressStateActive, env.Unscoped.AutomationRun.GetX(ctx, run.ID).ProgressState,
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

// Keyed Enrollments also stay active by default.
func TestUnsubscribeFromAKeyedAutomationKeepsEveryEnrollmentActive(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, unsubPath(t, env.Tracker, linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Automation(fixtures.AutomationOrderSeriesID), Destination: c.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	}), nil)
	resp := env.Serve(req)

	assert.Equal(t, http.StatusNoContent, resp.Code)
	for _, id := range []int64{fixtures.AutomationRunOrderSeriesAID, fixtures.AutomationRunOrderSeriesBID} {
		assert.Equal(t, automationrun.ProgressStateActive, env.Unscoped.AutomationRun.GetX(ctx, id).ProgressState, "the Enrollment %d stays active", id)
	}
}

// The confirm-page redirect carries an "unsubscribe from everything" escalation;
// following it lands on a confirm page with no further escalation, and POSTing
// both tokens records an everything-scoped opt-out alongside the source one — two
// scopes coexist.
func TestUnsubscribeEverythingEscalation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	tr := env.Tracker

	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		return env.Serve(req)
	}
	post := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, nil)
		return env.Serve(req)
	}

	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	b := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastSentID)

	// GET the source unsubscribe → confirm-page redirect carrying the escalation
	// URL in ?all=.
	srcPath := unsubPath(t, tr, linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Broadcasts(), Destination: c.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID, BroadcastID: b.ID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID,
	})
	resp := get(srcPath)
	require.Equal(t, http.StatusSeeOther, resp.Code)
	loc, err := url.Parse(resp.Header().Get("Location"))
	require.NoError(t, err)
	allURL := loc.Query().Get("all")
	require.NotEmpty(t, allURL, "confirm page offers an unsubscribe-from-everything link")

	// The escalation link is itself a GET /e/u/ confirm link; following it lands on
	// a confirm page that offers no further escalation.
	_, evToken, ok := strings.Cut(allURL, "/e/u/")
	require.True(t, ok)
	evPath := "/e/u/" + evToken
	resp = get(evPath)
	assert.Equal(t, http.StatusSeeOther, resp.Code)
	loc2, err := url.Parse(resp.Header().Get("Location"))
	require.NoError(t, err)
	assert.Empty(t, loc2.Query().Get("all"))

	// POST both tokens to perform both opt-outs.
	assert.Equal(t, http.StatusNoContent, post(srcPath).Code)
	assert.Equal(t, http.StatusNoContent, post(evPath).Code)

	// Both scopes now exist for the destination.
	for _, src := range []sendingsource.Source{sendingsource.Broadcasts(), sendingsource.Everything()} {
		exists, err := env.Unscoped.Unsubscribe.Query().Where(
			unsubscribe.WorkspaceID(fixtures.AcmeID),
			unsubscribe.DestinationEQ(c.Email.String()),
			unsubscribes.FromSource(src),
		).Exist(ctx)
		require.NoError(t, err)
		assert.Truef(t, exists, "scope %q opt-out recorded", src.String())
	}
}

// figures is the Broadcast's delivery figures, derived from its rows.
func figures(t *testing.T, env *testhelper.TestEnv, broadcastID int64) broadcasts.Stats {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	got, err := testhelper.Module[*broadcasts.Module](env).StatsOf(t.Context(), env.DB.Scoped(fixtures.AcmeID), broadcastID)
	require.NoError(t, err)
	return got[broadcastID]
}
