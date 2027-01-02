// Package feedreader reads the feed a Broadcast series sends (ADR 0135): RSS, Atom or JSON Feed, at an
// address a Member gave, through the client that calls a Member's Webhooks, which reaches no private
// address. What a feed holds was written by a stranger, so it leaves here as plain text, http(s) URLs
// and the markup of an allowlist, and as nothing else.
package feedreader

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	stdhtml "html"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"github.com/mmcdole/gofeed"
	"github.com/mmcdole/gofeed/json"
	"github.com/samber/lo"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
)

// MaxBytes is how long a feed may be: one over it is not read.
const MaxBytes = 5 << 20

// MaxItems is how many items a feed may hold: a series remembers every one it has seen, so a feed of
// more is not read.
const MaxItems = 5000

// The longest texts of an item, in characters: the rest is cut, so one item never fills a message.
const (
	titleLimit   = 300
	summaryLimit = 1000
)

// Error is a feed that could not be read: the call failed, or what answered is no feed.
type Error struct{ cause error }

func (e *Error) Error() string { return "feedreader: the feed cannot be read: " + e.cause.Error() }

func (e *Error) Unwrap() error { return e.cause }

// ErrNotAFeed is an answer that is no RSS, Atom or JSON Feed.
var ErrNotAFeed = errors.New("not a feed")

// ErrTooManyItems is a feed of more than MaxItems.
var ErrTooManyItems = errors.New("too many items")

// Reader reads feeds.
type Reader struct{ client webhook.Doer }

// New builds the reader over the client that calls addresses Members give (webhook.NewClientAllowing).
func New(client webhook.Doer) *Reader { return &Reader{client: client} }

// Read is the items the feed at address holds now, the newest first: by their dates when every item has
// one, else in the feed's own order. An item with neither an id nor a link cannot be told from
// another and is left out, and so is a second item of one id. A feed that cannot be read is an *Error.
func (r *Reader) Read(ctx context.Context, address string) ([]feeditem.Item, error) {
	body, err := webhook.Get(ctx, r.client, address, map[string]string{
		"Accept":     "application/rss+xml, application/atom+xml, application/feed+json, application/xml;q=0.9, application/json;q=0.8, */*;q=0.1",
		"User-Agent": "Sphericon",
	}, MaxBytes)
	if ctx.Err() != nil {
		// The app is stopping, or the caller gave up: nothing is known of the feed.
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, &Error{cause: err}
	}
	parser := gofeed.NewParser()
	parser.JSONTranslator = jsonFeeds{}
	feed, err := parser.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, &Error{cause: fmt.Errorf("%w: %w", ErrNotAFeed, err)}
	}
	if len(feed.Items) > MaxItems {
		return nil, &Error{cause: ErrTooManyItems}
	}
	base, err := url.Parse(address)
	if err != nil {
		return nil, &Error{cause: err}
	}
	entries := slices.Clone(feed.Items)
	if lo.EveryBy(entries, func(e *gofeed.Item) bool { return e.PublishedParsed != nil }) {
		slices.SortStableFunc(entries, func(a, b *gofeed.Item) int { return b.PublishedParsed.Compare(*a.PublishedParsed) })
	}
	items := lo.FilterMap(entries, func(e *gofeed.Item, _ int) (feeditem.Item, bool) {
		item := itemOf(e, base)
		return item, item.ID != ""
	})
	return lo.UniqBy(items, func(i feeditem.Item) string { return i.ID }), nil
}

// itemOf is the feed's entry as it is sent, its addresses read against the feed's own.
func itemOf(e *gofeed.Item, base *url.URL) feeditem.Item {
	item := feeditem.Item{
		ID:          strings.TrimSpace(cmp.Or(e.GUID, e.Link)),
		Title:       cut(plain(e.Title), titleLimit),
		URL:         webURL(e.Link, base),
		ImageURL:    imageOf(e, base),
		PublishedAt: e.PublishedParsed,
	}
	written := cmp.Or(strings.TrimSpace(e.Description), e.Content)
	whole := plain(written)
	item.Summary = cut(whole, summaryLimit)
	safe, err := wellFormed(markup.Sanitize(written))
	if err != nil || item.Summary != whole {
		// Markup cut in the middle would leave its tags open: a summary that is cut is its text, and so is
		// one whose tags are nested too deep to read.
		safe = stdhtml.EscapeString(item.Summary)
	}
	item.SummaryHTML = strings.TrimSpace(safe)
	return item
}

// jsonFeeds reads a JSON Feed as the other formats are read, whose texts are HTML: the title, the summary
// and `content_text` of a JSON Feed are plain text, in which a `<` is a character.
type jsonFeeds struct{ gofeed.DefaultJSONTranslator }

func (t jsonFeeds) Translate(feed any) (*gofeed.Feed, error) {
	if read, ok := feed.(*json.Feed); ok {
		for _, item := range read.Items {
			item.Title = stdhtml.EscapeString(item.Title)
			item.Summary = stdhtml.EscapeString(item.Summary)
			item.ContentText = stdhtml.EscapeString(item.ContentText)
		}
	}
	return t.DefaultJSONTranslator.Translate(feed)
}

// imageOf is the picture of the entry: the one the feed names as its image, else the first picture
// attached to it.
func imageOf(e *gofeed.Item, base *url.URL) string {
	if e.Image != nil {
		if image := webURL(e.Image.URL, base); image != "" {
			return image
		}
	}
	for _, attached := range e.Enclosures {
		if strings.HasPrefix(attached.Type, "image/") {
			return webURL(attached.URL, base)
		}
	}
	return ""
}

// webURL is raw as an absolute http(s) URL, read against base, or empty when it is none.
func webURL(raw string, base *url.URL) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	ref, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	full := base.ResolveReference(ref)
	if full.Host == "" || full.Scheme != "http" && full.Scheme != "https" {
		return ""
	}
	return full.String()
}

var (
	// markup keeps the formatting a paragraph may hold, its links and its pictures. A dropped block
	// leaves a space, so its words do not run together. Attributes, and so scripts, styles and
	// tracking ids, are dropped but for those named.
	markup = markupPolicy()
	text   = bluemonday.StrictPolicy().AddSpaceWhenStrippingTag(true)
)

func markupPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("b", "strong", "i", "em", "u", "s", "code", "br")
	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("src", "alt").OnElements("img")
	p.AllowURLSchemes("http", "https")
	p.RequireParseableURLs(true)
	p.AddSpaceWhenStrippingTag(true)
	return p
}

// wellFormed is sanitized markup with every tag closed and nested as a browser reads it, so an item never
// runs into the next one, and without a picture whose address was dropped.
func wellFormed(fragment string) (string, error) {
	nodes, err := html.ParseFragment(strings.NewReader(fragment), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return "", err
	}
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	for _, n := range nodes {
		body.AppendChild(n)
	}
	for _, n := range slices.Collect(body.Descendants()) {
		if n.DataAtom == atom.Img && !lo.ContainsBy(n.Attr, func(a html.Attribute) bool { return a.Key == "src" }) {
			n.Parent.RemoveChild(n)
		}
	}
	var b strings.Builder
	for n := range body.ChildNodes() {
		if err := html.Render(&b, n); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}

// plain is the text of a fragment of HTML on one line: its tags dropped, its entities read.
func plain(fragment string) string {
	return strings.Join(strings.Fields(stdhtml.UnescapeString(text.Sanitize(fragment))), " ")
}

// cut is s within limit characters, ending in an ellipsis when something was cut.
func cut(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:limit-1])) + "…"
}
