package entgen_test

import (
	"testing"

	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/entc/gen"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/entgen"
)

// TestUpsertIsOffUnlessTheSchemaAsksForIt: an entity has the upsert builders only when its schema
// asks for them, and turning them off keeps the rest of its entsql annotation.
func TestUpsertIsOffUnlessTheSchemaAsksForIt(t *testing.T) {
	cfg := &gen.Config{Features: []gen.Feature{gen.FeatureUpsert}}
	on := true
	plain := &gen.Type{Name: "Plain", Config: cfg}
	named := &gen.Type{Name: "Named", Config: cfg, Annotations: gen.Annotations{
		entsql.Annotation{}.Name(): entsql.Annotation{Table: "nameds"},
	}}
	asks := &gen.Type{Name: "Asks", Config: cfg, Annotations: gen.Annotations{
		entsql.Annotation{}.Name(): entsql.Annotation{Table: "asks", WithUpsert: &on},
	}}

	entgen.UpsertOffByDefault(&gen.Graph{Config: cfg, Nodes: []*gen.Type{plain, named, asks}})

	for typ, want := range map[*gen.Type]bool{plain: false, named: false, asks: true} {
		enabled, err := typ.UpsertEnabled()
		require.NoError(t, err)
		assert.Equal(t, want, enabled, typ.Name)
	}
	assert.Equal(t, "nameds", named.EntSQL().Table, "the table of the annotation is kept")
}
