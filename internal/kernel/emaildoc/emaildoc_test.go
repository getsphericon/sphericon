package emaildoc_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
)

var update = flag.Bool("update", false, "rewrite the golden HTML from the current render")

// One runtime serves the whole test process: starting one takes seconds. Tests that must not
// start a runtime use a Renderer of their own, which stays unstarted.
var shared = sync.OnceValue(func() *emaildoc.Renderer { return emaildoc.New() })

type node = map[string]any

func text(s string) node { return node{"type": "text", "text": s} }

func paragraph(s string) node {
	return node{"type": "paragraph", "content": []any{text(s)}}
}

// doc is an editor document holding the blocks in its container.
func doc(content ...any) []byte {
	out, err := json.Marshal(node{"type": "doc", "content": []any{node{"type": "container", "content": content}}})
	if err != nil {
		panic(err)
	}
	return out
}

func readDoc(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "docs", name))
	require.NoError(t, err)
	return b
}

// acceptGolden rewrites a golden file when the test runs with -update.
func acceptGolden(t *testing.T, path, html string) {
	t.Helper()
	if *update {
		require.NoError(t, os.WriteFile(path, []byte(html), 0o644))
	}
}

func TestRenderMatchesGolden(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "docs", "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(name, func(t *testing.T) {
			got, err := shared().Render(t.Context(), readDoc(t, name+".json"))
			require.NoError(t, err)

			golden := filepath.Join("testdata", "golden", name+".html")
			acceptGolden(t, golden, got.HTML)
			want, err := os.ReadFile(golden)
			require.NoError(t, err)
			require.Equal(t, string(want), got.HTML,
				"the render changed: a dependency update altered the editor's output (rerun with -update to accept it)")
		})
	}
}

func TestRenderKeepsLiquidTags(t *testing.T) {
	got, err := shared().Render(t.Context(), readDoc(t, "newsletter.json"))
	require.NoError(t, err)
	for _, tag := range []string{"{{ first_name }}", "{{ contact.id }}", "{{ token | url_encode }}", "{{ cta_url }}", "{{ unsubscribe_url }}"} {
		require.Contains(t, got.HTML, tag)
	}
}

func TestRuntimeStartsOnFirstRender(t *testing.T) {
	r := emaildoc.New()
	require.False(t, r.Started(), "a new Renderer starts no runtime")

	// Refused before a runtime is needed.
	_, err := r.Render(t.Context(), doc(node{"type": "heading", "attrs": node{"level": 9}}))
	require.ErrorIs(t, err, emaildoc.ErrInvalid)
	require.False(t, r.Started())

	newsletter := readDoc(t, "newsletter.json")
	require.NoError(t, shared().Validate(t.Context(), newsletter))
	require.True(t, shared().Started())
}

func TestWarmStartsTheRuntimeWithoutACall(t *testing.T) {
	r := emaildoc.New()

	<-r.Warm(t.Context())

	require.True(t, r.Started(), "the runtime starts in the background")
	require.True(t, r.LanguagesRegistered(), "a warm runtime has the code block's languages")
}

// The languages a code block highlights are nearly all of a runtime's start, so a runtime registers
// them only before it renders a code block, outside the render's time limit, and keeps them.
func TestARuntimeRegistersTheCodeLanguagesBeforeItsFirstCodeBlock(t *testing.T) {
	r := emaildoc.New()
	ctx := t.Context()

	_, err := r.Render(ctx, readDoc(t, "newsletter.json"))
	require.NoError(t, err)
	require.False(t, r.LanguagesRegistered(), "a document without a code block registers no languages")

	_, err = r.Render(ctx, readDoc(t, "code.json"))
	require.NoError(t, err)
	require.True(t, r.LanguagesRegistered(), "the languages were registered before the render, not by it")
}

func TestLimitsRefuseBeforeTheRuntime(t *testing.T) {
	r := emaildoc.New()
	ctx := t.Context()

	nested := func(depth int) []byte {
		var inner any = paragraph("deep")
		for range depth {
			inner = node{"type": "blockquote", "content": []any{inner}}
		}
		return doc(inner)
	}
	many := make([]any, 4000)
	for i := range many {
		many[i] = paragraph("x")
	}

	cases := []struct {
		name string
		doc  []byte
		want error
	}{
		{"oversized", doc(paragraph(strings.Repeat("a", 300<<10))), emaildoc.ErrTooLarge},
		{"five megabytes of text", doc(paragraph(strings.Repeat("a", 5<<20))), emaildoc.ErrTooLarge},
		{"too deep", nested(40), emaildoc.ErrTooDeep},
		{"absurdly deep JSON", []byte(strings.Repeat(`{"type":"blockquote","content":[`, 7000)), emaildoc.ErrTooDeep},
		{"a hundred thousand brackets", []byte(strings.Repeat("[", 100000)), emaildoc.ErrTooDeep},
		{"too wide", doc(many...), emaildoc.ErrTooManyNodes},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := r.Render(ctx, tc.doc)
			require.ErrorIs(t, err, tc.want)
			require.False(t, r.Started())
		})
	}
}

func TestValidationGivesReasons(t *testing.T) {
	link := func(attrs node) node {
		return node{"type": "text", "text": "go", "marks": []any{node{"type": "link", "attrs": attrs}}}
	}
	cases := []struct {
		name   string
		doc    []byte
		reason []string
	}{
		{
			"heading level 9",
			doc(node{"type": "heading", "attrs": node{"level": 9}, "content": []any{text("Hi")}}),
			[]string{"heading", "level", "1 to 6", "9"},
		},
		{
			"heading level as text",
			doc(node{"type": "heading", "attrs": node{"level": "2"}, "content": []any{text("Hi")}}),
			[]string{"level", "whole number"},
		},
		{
			"button with url and label attributes",
			doc(node{"type": "button", "attrs": node{"url": "https://example.com", "label": "Go"}}),
			[]string{"button", `no attribute "label"`, `"href"`},
		},
		{
			"button without href",
			doc(node{"type": "button", "content": []any{text("Go")}}),
			[]string{"button needs attrs.href"},
		},
		{
			"link without href",
			doc(node{"type": "paragraph", "content": []any{link(node{})}}),
			[]string{"link needs attrs.href"},
		},
		{
			"unknown node",
			doc(node{"type": "callout", "content": []any{paragraph("x")}}),
			[]string{`unknown node type "callout"`, `"paragraph"`},
		},
		{
			"unknown mark",
			doc(node{"type": "paragraph", "content": []any{node{"type": "text", "text": "x", "marks": []any{node{"type": "glow"}}}}}),
			[]string{`unknown mark type "glow"`, `"bold"`},
		},
		{
			"marks as strings",
			doc(node{"type": "paragraph", "content": []any{node{"type": "text", "text": "x", "marks": []any{"bold"}}}}),
			[]string{"marks[0]", "object"},
		},
		{
			"attribute the editor would drop",
			doc(node{"type": "paragraph", "attrs": node{"align": "center"}, "content": []any{text("x")}}),
			[]string{`no attribute "align"`, "alignment"},
		},
		{
			"alignment outside the allowed values",
			doc(node{"type": "paragraph", "attrs": node{"alignment": "justify"}, "content": []any{text("x")}}),
			[]string{"alignment", "left", "right"},
		},
		{
			"empty text node",
			doc(node{"type": "paragraph", "content": []any{text("")}}),
			[]string{"non-empty"},
		},
		{
			"javascript url in a link",
			doc(node{"type": "paragraph", "content": []any{link(node{"href": "javascript:alert(1)"})}}),
			[]string{"href", "absolute URL"},
		},
		{
			"javascript url hidden by whitespace",
			doc(node{"type": "paragraph", "content": []any{link(node{"href": "java\tscript:alert(1)"})}}),
			[]string{"control character"},
		},
		{
			"javascript url in an image",
			doc(node{"type": "image", "attrs": node{"src": "javascript:alert(1)"}}),
			[]string{"src", "absolute URL"},
		},
		{
			"text straight in a list item",
			doc(node{"type": "bulletList", "content": []any{node{"type": "listItem", "content": []any{text("x")}}}}),
			[]string{"does not fit the editor's schema"},
		},
		{
			"not JSON",
			[]byte(`{"type":"doc"`),
			[]string{"not valid JSON"},
		},
		{
			"blocks outside a container",
			[]byte(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}`),
			[]string{"inside a container", `"type":"container"`},
		},
		{
			"root is not a doc",
			[]byte(`[]`),
			[]string{"JSON object"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := shared().Validate(t.Context(), tc.doc)
			require.ErrorIs(t, err, emaildoc.ErrInvalid)
			for _, part := range tc.reason {
				require.ErrorContains(t, err, part)
			}

			_, rendered := shared().Render(t.Context(), tc.doc)
			require.EqualError(t, rendered, err.Error(), "Render refuses what Validate refuses, for the same reason")
		})
	}
}

// The refusal of a button or a link with no address says what the field holds without naming an
// example host, which an agent would copy into the message as a placeholder (ADR 0188).
func TestTheRefusalOfAMissingLinkNamesNoExampleHost(t *testing.T) {
	for name, tc := range map[string]struct {
		doc    []byte
		reason string
	}{
		"a button": {
			doc(node{"type": "button", "content": []any{text("Go")}}), "a button needs attrs.href, the address it opens",
		},
		"a link": {
			doc(node{"type": "paragraph", "content": []any{node{"type": "text", "text": "go", "marks": []any{node{"type": "link"}}}}}),
			"a link needs attrs.href, the address it opens",
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := shared().Validate(t.Context(), tc.doc)

			require.ErrorIs(t, err, emaildoc.ErrInvalid)
			require.ErrorContains(t, err, tc.reason)
			assert.NotContains(t, err.Error(), "example")
		})
	}
}

func TestValidDocumentsPass(t *testing.T) {
	for _, name := range []string{"newsletter.json", "layout.json"} {
		document := readDoc(t, name)
		require.NoError(t, shared().Validate(t.Context(), document), name)
	}
}

func TestHostileTextIsEscapedNotExecuted(t *testing.T) {
	got, err := shared().Render(t.Context(), doc(paragraph(`<script>alert(1)</script><img src=x onerror=alert(1)>`)))
	require.NoError(t, err)
	require.NotContains(t, got.HTML, "<script>")
	require.NotContains(t, got.HTML, "<img src=x")
	require.Contains(t, got.HTML, "&lt;script&gt;")
}
