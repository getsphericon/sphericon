// Package messagetoken mints and verifies the Message tokens (GLOSSARY) the email
// open/click/unsubscribe endpoints read, and rewrites an email's HTML to route
// links through the click tracker and embed the open pixel + unsubscribe footer.
// An open or click token names the Outbound message (ADR 0053), whatever surface sent it.
//
// Open and click tokens are signed JWTs (HS256). Live unsubscribe and confirmation tokens
// seal the recipient’s Destination under the Instance’s Tink keyset (ADR 0279).
package messagetoken

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/origin"

	"github.com/golang-jwt/jwt/v5"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
)

// Tracker mints recipient tokens and builds tracking URLs on base.
type Tracker struct {
	cipher *secrets.Cipher
	secret []byte
	// now is the Instance clock a confirmation link expires by.
	now func() time.Time
	// verifyWith are the secondary secrets (a JWT secret rotation in progress): a token that
	// does not verify under secret is checked against each, so links already mailed keep working.
	verifyWith [][]byte
	base       origin.Origin
}

// New builds a Tracker. base is the public origin (e.g. https://sphericon.localhost). now is the
// Instance clock a confirmation link expires by.
func New(cipher *secrets.Cipher, secret string, base origin.Origin, now func() time.Time, verifyWith ...string) *Tracker {
	t := &Tracker{cipher: cipher, secret: []byte(secret), now: now, base: base}
	for _, v := range verifyWith {
		t.verifyWith = append(t.verifyWith, []byte(v))
	}
	return t
}

// Origin is the public origin the Tracker builds its links on, without a trailing slash.
func (t *Tracker) Origin() string { return t.base.String() }

// OnHost returns a Tracker that shares the same keys but builds every link on
// https://<host>, the Tracking domain of one message's Sending domain (ADR 0038).
func (t *Tracker) OnHost(host string) *Tracker {
	on := *t
	on.base = origin.HTTPS(host)
	return &on
}

// The tokens' claims are typed: an id travels as its public form (publicid), since a token is
// signed, not encrypted, and every recipient of a link can read it.
type messageClaims struct {
	jwt.RegisteredClaims

	WorkspaceID int64 `json:"ws,string"`
	MessageID   int64 `json:"mid,string"`
}

// Message is the Outbound message an open or a click token names, with its Workspace: a Tracking
// host refuses another Workspace's token by the claim alone, without reading the message (ADR
// 0038).
type Message struct {
	WorkspaceID, ID int64
}

// clickClaims bind one link of one Outbound message: the destination is signed, so a click URL
// cannot be pointed anywhere the sender did not put it.
type clickClaims struct {
	jwt.RegisteredClaims

	WorkspaceID int64  `json:"ws,string"`
	MessageID   int64  `json:"mid,string"`
	Destination string `json:"dest"`
}

func (t *Tracker) sign(claims jwt.Claims) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
}

func (t *Tracker) parse(token string, claims jwt.Claims, opts ...jwt.ParserOption) error {
	opts = append([]jwt.ParserOption{jwt.WithValidMethods([]string{"HS256"}), jwt.WithTimeFunc(t.now)}, opts...)
	var err error
	for _, secret := range append([][]byte{t.secret}, t.verifyWith...) {
		if _, err = jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return secret, nil }, opts...); err == nil {
			return nil
		}
	}
	return err
}

// Token mints a signed token naming an Outbound message (open pixel).
func (t *Tracker) Token(m Message) (string, error) {
	return t.sign(&messageClaims{WorkspaceID: m.WorkspaceID, MessageID: m.ID})
}

// Decode validates an open token and returns the Outbound message it names. A click token
// carries a destination and is refused: each link kind has its own token.
func (t *Tracker) Decode(token string) (Message, error) {
	var c clickClaims
	if err := t.parse(token, &c); err != nil {
		return Message{}, err
	}
	if c.MessageID == 0 || c.WorkspaceID == 0 {
		return Message{}, errors.New("tracking: missing mid or ws claim")
	}
	if c.Destination != "" {
		return Message{}, errors.New("tracking: a click token is not an open token")
	}
	return Message{WorkspaceID: c.WorkspaceID, ID: c.MessageID}, nil
}

// clickToken mints a signed token for one link of an Outbound message.
func (t *Tracker) clickToken(m Message, dest string) (string, error) {
	return t.sign(&clickClaims{WorkspaceID: m.WorkspaceID, MessageID: m.ID, Destination: dest})
}

// DecodeClick validates a click token and returns the Outbound message it names and the
// destination it carries. An open token (pixel) has no destination and is refused, as is any
// destination that is not an absolute http(s) URL.
func (t *Tracker) DecodeClick(token string) (Message, string, error) {
	var c clickClaims
	if err := t.parse(token, &c); err != nil {
		return Message{}, "", err
	}
	if c.MessageID == 0 || c.WorkspaceID == 0 {
		return Message{}, "", errors.New("tracking: missing mid or ws claim")
	}
	if !Trackable(c.Destination) {
		return Message{}, "", errors.New("tracking: missing or invalid dest claim")
	}
	return Message{WorkspaceID: c.WorkspaceID, ID: c.MessageID}, c.Destination, nil
}

// LinkIdentityParam is the query parameter a Link identity token travels in on the destination of a
// tracked link (ADR 0160); the tracker (packages/analytics) reads the same name.
const LinkIdentityParam = "sph_lit"

// LinkIdentityTTL is how long after its message's send a Link identity token binds (ADR 0160).
const LinkIdentityTTL = 7 * 24 * time.Hour

// linkIdentityAudience is the audience of a Link identity token and of no other link token: an
// unsubscribe or a confirmation token names a Contact too, and is never read as one.
const linkIdentityAudience = "link-identity"

// LinkIdentity is what a Link identity token names (ADR 0160): the recipient's Contact in its
// Workspace, and no message.
type LinkIdentity struct {
	WorkspaceID, ContactID int64
}

type linkIdentityClaims struct {
	jwt.RegisteredClaims

	WorkspaceID int64 `json:"ws,string"`
	ContactID   int64 `json:"cid,string"`
}

// LinkIdentityToken mints the Link identity token of id for a message sent at sentAt: it expires
// LinkIdentityTTL after the send.
func (t *Tracker) LinkIdentityToken(id LinkIdentity, sentAt time.Time) (string, error) {
	return t.sign(&linkIdentityClaims{
		Audience:    jwt.ClaimStrings{linkIdentityAudience},
		ExpiresAt:   jwt.NewNumericDate(sentAt.Add(LinkIdentityTTL)),
		WorkspaceID: id.WorkspaceID,
		ContactID:   id.ContactID,
	})
}

// DecodeLinkIdentity validates a Link identity token and returns what it names. A token of another
// kind (no audience of its own), one past its exp or without one, or one that names no Workspace or
// no Contact is ErrLinkInvalid.
func (t *Tracker) DecodeLinkIdentity(token string) (LinkIdentity, error) {
	var c linkIdentityClaims
	if err := t.parse(token, &c, jwt.WithAudience(linkIdentityAudience), jwt.WithExpirationRequired()); err != nil {
		return LinkIdentity{}, fmt.Errorf("%w: %w", ErrLinkInvalid, err)
	}
	if c.WorkspaceID == 0 || c.ContactID == 0 {
		return LinkIdentity{}, ErrLinkInvalid.With("missing ws or cid claim")
	}
	return LinkIdentity{WorkspaceID: c.WorkspaceID, ContactID: c.ContactID}, nil
}

// WithLinkIdentity is dest with the Link identity token of id added as LinkIdentityParam (ADR 0160)
// when dest is an https link to one of hosts (normalized as domainname does, matched exactly) and
// the message, sent at sentAt, went out less than LinkIdentityTTL ago; otherwise dest as it is. The
// token joins dest's query and leaves the rest of dest as written, its fragment included.
func (t *Tracker) WithLinkIdentity(dest string, id LinkIdentity, sentAt time.Time, hosts []string) (string, error) {
	host, ok := httpsHost(dest)
	if !ok || !slices.Contains(hosts, host) || !t.now().Before(sentAt.Add(LinkIdentityTTL)) {
		return dest, nil
	}
	token, err := t.LinkIdentityToken(id, sentAt)
	if err != nil {
		return dest, err
	}
	link, fragment, hasFragment := strings.Cut(dest, "#")
	switch {
	case !strings.Contains(link, "?"):
		link += "?"
	case !strings.HasSuffix(link, "?") && !strings.HasSuffix(link, "&"):
		link += "&"
	}
	link += LinkIdentityParam + "=" + token
	if hasFragment {
		link += "#" + fragment
	}
	return link, nil
}

// httpsHost is the host of an https link, normalized as domainname does; ok is false for a link
// that does not parse, is not https or names no domain.
func httpsHost(link string) (host string, ok bool) {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" {
		return "", false
	}
	return domainname.Normalize(u.Hostname())
}

// OpenURL is the 1x1 pixel URL that records an open.
func (t *Tracker) OpenURL(token string) string {
	return paths.OpenEndpoint.Link(token).On(t.base)
}

// ClickURL wraps a destination link so a click is recorded before redirecting. The
// destination travels inside the signed token, never as a bare parameter.
func (t *Tracker) ClickURL(m Message, dest string) (string, error) {
	token, err := t.clickToken(m, dest)
	if err != nil {
		return "", err
	}
	return paths.ClickEndpoint.Link(token).On(t.base), nil
}

// ShortURL is the short tracked link of a Telegram message's link or button (ADR 0083): the token
// names the URL stored with the Outbound message, so nothing of the destination travels in it.
func (t *Tracker) ShortURL(token string) string {
	return paths.ShortLinkEndpoint.Link(token).On(t.base)
}

// UnsubscribeURL is the public link that records the scoped opt-out in target.
func (t *Tracker) UnsubscribeURL(target linktarget.Unsubscribe) (string, error) {
	token, err := t.unsubToken(target)
	if err != nil {
		return "", err
	}
	return paths.UnsubscribeEndpoint.Link(token).On(t.base), nil
}

// ConfirmURL is the public double-opt-in link (ADR 0013). Like UnsubscribeURL the
// GET is safe: it renders the SPA confirmation page, and the confirmation is
// recorded only when the recipient POSTs back (scanner-safe, deliberate consent).
func (t *Tracker) ConfirmURL(target linktarget.Confirmation) (string, error) {
	token, err := t.confirmToken(target)
	if err != nil {
		return "", err
	}
	return paths.ConfirmEndpoint.Link(token).On(t.base), nil
}

// Instrument routes a body's http(s) links through the click tracker (mid token) and appends
// the open pixel, nothing else: a Transactional send that asks for tracking uses it as is. A link
// to one of the URLs in keep is left as it is: a marketing message's own unsubscribe link is the
// Preference page's, never a click to count. On a tokenizer error it falls back to the original
// body plus the pixel, so a send is never blocked by odd markup.
func (t *Tracker) Instrument(body string, m Message, keep ...string) (string, error) {
	token, err := t.Token(m)
	if err != nil {
		return body, err
	}
	return t.instrument(body, t.OpenURL(token), func(dest string) (string, error) { return t.ClickURL(m, dest) }, keep), nil
}

// instrument wraps the links of body with wrap, except those in keep, and appends the pixel at
// openURL. A body whose markup cannot be tokenized keeps its links as written.
func (t *Tracker) instrument(body, openURL string, wrap func(dest string) (string, error), keep []string) string {
	rewritten, err := t.rewriteLinks(body, wrap, keep)
	if err != nil {
		rewritten = body
	}
	return rewritten + fmt.Sprintf(`<img src="%s" width="1" height="1" alt="" style="display:none">`, openURL)
}

// rewriteLinks routes the href of every <a> start tag through the click tracker. Only a tag whose
// href it changes is serialized again; every other token goes out as its raw bytes, so the body
// stays as it was written (ADR 0118): a token serialized again would escape the raw text of
// <style> and <script> ('Arial' to &#39;Arial&#39;) and turn entities into characters.
func (t *Tracker) rewriteLinks(body string, wrap func(dest string) (string, error), keep []string) (string, error) {
	z := html.NewTokenizer(strings.NewReader(body))
	var sb strings.Builder
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			if errors.Is(z.Err(), io.EOF) {
				return sb.String(), nil
			}
			return "", z.Err()
		}
		if tt != html.StartTagToken {
			sb.Write(z.Raw())
			continue
		}
		raw := string(z.Raw())
		tok := z.Token()
		tracked := false
		if tok.DataAtom == atom.A {
			for i, a := range tok.Attr {
				if a.Key == "href" && Trackable(a.Val) && !slices.Contains(keep, a.Val) {
					link, err := wrap(a.Val)
					if err != nil {
						return "", err
					}
					tok.Attr[i].Val = link
					tracked = true
				}
			}
		}
		if tracked {
			sb.WriteString(tok.String())
		} else {
			sb.WriteString(raw)
		}
	}
}

// Trackable reports whether a link should be routed through the click tracker.
// Only absolute http(s) links are wrapped; mailto/tel/anchors are left alone.
func Trackable(href string) bool {
	return strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://")
}
