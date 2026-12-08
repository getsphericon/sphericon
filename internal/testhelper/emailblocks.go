package testhelper

import (
	"encoding/json"
	"testing"

	"github.com/go-faster/jx"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// Blocks is a document of Email blocks (ADR 0218), written as the JSON array the editor stores, as
// the document of a surface's generated client ([]siteapi.EmailBlock, []externalapi.EmailBlock).
func Blocks[D ~[]B, B ~map[string]jx.Raw](tb testing.TB, doc string) D {
	tb.Helper()
	var raw []map[string]json.RawMessage
	if err := json.Unmarshal([]byte(doc), &raw); err != nil {
		tb.Fatalf("testhelper: the document is no array of blocks: %v", err)
	}
	blocks := make(D, len(raw))
	for i, block := range raw {
		blocks[i] = make(B, len(block))
		for key, value := range block {
			blocks[i][key] = jx.Raw(value)
		}
	}
	return blocks
}

// ParagraphBlocks is a document of one paragraph of text, as the JSON the editor stores.
func ParagraphBlocks(text string) string {
	quoted, err := json.Marshal(text)
	if err != nil {
		panic(err)
	}
	return `[{"type":"paragraph","content":[{"type":"text","text":` + string(quoted) + `,"styles":{}}]}]`
}

// SiteBlocks is a document of Email blocks as a /site write of a Template gives it.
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
	quoted, err := json.Marshal(text)
	if err != nil {
		panic(err)
	}
	return D{B{"type": jx.Raw(`"paragraph"`), "content": jx.Raw(`[{"type":"text","text":` + string(quoted) + `,"styles":{}}]`)}}
}

// SiteKitStyle is the message style a /site Brand kit gives a message written without one.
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
