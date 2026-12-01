package schema_test

import (
	"testing"

	"entgo.io/ent"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/schema"
)

// A workspace-scoped entity gets workspace_id and a required, unique
// workspace edge back to the named reverse edge on Workspace (ADR 0017).
func TestWorkspaceMixinScopesAnEntityToItsWorkspace(t *testing.T) {
	m := schema.WorkspaceMixin{Ref: "contacts"}

	fields := m.Fields()
	fieldNames := lo.Map(fields, func(f ent.Field, _ int) string { return f.Descriptor().Name })
	require.Equal(t, []string{"workspace_id"}, fieldNames)

	edges := m.Edges()
	edgeNames := lo.Map(edges, func(e ent.Edge, _ int) string { return e.Descriptor().Name })
	require.Equal(t, []string{"workspace"}, edgeNames)
	d := edges[0].Descriptor()
	require.Equal(t, "workspace", d.Name)
	require.Equal(t, "contacts", d.RefName)
	require.Equal(t, "workspace_id", d.Field)
	require.True(t, d.Required)
	require.True(t, d.Unique)
	require.True(t, d.Inverse)
}
