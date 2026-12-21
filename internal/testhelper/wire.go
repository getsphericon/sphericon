package testhelper

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// RequestEditor is the type of a generated client's request editor (WithRequestEditor of ogen's
// client/editors feature): it runs right before a request is sent. A test passes one of the
// functions below as `siteapi.WithRequestEditor(testhelper.EditBody(...))` to send what the typed
// client cannot build and see how the server answers it.
type RequestEditor = func(ctx context.Context, req *http.Request) error

// setBody replaces the request body with raw and keeps Body, ContentLength and GetBody in step.
func setBody(req *http.Request, raw []byte) {
	req.Body = io.NopCloser(bytes.NewReader(raw))
	req.ContentLength = int64(len(raw))
	req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(raw)), nil }
}

// EditBody edits each request's JSON object body before it is sent: a key left out, a value the
// contract does not list.
func EditBody(edit func(body map[string]any)) RequestEditor {
	return func(_ context.Context, req *http.Request) error {
		if req.Body == nil || req.Body == http.NoBody {
			return nil
		}
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			return fmt.Errorf("read request body: %w", err)
		}
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			return fmt.Errorf("decode request body: %w", err)
		}
		edit(body)
		edited, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
		setBody(req, edited)
		return nil
	}
}

// RawBody replaces each request's body with a literal document, for what the typed client cannot
// express (an explicit null, an empty list it refuses itself).
func RawBody(body string) RequestEditor {
	return func(_ context.Context, req *http.Request) error {
		setBody(req, []byte(body))
		return nil
	}
}

// BufferedBody hands the server a request as the network does: with the length of its body, which
// the in-memory transport leaves at zero, so every layer that reads a body by its length reads it.
func BufferedBody() RequestEditor {
	return func(_ context.Context, req *http.Request) error {
		if req.Body == nil || req.Body == http.NoBody {
			return nil
		}
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			return fmt.Errorf("read request body: %w", err)
		}
		setBody(req, raw)
		return nil
	}
}

// WithUserAgent sets the User-Agent of every request, for a test of how a surface reads it (a known
// crawler's).
func WithUserAgent(userAgent string) RequestEditor {
	return func(_ context.Context, req *http.Request) error {
		req.Header.Set("User-Agent", userAgent)
		return nil
	}
}

// RewriteURL makes every occurrence of from in a request's URL (path and query) become to. A typed
// client cannot spell a malformed id, so a test sends a valid sentinel id and swaps it on the wire.
func RewriteURL(from, to string) RequestEditor {
	return func(_ context.Context, req *http.Request) error {
		req.URL.Path = strings.ReplaceAll(req.URL.Path, from, to)
		req.URL.RawPath = ""
		req.URL.RawQuery = strings.ReplaceAll(req.URL.RawQuery, from, to)
		return nil
	}
}

// DropField makes the JSON object body of every request lose its top-level field name. A typed
// client cannot leave out a required field, so a test sets it and drops it on the wire.
func DropField(name string) RequestEditor {
	return EditBody(func(body map[string]any) { delete(body, name) })
}
