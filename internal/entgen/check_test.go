package entgen_test

import (
	"testing"

	"entgo.io/ent/entc/gen"
	"entgo.io/ent/entc/load"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/entgen"
)

func TestATableAFeedReadsWithoutTheWriteStampFailsTheGeneration(t *testing.T) {
	config := entgen.Config()
	config.Package = "example.com/generated"
	storage, err := gen.NewStorage("sql")
	require.NoError(t, err)
	config.Storage = storage
	graph, err := gen.NewGraph(config, &load.Schema{
		Name:        "Unstamped",
		Annotations: map[string]any{schema.FeedRead{}.Name(): map[string]any{}},
	})
	require.NoError(t, err)

	_, problems := entgen.Classify(graph)

	rules := lo.Map(problems, func(p entgen.Problem, _ int) entgen.Rule { return p.Rule })
	assert.Equal(t, []entgen.Rule{entgen.RuleFeedReadWithoutStamp}, rules)
}
