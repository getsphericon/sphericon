package liquid_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/liquid"
)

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
