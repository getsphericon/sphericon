package liquid_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/liquid"
)

// One source is compiled once and its tree serves every render, concurrent ones included: each
// render keeps its own variables, loop counters, cycles, captures and budget. The race detector
// (mise run test:race:cover) reads the shared tree.
func TestACompiledTreeServesConcurrentRenders(t *testing.T) {
	tmpl := `{% assign greeting = "Hi " | append: name %}{% capture tail %}{{ name | upcase }}{% endcapture %}` +
		`{{ greeting }}:{% for t in tags %}{% cycle "a", "b" %}{{ forloop.index }}{{ t }}{% endfor %}:{{ tail }}`
	const renders = 64
	got := make([]string, renders)
	errs := make([]error, renders)
	var wg sync.WaitGroup
	for i := range renders {
		wg.Go(func() {
			name := fmt.Sprintf("n%d", i)
			got[i], errs[i] = liquid.RenderHTML(tmpl, map[string]any{"name": name, "tags": []any{"x", "y", "z"}})
		})
	}
	wg.Wait()

	for i := range renders {
		require.NoError(t, errs[i])
		assert.Equal(t, fmt.Sprintf("Hi n%[1]d:a1xb2ya3z:N%[1]d", i), got[i])
	}
}

// A kept tree is the engine's that compiled it: the same source renders with each engine's escape.
func TestACompiledTreeKeepsItsEngine(t *testing.T) {
	tmpl := `v: {{ v }}`
	bindings := map[string]any{"v": `<"q">`}

	plain, err := liquid.Render(tmpl, bindings)
	require.NoError(t, err)
	markup, err := liquid.RenderHTML(tmpl, bindings)
	require.NoError(t, err)
	quoted, err := liquid.RenderJSON(tmpl, bindings)
	require.NoError(t, err)

	assert.Equal(t, `v: <"q">`, plain)
	assert.Equal(t, `v: &lt;&#34;q&#34;&gt;`, markup)
	assert.Equal(t, `v: \u003c\"q\"\u003e`, quoted)
}

// A range is checked when its source is first compiled, and a refused source is never kept: every
// render of it is refused.
func TestARefusedSourceIsRefusedOnEveryRender(t *testing.T) {
	tmpl := `{% for i in (1..5000) %}x{% endfor %}`

	for range 2 {
		_, err := liquid.Render(tmpl, nil)
		require.ErrorIs(t, err, liquid.ErrTooMuchWork)
	}
}
