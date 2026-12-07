package testhelper

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/go-faster/jx"

	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
)

// RendererEnv set to "goja" makes Renderer the real one: the nightly suite runs the save paths
// through the editor's own export, which a pull request leaves to internal/kernel/emaildoc and
// internal/kernel/emailrender.
const RendererEnv = "SPHERICON_TEST_EMAIL_RENDERER"

var (
	fakeRenderer = sync.OnceValue(func() *emaildoc.Renderer {
		return emaildoc.New(emaildoc.WithEngine(fakeEmailEngine{}))
	})
	realRenderer = sync.OnceValue(func() *emaildoc.Renderer { return emaildoc.New() })
)

// Renderer is the document renderer of the test process's save paths. A runtime takes seconds to
// start, many more on a busy machine, so it is a fake that exports a document's text as paragraphs:
// our own checks still run, the editor's schema check and export do not. RendererEnv=goja makes
// it the real one.
func Renderer() *emaildoc.Renderer {
	if os.Getenv(RendererEnv) == "goja" {
		return realRenderer()
	}
	return fakeRenderer()
}

// SetupWithTheEditorsExport is a test environment whose save paths and lint render a document with
// the editor's own export (RendererEnv): for a test of what the export makes of a document, or one
// that saves a fixture's document again and expects the fixture's body, which that export rendered.
func SetupWithTheEditorsExport(t *testing.T, opts ...Option) *TestEnv {
	t.Helper()
	t.Setenv(RendererEnv, "goja")
	return Setup(t, opts...)
}

// RealRenderer is the editor's own export, one runtime per test process, for a test that checks
// what the export makes of a document.
func RealRenderer() *emaildoc.Renderer { return realRenderer() }

// fakeEmailEngine accepts every document that passed our checks and exports each block's text as
// an escaped paragraph, so a stored body is still built from its document.
type fakeEmailEngine struct{}

func (fakeEmailEngine) Check([]byte) error { return nil }

func (fakeEmailEngine) Export(doc []byte) (emaildoc.Rendered, error) {
	var root docNode
	if err := json.Unmarshal(doc, &root); err != nil {
		return emaildoc.Rendered{}, fmt.Errorf("fake export: %w", err)
	}
	var blocks []string
	root.blocks(&blocks)
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html><head></head><body>")
	for _, text := range blocks {
		b.WriteString("<p>" + html.EscapeString(text) + "</p>")
	}
	b.WriteString("</body></html>")
	return emaildoc.Rendered{HTML: b.String()}, nil
}

type docNode struct {
	Type    string    `json:"type"`
	Text    string    `json:"text"`
	Content []docNode `json:"content"`
}

// blocks appends the text of every node whose children are all text nodes, in document order.
func (n docNode) blocks(out *[]string) {
	var text strings.Builder
	inline := len(n.Content) > 0
	for _, c := range n.Content {
		if c.Type != "text" {
			inline = false
			break
		}
		text.WriteString(c.Text)
	}
	if inline {
		*out = append(*out, text.String())
		return
	}
	for _, c := range n.Content {
		c.blocks(out)
	}
}

// ParagraphDoc is an email document of one paragraph holding text, in the editor's container, as a
// request's free-form JSON.
func ParagraphDoc(text string) map[string]jx.Raw {
	return map[string]jx.Raw{
		"type": jx.Raw(`"doc"`),
		"content": jx.Raw(`[{"type":"container","content":[{"type":"paragraph","content":[{"type":"text","text":` +
			strconv.Quote(text) + `}]}]}]`),
	}
}
