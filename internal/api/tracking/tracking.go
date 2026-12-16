// Package tracking serves the public links of the messages sphericon sends, a driver beside the
// API surfaces (ADR 0111):
//
//	GET  /e/o/{token}       — open pixel:       record open, return a 1x1 gif
//	GET  /e/c/{token}       — click:            record click, 302 to the URL the token signs
//	GET  /e/u/{token}       — unsubscribe confirm: render the SPA page, record nothing (an inert
//	                          token, a Test send's, redirects to the page marked `test`, ADR 0256)
//	POST /e/u/{token}       — unsubscribe perform: opt the destination out of the scope
//	GET  /e/confirm/{token} — double opt-in confirm: render the SPA page, record nothing
//	GET  /c/{token}         — short tracked link of a Telegram message or an SMS (ADR 0083): record
//	                          the click, 302 to the URL stored with the token; unknown token: 404;
//	                          a Test send's link (no message): 302, nothing recorded
//
// GET on the unsubscribe and confirm links is safe (ADR 0012 / RFC 8058, ADR 0013): it only
// redirects to the confirmation page, so link scanners and security proxies that GET every URL
// cannot unsubscribe or confirm anyone. The state change happens only on POST. Unsubscribe keeps
// POST /e/u/{token} here because it is the target of the mailbox one-click POST (RFC 8058); every
// other POST, from the pages' buttons, goes through the site API (POST /site/unsubscribes/{token},
// /site/confirmations/{token}), so the SPA stays on the generated client. Confirmation tokens
// additionally expire (~7 days).
//
// Tracking never refuses a recipient (ADR 0025): over the per-IP tracking guard an open still
// returns the pixel and a click still redirects, only the recording is skipped. Unsubscribe is not
// rate limited at all. Its token must authenticate.
//
// An open or a click is recorded by the Outbound message's engagement (ADR 0053): opens always
// return the pixel, even on a bad token, so the image never leaks whether a token is valid. On a
// Tracking host (ADR 0038) a link of another Workspace is not found.
package tracking

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// pixelGIF is a 1x1 transparent GIF served by the open-tracking endpoint.
var pixelGIF = []byte{
	0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00, 0x01, 0x00, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00,
	0xff, 0xff, 0xff, 0x21, 0xf9, 0x04, 0x01, 0x00, 0x00, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0x00,
	0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x01, 0x44, 0x00, 0x3b,
}

// Deps is what the links are served with.
type Deps struct {
	Engagement *engagement.Recorder
	// Tracker decodes the unsubscribe and confirmation tokens and builds their links.
	Tracker     *messagetoken.Tracker
	Unsubscribe *unsubscriberecording.UseCase
	// Workspaces builds the scope a sealed unsubscribe link names.
	Workspaces *workspaces.Module
	// Topics names the Topic a link opts out of on its confirmation page (ADR 0276).
	Topics *topics.Module
	// Limiter is the per-IP tracking guard (ADR 0025).
	Limiter *ratelimit.Limiter
	// AppURL is the Instance's own address, where the SPA's confirmation pages are.
	AppURL origin.Origin
}

// New is the handler of the links (`/e/` and `/c/`).
func New(d Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc(paths.OpenEndpoint.Pattern(http.MethodGet), func(w http.ResponseWriter, r *http.Request) {
		err := d.Engagement.Open(r.Context(), r.PathValue("token"), hit(r, d.Limiter))
		switch {
		case errors.Is(err, engagement.ErrNotFound):
			http.NotFound(w, r)
			return
		case err != nil && !errors.Is(err, engagement.ErrInvalidToken):
			// The pixel is answered all the same: an open the Recorder could not check records
			// nothing, and the image shows nothing of the message.
			slog.ErrorContext(r.Context(), "tracking: open lookup failed", "err", err)
		}
		w.Header().Set("Content-Type", "image/gif")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		_, _ = w.Write(pixelGIF)
	})

	mux.HandleFunc(paths.ClickEndpoint.Pattern(http.MethodGet), func(w http.ResponseWriter, r *http.Request) {
		dest, err := d.Engagement.Click(r.Context(), r.PathValue("token"), hit(r, d.Limiter))
		switch {
		case errors.Is(err, engagement.ErrInvalidToken):
			http.Error(w, "invalid token", http.StatusBadRequest)
		case errors.Is(err, engagement.ErrNotFound):
			http.NotFound(w, r)
		case err != nil:
			slog.ErrorContext(r.Context(), "tracking: click lookup failed", "err", err)
			http.Error(w, "lookup failed", http.StatusInternalServerError)
		default:
			http.Redirect(w, r, dest, http.StatusFound)
		}
	})

	mux.HandleFunc(paths.ShortLinkEndpoint.Pattern(http.MethodGet), func(w http.ResponseWriter, r *http.Request) {
		dest, err := d.Engagement.ShortLink(r.Context(), r.PathValue("token"), hit(r, d.Limiter))
		switch {
		case errors.Is(err, engagement.ErrNotFound):
			http.NotFound(w, r)
		case err != nil:
			slog.ErrorContext(r.Context(), "tracking: short link lookup failed", "err", err)
			http.Error(w, "lookup failed", http.StatusInternalServerError)
		default:
			http.Redirect(w, r, dest, http.StatusFound)
		}
	})

	mux.HandleFunc(paths.UnsubscribeEndpoint.Pattern(http.MethodGet), func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.PathValue("token")
		link, err := d.Tracker.ReadUnsub(tokenStr)
		if err != nil {
			http.Error(w, "invalid token", http.StatusBadRequest)
			return
		}
		if !onHost(r, link.WorkspaceID) {
			http.NotFound(w, r)
			return
		}
		if link.Inert {
			// A Test send's or a Preview's link (ADR 0256): the page says it was a test.
			http.Redirect(w, r, pagelinks.Unsubscribe().With(url.Values{"token": {tokenStr}, "test": {"true"}}).On(d.AppURL), http.StatusSeeOther)
			return
		}
		target := link.Target
		// Safe method: record nothing, render the SPA confirmation page. The page's
		// button performs the opt-out through the site API (`link`). For a per-source
		// opt-out we pass the deliberate "unsubscribe from everything" escalation link
		// so the page can offer it (a click, never an auto-fired request).
		http.Redirect(w, r, confirmRedirect(d.Tracker, d.AppURL, tokenStr, target, d.topicName(r.Context(), target)), http.StatusSeeOther)
	})

	mux.HandleFunc(paths.UnsubscribeEndpoint.Pattern(http.MethodPost), func(w http.ResponseWriter, r *http.Request) {
		link, err := d.Tracker.ReadUnsub(r.PathValue("token"))
		if err != nil {
			http.Error(w, "invalid token", http.StatusBadRequest)
			return
		}
		if !onHost(r, link.WorkspaceID) {
			http.NotFound(w, r)
			return
		}
		// Performs the opt-out — the target of the mailbox provider's one-click POST
		// (List-Unsubscribe=One-Click body), recorded `one_click`; a test link, a Test send's or a
		// Preview's (ADR 0256), is answered as a live one and records nothing. The confirm page's button
		// performs it through the site API instead, recorded `link`. No page is returned.
		if err := d.Unsubscribe.RecordUnsubOneClick(r.Context(), d.Workspaces.LinkScope(link.WorkspaceID), link); err != nil {
			slog.ErrorContext(r.Context(), "tracking: unsubscribe failed", "workspace_id", link.WorkspaceID, "contact_id", link.Target.ContactID, "source", link.Target.Source.String(), "err", err)
			// Not a 204: a mailbox provider must see the failure and retry, and a
			// person must not be told they are unsubscribed when nothing was recorded.
			http.Error(w, "unsubscribe failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc(paths.ConfirmEndpoint.Pattern(http.MethodGet), func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.PathValue("token")
		// An expired link still names its Workspace and Contact: its page reads that it expired and
		// offers a new one (ADR 0013).
		target, _, err := d.Tracker.DecodeConfirmLink(tokenStr)
		if err == nil && !onHost(r, target.WorkspaceID) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			// Not a link of ours: the page, with no token, says the link leads nowhere.
			http.Redirect(w, r, pagelinks.Confirm().On(d.AppURL), http.StatusSeeOther)
			return
		}
		// Safe method: record nothing, render the SPA confirmation page. The page's
		// button performs the confirmation through the site API, or, for an expired link,
		// asks for a new one.
		http.Redirect(w, r, pagelinks.Confirm().With(url.Values{"token": {tokenStr}}).On(d.AppURL), http.StatusSeeOther)
	})

	return mux
}

// hit is the request as the engagement reads it: its user-agent and client address, the Tracking
// host it came in on, and the per-IP tracking guard that says whether it may be recorded
// (ADR 0025).
func hit(r *http.Request, limiter *ratelimit.Limiter) engagement.Hit {
	ctx := r.Context()
	return engagement.Hit{
		UserAgent: clientip.UserAgentFromContext(ctx),
		Address:   clientip.FromContext(ctx),
		Host:      auth.HostWorkspace(ctx),
		MayRecord: func() bool { return limiter.RecordsTracking(r) },
	}
}

// onHost reports whether a request may act on workspaceID: always on the Instance's own host, and
// on a Tracking host only for that host's Workspace (ADR 0038).
func onHost(r *http.Request, workspaceID int64) bool {
	host := auth.HostWorkspace(r.Context())
	return host == 0 || host == workspaceID
}

// confirmRedirect is the absolute SPA confirmation URL (on the Instance's own host, so a Tracking
// host's visitor lands where the SPA is) the GET handler redirects to. It carries the token so the
// page's button can POST it back, the Channel the link came on so the page speaks of emails, texts
// or Telegram messages, and for a per-source opt-out the everything-scoped escalation URL (built
// from the same destination) so the page can offer it after confirming.
//
// topic is the name of the Topic the link leaves, "" for a link of no Topic: the page says it, since the
// first action of the page leaves the Topic, and the everything-scoped escalation stays one click
// further (ADR 0276).
func confirmRedirect(tracker *messagetoken.Tracker, app origin.Origin, tokenStr string, target linktarget.Unsubscribe, topic string) string {
	page := pagelinks.Unsubscribe().With(url.Values{"token": {tokenStr}, "channel": {string(target.Channel)}})
	if topic != "" {
		page = page.With(url.Values{"topic": {topic}})
	}
	if target.Source == sendingsource.Everything() {
		return page.On(app)
	}
	allURL, err := tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel:     target.Channel,
		Source:      sendingsource.Everything(),
		Destination: target.Destination,
		WorkspaceID: target.WorkspaceID,
		ContactID:   target.ContactID,
		// The same email's link: opting out of everything from it is about that message too.
		OutboundMessageID: target.OutboundMessageID,
	})
	if err != nil {
		return page.On(app)
	}
	return page.With(url.Values{"all": {allURL}}).On(app)
}

// topicName is the name of the Topic the link leaves, archived or not, "" for a link of no Topic or
// one whose Topic cannot be read: the page then speaks of the sender, as for a link of no Topic.
func (d Deps) topicName(ctx context.Context, target linktarget.Unsubscribe) string {
	id, isTopic := target.Source.TopicID()
	if !isTopic || d.Topics == nil {
		return ""
	}
	t, err := d.Topics.Get(ctx, d.Workspaces.LinkScope(target.WorkspaceID), id)
	if err != nil {
		return ""
	}
	return t.Name
}
