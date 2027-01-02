package outboundmessages

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/telegramrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/libs/sms"
)

// tokenAttempts bounds the draws of a short token that meets an existing one. At 64 random bits a
// second draw is already a freak, so exhausting them means the storage is failing.
const tokenAttempts = 4

// errTokensTaken: every draw of a short token met an existing one.
var errTokensTaken = errors.New("outboundmessages: every short token drawn was taken")

// ShortTokenLength is the length of a short link's token: 8 random bytes in URL-safe base64.
const ShortTokenLength = 11

// shortLinks turns the links of a rendered message (a Telegram message's links and buttons, an
// SMS's links) into short tracked links (ADR 0083): `https://<Tracking domain or Instance host>/c/<token>`,
// the token stored with the Outbound message and the URL it stands for. It runs during render,
// after the claim, so a retry of the same message finds its tokens again instead of minting new
// ones. With messageID 0 it is an SMS Test send's: the links have no message, so a click on one
// redirects and records nothing, and the Workspace's link of a URL serves every Test send of it.
type shortLinks struct {
	s         *scoped.Scoped
	tracker   *messagetoken.Tracker
	messageID int64
	// keep is a URL that stays as it is: the message's own unsubscribe link, whose click must not
	// count as engagement.
	keep string
	// tokens are the tokens of the message's links by URL, read on the first link.
	tokens map[string]string
}

// shortLinksOn is the rewriter of the links of one tracked message on tr's host, nil when there is
// no Tracker. An SMS Test send (messageID 0) gets the same form as a real send: what the author
// tests is what goes out.
func shortLinksOn(s *scoped.Scoped, tr *messagetoken.Tracker, messageID int64, keep string) *shortLinks {
	if tr == nil {
		return nil
	}
	return &shortLinks{s: s, tracker: tr, messageID: messageID, keep: keep}
}

// SMSLengthLimit is the longest text an SMS goes out as over any SMS Provider. The SMS
// counter flags a text over it, as the save refuses it.
func (m *Module) SMSLengthLimit() sms.Limit { return messaging.SMSMaxLength }

// ShortLinkLength is the length of a short tracked link of the Workspace, on its serving Tracking
// domain or the Instance's host: what the SMS counter counts each tracked link as. 0 when the
// Instance tracks no links (no Tracker).
func (m *Links) ShortLinkLength(ctx context.Context, s *scoped.Scoped) (int, error) {
	if m.tracker == nil {
		return 0, nil
	}
	tr, err := m.trackerFor(ctx, s)
	if err != nil {
		return 0, err
	}
	return shortLinkLength(tr), nil
}

// shortLinkLength is the length of a short link on tr's host.
func shortLinkLength(tr *messagetoken.Tracker) int {
	return len(tr.ShortURL(strings.Repeat("x", ShortTokenLength)))
}

// longestDestination is as long as a Destination of a text message is: a phone number of fifteen digits,
// or a Telegram user id, which has fewer.
const longestDestination = "+999999999999999"

// LongestUnsubscribeURL is an unsubscribe link of the Workspace on ch as long as one of its messages may
// have: nobody's, for a length check before any message is made (Content.CheckRendered). Empty without a
// Tracker, as the link of a send is.
func (m *Links) LongestUnsubscribeURL(ctx context.Context, s *scoped.Scoped, ch channels.Channel) (string, error) {
	if m.tracker == nil {
		return "", nil
	}
	tr, err := m.trackerFor(ctx, s)
	if err != nil {
		return "", err
	}
	target := linktarget.Unsubscribe{
		Channel: ch, Source: sendingsource.Topic(math.MaxInt64), Destination: longestDestination, WorkspaceID: s.WorkspaceID(),
		ContactID: math.MaxInt64, BroadcastID: math.MaxInt64, OutboundMessageID: math.MaxInt64,
	}
	return tr.UnsubscribeURL(target.ForMessage())
}

// ShortLinkLengths is ShortLinkLength of each Workspace in workspaceIDs, by Workspace id, whose
// serving Tracking domains it reads in one query.
func (m *Links) ShortLinkLengths(ctx context.Context, workspaceIDs []int64) (map[int64]int, error) {
	lengths := map[int64]int{}
	if m.tracker == nil {
		return lengths, nil
	}
	hosts, err := m.trackingDomains.ServingHosts(ctx, workspaceIDs)
	if err != nil {
		return nil, fmt.Errorf("tracking host: %w", err)
	}
	for _, id := range workspaceIDs {
		tr := m.tracker
		if host := hosts[id]; host != "" {
			tr = tr.OnHost(host)
		}
		lengths[id] = shortLinkLength(tr)
	}
	return lengths, nil
}

// text rewrites the href of every link of the rendered text.
func (l *shortLinks) text(ctx context.Context, markup string) (string, error) {
	if l == nil {
		return markup, nil
	}
	return telegramrender.RewriteLinks(markup, func(href string) (string, error) { return l.short(ctx, href) })
}

// buttons rewrites the URL of every link button.
func (l *shortLinks) buttons(ctx context.Context, buttons []messaging.TelegramButton) ([]messaging.TelegramButton, error) {
	if l == nil {
		return buttons, nil
	}
	out := make([]messaging.TelegramButton, len(buttons))
	for i, b := range buttons {
		url, err := l.short(ctx, b.URL)
		if err != nil {
			return nil, err
		}
		out[i] = messaging.TelegramButton{Label: b.Label, URL: url}
	}
	return out, nil
}

// short is the short link of url for this message: the one it already has, else a new one. A URL
// that is not absolute http(s) is left as it is.
func (l *shortLinks) short(ctx context.Context, url string) (string, error) {
	if l == nil || url == l.keep || !messagetoken.Trackable(url) {
		return url, nil
	}
	token, err := l.token(ctx, url)
	if err != nil {
		return "", fmt.Errorf("outbound: short link: %w", err)
	}
	return l.tracker.ShortURL(token), nil
}

// token is the token of the short link of url: the one there is, else a new one.
func (l *shortLinks) token(ctx context.Context, url string) (string, error) {
	// The Test send links belong to no message and are as many as the URLs ever tested, so only the
	// one of url is read.
	if l.messageID == 0 {
		row, err := l.s.TrackedLink().Query().
			Where(trackedlink.OutboundMessageIDIsNil(), trackedlink.URL(url)).
			First(ctx)
		if ent.IsNotFound(err) {
			return l.create(ctx, url)
		}
		if err != nil {
			return "", err
		}
		return row.Token, nil
	}
	if l.tokens == nil {
		rows, err := l.s.TrackedLink().Query().Where(trackedlink.OutboundMessageID(l.messageID)).All(ctx)
		if err != nil {
			return "", err
		}
		l.tokens = lo.SliceToMap(rows, func(r *ent.TrackedLink) (string, string) { return r.URL, r.Token })
	}
	if token, ok := l.tokens[url]; ok {
		return token, nil
	}
	token, err := l.create(ctx, url)
	if err != nil {
		return "", err
	}
	l.tokens[url] = token
	return token, nil
}

// create stores a new short link of url and returns its token.
func (l *shortLinks) create(ctx context.Context, url string) (string, error) {
	for range tokenAttempts {
		token := newShortToken()
		create := l.s.TrackedLink().Create().SetToken(token).SetURL(url)
		if l.messageID != 0 {
			create.SetOutboundMessageID(l.messageID)
		}
		// A token drawn twice inserts nothing, and the next attempt draws another.
		_, err := create.OnConflictColumns(trackedlink.FieldToken).DoNothing().ID(ctx)
		inserted, err := db.Inserted(err)
		if err != nil {
			return "", err
		}
		if inserted {
			return token, nil
		}
	}
	return "", errTokensTaken
}

// newShortToken is 8 random bytes in URL-safe base64 without padding: 11 characters. It returns
// no error: crypto/rand.Read never fails (the runtime aborts if the system source does).
func newShortToken() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
