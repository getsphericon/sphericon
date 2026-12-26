package liquid_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/libs/liquid"
)

func TestSplitAgreesWithTheSharedTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/scan.json")
	require.NoError(t, err)
	var table struct {
		Cases []struct {
			Name string   `json:"name"`
			Text string   `json:"text"`
			Tags []string `json:"tags"`
		} `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &table))
	for _, c := range table.Cases {
		t.Run(c.Name, func(t *testing.T) {
			pieces := liquid.Split(c.Text)
			tags := lo.FilterMap(pieces, func(p liquid.Piece, _ int) (string, bool) { return p.Source, p.Kind != liquid.Text })
			whole := lo.Reduce(pieces, func(text string, p liquid.Piece, _ int) string { return text + p.Source }, "")
			require.Equal(t, c.Tags, tags)
			require.Equal(t, c.Text, whole)
		})
	}
}

func TestATagLongerThanATagMayBeIsText(t *testing.T) {
	longest := "{{" + strings.Repeat(" ", liquid.MaxTagBytes-4) + "}}"
	for text, want := range map[string]int{longest: len(longest), "{{ " + longest[2:]: -1} {
		assert.Equal(t, want, liquid.End(text, 0))
	}
}

func TestHasOutputFindsOnlyDirectOutputsOutsideLiteralBlocks(t *testing.T) {
	const name = "account.url"
	const hidden = "{%- raw -%}{{ account.url }}{% endraw %}{% comment %}{{ account.url }}{% endcomment %}"
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"Visit {{ account.url }}", true},
		{"{{ account.url_alt }} {{ account.url | escape }}", false},
		{hidden, false},
		{hidden + "{{- account.url -}}", true},
	} {
		found := liquid.HasOutput(tc.text, name)
		assert.Equal(t, tc.want, found, "%s", tc.text)
	}
}

func TestMergeTagDirectlyOutputsOnlyItsOwnName(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		name := rapid.StringMatching(`[a-z][a-z0-9_]{0,31}`).Draw(t, "name")
		tag := liquid.MergeTag(name)
		exact := liquid.HasOutput(tag, name)
		other := liquid.HasOutput(tag, name+"_other")
		literal := liquid.HasOutput("{% raw %}"+tag+"{% endraw %}", name)
		read := liquid.Reads(tag, name)
		readAsProperty := liquid.Reads("{{ event."+name+" }}", name)
		readInAComment := liquid.Reads("{% comment %}"+tag+"{% endcomment %}", name)
		assert.True(t, read)
		assert.False(t, readAsProperty)
		assert.False(t, readInAComment)
		assert.True(t, exact)
		assert.False(t, other)
		assert.False(t, literal)
	})
}

func FuzzOutputInsideComment(f *testing.F) {
	f.Add("{{ unsubscribe_url }}")
	f.Add("{{- name -}}")
	f.Add("{% raw %}{{ url }}{% endraw %}")
	f.Fuzz(func(t *testing.T, text string) {
		// Keep the generated text inside the comment.
		body := strings.ReplaceAll(text, "endcomment", "note")
		found := liquid.HasOutput("{% comment %}"+body+"{% endcomment %}", "unsubscribe_url")
		assert.False(t, found)
	})
}

func TestHasOutputIgnoresAnAnnotatedComment(t *testing.T) {
	const text = "{% comment note %}{{ url }}{% endcomment %}"
	rendered, err := liquid.Render(text, map[string]any{"url": "https://example.com"})
	require.NoError(t, err)
	assert.Empty(t, rendered)
	found := liquid.HasOutput(text, "url")
	assert.False(t, found)
}

func TestHasOutputFindsAnOutputAfterAnUnfinishedExampleInAComment(t *testing.T) {
	const text = "{% comment %}{{ literal\n{% endcomment %}{{ url }}"
	rendered, err := liquid.Render(text, map[string]any{"url": "https://example.com"})
	require.NoError(t, err)
	assert.Equal(t, "https://example.com", rendered)
	found := liquid.HasOutput(text, "url")
	assert.True(t, found)
}

func TestReadsAgreesWithTheSharedTable(t *testing.T) {
	raw, err := os.ReadFile("testdata/reads.json")
	require.NoError(t, err)
	var table struct {
		Cases []struct {
			Name  string `json:"name"`
			Text  string `json:"text"`
			Reads bool   `json:"reads"`
		} `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &table))
	for _, c := range table.Cases {
		t.Run(c.Name, func(t *testing.T) {
			read := liquid.Reads(c.Text, "url")
			assert.Equal(t, c.Reads, read, "%s", c.Text)
		})
	}
}
