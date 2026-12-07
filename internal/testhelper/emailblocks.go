package testhelper

import (
	"encoding/json"
	"testing"

	"github.com/go-faster/jx"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// Blocks is a document of Email blocks (ADR 0218), written as the JSON array the editor stores, as
// the document of a surface's generated client (siteapi.EmailDocument, externalapi.EmailDocument).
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
func SiteBlocks(tb testing.TB, doc string) siteapi.OptNilEmailDocument {
	tb.Helper()
	return siteapi.NewOptNilEmailDocument(Blocks[siteapi.EmailDocument](tb, doc))
}
