// Package feeditem is an item of the feed a Broadcast series sends (ADR 0135): what the reader of a
// feed makes of it, and what the Broadcast made at an occurrence keeps. It is a leaf, so the ent schema
// types its column with it.
package feeditem

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Item is one item of a feed, already safe to send: every text of it is plain, never markup and never
// template, except SummaryHTML.
type Item struct {
	// ID is what tells the item from the others of its feed: its own id, else its link.
	ID    string `json:"id"`
	Title string `json:"title"`
	// URL is the page of the item, an http(s) URL; empty when the feed gives none.
	URL     string `json:"url,omitempty"`
	Summary string `json:"summary,omitempty"`
	// SummaryHTML is the summary as markup for an email: the formatting, links and pictures of the
	// feed's own HTML that the reader's allowlist keeps, every other tag dropped.
	SummaryHTML string     `json:"summaryHtml,omitempty"`
	ImageURL    string     `json:"imageUrl,omitempty"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
}

// SeenKey is the item under which a series remembers that it has seen it, in the feed at url: a fixed
// length, whatever the feed puts in an id. Another feed's item of the same id has another key.
func (i Item) SeenKey(url string) string {
	sum := sha256.Sum256([]byte(url + "\n" + i.ID))
	return hex.EncodeToString(sum[:])
}

// Digest is what the Broadcast made at an occurrence keeps of the feed: the items it carries, newest
// first, and their list as its Channel shows it, rendered once (ADR 0135).
type Digest struct {
	Items []Item `json:"items"`
	List  string `json:"list"`
}
