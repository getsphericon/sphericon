package emailblocks_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/emailblocks"
)

var update = flag.Bool("update", false, "rewrite testdata/golden.html from the current render")

// style is a message's style as a Brand kit gives it.
var style = emailblocks.Style{
	BackgroundColor: "#ffffff",
	TextColor:       "#111827",
	AccentColor:     "#2563eb",
	ButtonTextColor: "#ffffff",
	HeadingFont:     "Georgia, serif",
	BodyFont:        "Arial, Helvetica, sans-serif",
	ButtonRadius:    6,
}

func readGolden(t *testing.T) []byte {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join("testdata", "golden.json"))
	require.NoError(t, err)
	return doc
}

// acceptGolden rewrites the golden HTML when the test runs with -update.
func acceptGolden(t *testing.T, path, body string) {
	t.Helper()
	if *update {
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	}
}

func TestTheGoldenDocumentRendersToItsFixture(t *testing.T) {
	doc := readGolden(t)

	body, err := emailblocks.Render(doc, style, "Our spring sale starts today")
	require.NoError(t, err)

	golden := filepath.Join("testdata", "golden.html")
	acceptGolden(t, golden, body)
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), body, "the render changed (rerun with -update to accept it, after reading it in a browser)")
}
