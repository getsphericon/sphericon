package bnproto_test

import (
	"os"
	"strings"
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/emailrender/bnproto"
)

// PROTOTYPE: converts the document the editor stored (testdata/document.json) and writes the
// email to testdata/document.html for a look in a browser.
func TestConvertFixture(t *testing.T) {
	doc, err := os.ReadFile("testdata/document.json")
	if err != nil {
		t.Fatal(err)
	}
	out, err := bnproto.Convert(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("testdata/document.html", []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"{{ first_name }}",
		`href="https://example.com/?ref={{ email }}"`,
		"<ul",
		"<ol",
		`<span style="color:#e03e3e">Second</span>`,
		"background-color:#fbf3db",
		`alt="hero-banner.png" width="446"`,
		`alt="Banner" width="552"`,
		"Shop now</a>",
		"<br>Its second line",
		"<!--[if mso]>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}
