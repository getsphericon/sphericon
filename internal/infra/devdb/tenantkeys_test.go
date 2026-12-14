package devdb_test

import (
	"testing"

	atlas "ariga.io/atlas/sql/schema"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/devdb"
)

// tableOf is a Workspace-owned table of the real schema with the columns named, id first, and the
// Workspace key TenantKeys turns into a composite one on each reference it holds.
func tableOf(name string, columns ...string) *atlas.Table {
	t := atlas.NewTable(name)
	for _, c := range append([]string{"id", "workspace_id"}, columns...) {
		t.AddColumns(atlas.NewIntColumn(c, "bigint"))
	}
	return t
}

func reference(t *atlas.Table, column string, parent *atlas.Table, onDelete atlas.ReferenceOption) {
	c, _ := t.Column(column)
	t.AddForeignKeys(atlas.NewForeignKey(t.Name + "_" + column).
		AddColumns(c).SetRefTable(parent).AddRefColumns(parent.Columns[0]).SetOnDelete(onDelete))
}

// An annotated edge's owner key is a foreign key over (workspace_id, owner, child) to the child's
// (workspace_id, its owner, id), beside the Workspace key, with the unique key it needs on the
// child; a required edge keeps its action, an optional one clears only its own column.
func TestTenantKeysWritesTheOwnerKeyBesideTheWorkspaceKey(t *testing.T) {
	cases := map[string]struct {
		onDelete atlas.ReferenceOption
		want     atlas.ReferenceOption
	}{
		"required": {atlas.Cascade, atlas.Cascade},
		"optional": {atlas.SetNull, "SET NULL (broadcast_recipient_id)"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			recipients := tableOf("broadcast_recipients", "broadcast_id")
			messages := tableOf("outbound_messages", "broadcast_id", "broadcast_recipient_id")
			reference(messages, "broadcast_recipient_id", recipients, c.onDelete)
			s := atlas.New("public").AddTables(recipients, messages)
			owners := []ent.OwnerKey{{Table: "outbound_messages", Field: "broadcast_recipient_id", Owner: "broadcast_id", ChildOwner: "broadcast_id"}}

			_, err := devdb.TenantKeys(s, owners)

			require.NoError(t, err)
			require.Equal(t, []string{"outbound_messages_broadcast_recipient_id", "outbound_messages_broadcast_recipient_id_owner"},
				lo.Map(messages.ForeignKeys, func(fk *atlas.ForeignKey, _ int) string { return fk.Symbol }))
			workspace, owner := messages.ForeignKeys[0], messages.ForeignKeys[1]
			assert.Equal(t, []string{"workspace_id", "broadcast_recipient_id"}, columnNames(workspace.Columns), "the Workspace key stays")
			assert.Equal(t, []string{"workspace_id", "broadcast_id", "broadcast_recipient_id"}, columnNames(owner.Columns))
			assert.Equal(t, []string{"workspace_id", "broadcast_id", "id"}, columnNames(owner.RefColumns))
			assert.Same(t, recipients, owner.RefTable)
			assert.Equal(t, "outbound_messages_broadcast_recipient_id_owner", owner.Symbol)
			assert.Equal(t, c.want, owner.OnDelete)
			unique, ok := recipients.Index("broadcast_recipients_workspace_id_broadcast_id_id")
			require.True(t, ok, "the child's unique key")
			assert.True(t, unique.Unique)
			assert.Equal(t, []string{"workspace_id", "broadcast_id", "id"}, columnNamesOfIndex(unique))
		})
	}
}

func TestTenantKeysRefusesAnOwnerKeyWhoseNameOutgrowsPostgres(t *testing.T) {
	recipients := tableOf("broadcast_recipients", "broadcast_id")
	messages := tableOf("outbound_messages", "broadcast_id", "a_column_with_a_name_long_enough_to_pass_the_limit_of_postgres")
	reference(messages, "a_column_with_a_name_long_enough_to_pass_the_limit_of_postgres", recipients, atlas.Cascade)
	s := atlas.New("public").AddTables(recipients, messages)
	owners := []ent.OwnerKey{{Table: "outbound_messages", Field: "a_column_with_a_name_long_enough_to_pass_the_limit_of_postgres", Owner: "broadcast_id", ChildOwner: "broadcast_id"}}

	_, err := devdb.TenantKeys(s, owners)

	require.ErrorContains(t, err, "63")
}

func columnNames(cs []*atlas.Column) []string {
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = c.Name
	}
	return names
}

func columnNamesOfIndex(idx *atlas.Index) []string {
	names := make([]string, len(idx.Parts))
	for i, p := range idx.Parts {
		names[i] = p.C.Name
	}
	return names
}
