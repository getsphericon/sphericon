// Package feedlist is how the items of a feed stand in a message of a Broadcast series (ADR 0135): the
// list of them each Channel shows, and the merge tags its author writes them with. A feed's text was
// written by a stranger: the list escapes it, and a merge tag prints it as a value, so no tag or markup
// of a feed is ever one of the message's.
package feedlist

import (
	"cmp"
	"html"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// Root is the merge tag an author writes the feed under: `{{ feed.list }}`, `{{ feed.items.first.title }}`.
const Root = "feed"

// Render is the list of the items on the Channel, newest first, as it is kept with the Broadcast: on
// email each title, linked, with its picture and summary; on Telegram each title, linked; on SMS each
// title and address on lines of their own; on WhatsApp, whose values take no line break, all on one.
func Render(channel channels.Channel, items []feeditem.Item) feeditem.Digest {
	digest := feeditem.Digest{Items: items}
	switch channel {
	case channels.Email:
		digest.List = strings.Join(lo.Map(items, func(i feeditem.Item, _ int) string { return emailItem(i) }), "<br><br>")
	case channels.Telegram:
		digest.List = strings.Join(lo.Map(items, func(i feeditem.Item, _ int) string { return linkedTitle(i) }), "\n\n")
	case channels.SMS:
		digest.List = strings.Join(lo.Map(items, func(i feeditem.Item, _ int) string { return written(i, "\n") }), "\n\n")
	case channels.WhatsApp:
		digest.List = strings.Join(lo.Map(items, func(i feeditem.Item, _ int) string { return written(i, " ") }), "; ")
	}
	return digest
}

// Bindings are the merge tags of the digest for a message on the Channel. The list of an email and of
// a Telegram message is markup of Render's own making; every other value is plain text, which the
// message escapes as it writes it.
func Bindings(channel channels.Channel, digest feeditem.Digest) map[string]any {
	var list any = digest.List
	switch channel {
	case channels.Email, channels.Telegram:
		list = liquid.Raw(digest.List)
	case channels.SMS, channels.WhatsApp:
	}
	return map[string]any{Root: map[string]any{
		"list":  list,
		"count": len(digest.Items),
		"items": lo.Map(digest.Items, func(i feeditem.Item, _ int) any { return itemBindings(i) }),
	}}
}

// itemBindings are the merge tags of an item: `published_at` is none on an item its feed gives no date.
func itemBindings(i feeditem.Item) map[string]any {
	tags := map[string]any{"title": i.Title, "url": i.URL, "summary": i.Summary, "image_url": i.ImageURL}
	if i.PublishedAt != nil {
		tags["published_at"] = i.PublishedAt.Format(time.RFC3339)
	}
	return tags
}

// emailItem is an item in a paragraph of an email: inline markup only.
func emailItem(i feeditem.Item) string {
	parts := make([]string, 0, 3)
	if i.ImageURL != "" && !strings.Contains(i.SummaryHTML, "<img") {
		parts = append(parts, `<img src="`+html.EscapeString(i.ImageURL)+`" alt="" style="max-width:100%;height:auto">`)
	}
	parts = append(parts, linkedTitle(i))
	if i.SummaryHTML != "" {
		parts = append(parts, i.SummaryHTML)
	}
	return strings.Join(parts, "<br>")
}

// linkedTitle is the item's title in bold, linked to its page when it has one.
func linkedTitle(i feeditem.Item) string {
	title := "<b>" + html.EscapeString(cmp.Or(i.Title, i.URL)) + "</b>"
	if i.URL == "" {
		return title
	}
	return `<a href="` + html.EscapeString(i.URL) + `">` + title + "</a>"
}

// written is the item's title and the address of its page, either of which it may lack.
func written(i feeditem.Item, between string) string {
	return strings.Join(lo.Compact([]string{i.Title, i.URL}), between)
}
