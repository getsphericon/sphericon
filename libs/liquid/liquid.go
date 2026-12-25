// Package liquid renders the Liquid templates authors write: an email's subject and body (ADR
// 0040), an SMS or a Telegram text (ADR 0078) and the JSON body of an HTTP step or Action (ADR
// 0039). The engine is osteele/liquid with the standard tags registered here, so that a render is
// bounded (budget.go, ADR 0174) and reads no file. Three escapes share it: Render writes a value as
// it is, RenderHTML HTML-escapes it and RenderJSON writes it as the inside of a JSON string.
// A source is compiled once and kept (cache.go), so a send to many recipients renders one tree.
package liquid

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/osteele/liquid/render"
	"github.com/osteele/liquid/values"
)

// The three engines, one per escape, of what {{ }} and {% cycle %} write. All are safe for concurrent renders.
var (
	// plainEngine writes every value as it is: a subject, an SMS text.
	plainEngine = newEngine(nil)
	// htmlEngine HTML-escapes the value of every {{ }} as it is written, and {{ value | safe }} is the
	// explicit raw output (a Transactional variable that carries HTML on purpose).
	htmlEngine = newEngine(render.HtmlEscaper)
	// jsonEngine writes the value of every {{ }} as the inside of a JSON string, so a value holding
	// quotes cannot change the structure, and {{ value | safe }} is the explicit raw output (a
	// {% capture %} block, whose values were escaped when it was captured).
	jsonEngine = newEngine(jsonStringEscaper{})
)

// Render renders a template as plain text: every value is written as it is. An error is a template
// that does not render (a syntax error, ErrTooMuchWork, ErrUnparsable).
func Render(source string, bindings map[string]any) (string, error) {
	return plainEngine.render(source, bindings)
}

// RenderHTML renders a template as markup: the value of every {{ }} and {% cycle %} is
// HTML-escaped as it is written, so a value never adds markup.
func RenderHTML(source string, bindings map[string]any) (string, error) {
	return htmlEngine.render(source, bindings)
}

// RenderJSON renders a template as JSON text: the value of every {{ }} and {% cycle %} is written as the inside of
// a JSON string, so the template places it between quotes (or bare, for a number).
func RenderJSON(source string, bindings map[string]any) (string, error) {
	return jsonEngine.render(source, bindings)
}

// Raw is a binding RenderHTML writes as it is, markup and all, as `{{ value | safe }}` does: the
// server's own markup for a merge tag (the Workspace's formatted postal address), never a value a
// person or a Contact supplied.
func Raw(markup string) any { return values.SafeValue{Value: markup} }

// jsonStringEscaper writes a value as encoding/json writes it inside a JSON string.
type jsonStringEscaper struct{}

func (jsonStringEscaper) WriteString(w io.Writer, s string) (int, error) {
	quoted, err := json.Marshal(s)
	if err != nil {
		return 0, err
	}
	return w.Write(quoted[1 : len(quoted)-1])
}

// errFileTags is what {% include %} and {% render %} fail with: template authors are Workspace
// members and API clients, never trusted with the server's files.
var errFileTags = errors.New("include and render tags are not supported")

// noFiles is the template store behind those tags. The library default reads from the process
// working directory, so an author could print any file the server can read (/proc/self/environ
// among them).
type noFiles struct{}

func (noFiles) ReadTemplate(string) ([]byte, error) { return nil, errFileTags }
