package testhelper

import (
	"encoding/json"
	"testing"

	"github.com/go-faster/jx"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
)

// Blocks is a document of Email blocks (ADR 0218), written as the JSON array the editor stores, as
// the document of a surface's generated client ([]siteapi.EmailBlock, []externalapi.EmailBlock).
func Blocks[D ~[]B, B ~map[string]jx.Raw](tb testing.TB, doc string) D {
	tb.Helper()
	// convert.Blocks is nil only for a document that is empty or no array of blocks.
	blocks := convert.Blocks[D](json.RawMessage(doc))
	if blocks == nil {
		tb.Fatalf("testhelper: the document is no array of blocks: %s", doc)
	}
	return blocks
}

// ParagraphBlocks is a document of one paragraph of text, as the JSON the editor stores.
func ParagraphBlocks(text string) string {
	return paragraphOf([]any{map[string]any{"type": "text", "text": text, "styles": map[string]any{}}})
}

// VariableBlocks is a document of one paragraph: text, then each variable, a space between them.
func VariableBlocks(text string, names ...string) string {
	inline := []any{map[string]any{"type": "text", "text": text, "styles": map[string]any{}}}
	for i, name := range names {
		if i > 0 {
			inline = append(inline, map[string]any{"type": "text", "text": " ", "styles": map[string]any{}})
		}
		inline = append(inline, map[string]any{"type": "variable", "props": map[string]any{"name": name}})
	}
	return paragraphOf(inline)
}

// LinkBlocks is a document of one paragraph holding a link to href, whose Liquid runs at send.
func LinkBlocks(href string) string {
	label := map[string]any{"type": "text", "text": "Read", "styles": map[string]any{}}
	return paragraphOf([]any{map[string]any{"type": "link", "href": href, "content": []any{label}}})
}

func paragraphOf(inline []any) string {
	doc, err := json.Marshal([]any{map[string]any{"type": "paragraph", "content": inline}})
	if err != nil {
		panic(err)
	}
	return string(doc)
}

// SiteBlocks is a document of Email blocks as a /ui write of a Template gives it.
func SiteBlocks(tb testing.TB, doc string) siteapi.OptNilEmailBlockArray {
	tb.Helper()
	return siteapi.NewOptNilEmailBlockArray(Blocks[[]siteapi.EmailBlock](tb, doc))
}

// ExternalBlocks is a document of Email blocks as an /api write of an Automation's email step gives
// it.
func ExternalBlocks(tb testing.TB, doc string) externalapi.OptNilEmailBlockArray {
	tb.Helper()
	return externalapi.NewOptNilEmailBlockArray(Blocks[[]externalapi.EmailBlock](tb, doc))
}

// ParagraphDocument is a document of one paragraph of text (ParagraphBlocks) as a surface's
// generated client holds it, for a value made outside a test.
func ParagraphDocument[D ~[]B, B ~map[string]jx.Raw](text string) D {
	return convert.Blocks[D](json.RawMessage(ParagraphBlocks(text)))
}

// SiteKitStyle is the message style a /ui Brand kit gives a message written without one.
func SiteKitStyle(kit *siteapi.BrandKitResource) siteapi.MessageStyle {
	return siteapi.MessageStyle{
		BackgroundColor: siteapi.HexColor(kit.BackgroundColor), TextColor: siteapi.HexColor(kit.TextColor),
		AccentColor: siteapi.HexColor(kit.AccentColor), ButtonTextColor: siteapi.HexColor(kit.ButtonTextColor),
		HeadingFont: siteapi.FontFamily(kit.HeadingFont), BodyFont: siteapi.FontFamily(kit.BodyFont), ButtonRadius: kit.ButtonRadius,
	}
}

// ExternalKitStyle is the message style an /api Brand kit gives a message written without one.
func ExternalKitStyle(kit *externalapi.BrandKitResource) externalapi.MessageStyle {
	return externalapi.MessageStyle{
		BackgroundColor: externalapi.HexColor(kit.BackgroundColor), TextColor: externalapi.HexColor(kit.TextColor),
		AccentColor: externalapi.HexColor(kit.AccentColor), ButtonTextColor: externalapi.HexColor(kit.ButtonTextColor),
		HeadingFont: externalapi.FontFamily(kit.HeadingFont), BodyFont: externalapi.FontFamily(kit.BodyFont), ButtonRadius: kit.ButtonRadius,
	}
}
