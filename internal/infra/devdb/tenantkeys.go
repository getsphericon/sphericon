package devdb

import (
	"fmt"
	"slices"

	atlas "ariga.io/atlas/sql/schema"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/tablecolumn"
)

// idColumn is the primary key ent gives every table.
const idColumn = "id"

// tenantKeys makes every reference between two Workspace-owned tables carry the Workspace, so the
// database refuses a row of one Workspace that points at a row of another (ADR 0017): the foreign
// key becomes (workspace_id, x_id) → parent (workspace_id, id), and each parent gets the unique key
// (workspace_id, id) such a key needs. ent declares a foreign key on one column only, so the rule
// is applied here, to the schema the migration is diffed against, from the ent schema itself: a
// new edge between two Workspace-owned entities gets its composite key with no annotation.
//
// An edge that declares an owner key (schema.OwnerKey, ent.OwnerKeys, ADR 0250) gets a second key
// beside its Workspace key, which stays: (workspace_id, owner_id, x_id) to the child's
// (workspace_id, owner_id, id), so the database refuses a row whose child belongs to another owner
// than the row names, and the unique key on the child that it needs.
//
// A key whose delete action is SET NULL names the one column it clears, SET NULL (x_id), since
// clearing workspace_id too would break its NOT NULL (Postgres 15 and later, postgres.MinMajor).
// Atlas reads that action back as a bare SET NULL, so tenantKeys returns the action each such key
// takes, by its name, for withSetNullColumns to put back on both sides of the diff.
//
// A table is Workspace-owned when the manifest of kinds says its entity is (ent.Kinds: it takes
// WorkspaceMixin), so a table whose workspace_id is declared outside the mixin (the event journal,
// the tracking host change log) keeps its keys as they are, and so do the keys to workspaces.
func tenantKeys(s *atlas.Schema, owners []tablecolumn.OwnerKey) (map[string]atlas.ReferenceOption, error) {
	owned := workspaceOwnedTables()
	workspaceOwned := func(t *atlas.Table) (*atlas.Column, bool) {
		if t == nil || !owned[t.Name] {
			return nil, false
		}
		return t.Column(tablecolumn.Workspace)
	}
	setNull := map[string]atlas.ReferenceOption{}
	parents := map[*atlas.Table]bool{}
	for _, t := range s.Tables {
		ws, ok := workspaceOwned(t)
		if !ok {
			continue
		}
		for i, fk := range t.ForeignKeys {
			refWS, ok := workspaceOwned(fk.RefTable)
			if !ok || len(fk.Columns) != 1 {
				continue
			}
			parents[fk.RefTable] = true
			column := fk.Columns[0]
			onDelete := fk.OnDelete
			if onDelete == atlas.SetNull {
				onDelete = setNullOf(column.Name)
				setNull[fk.Symbol] = onDelete
			}
			column.ForeignKeys = slices.DeleteFunc(column.ForeignKeys, func(f *atlas.ForeignKey) bool { return f == fk })
			t.ForeignKeys[i] = &atlas.ForeignKey{
				Symbol:     fk.Symbol,
				Table:      t,
				Columns:    []*atlas.Column{ws, column},
				RefTable:   fk.RefTable,
				RefColumns: []*atlas.Column{refWS, fk.RefColumns[0]},
				OnUpdate:   atlas.NoAction,
				OnDelete:   onDelete,
			}
		}
	}
	for p := range parents {
		ws, _ := p.Column(tablecolumn.Workspace)
		id, _ := p.Column(idColumn)
		p.AddIndexes(atlas.NewUniqueIndex(p.Name+"_workspace_id_id").AddColumns(ws, id))
	}
	for _, o := range owners {
		if err := ownerKey(s, o, setNull); err != nil {
			return nil, err
		}
	}
	return setNull, nil
}

// maxIdentifier is the longest name Postgres keeps: a longer one is cut, and read back it would never
// match the schema, so every migration would write the key again.
const maxIdentifier = 63

// ownerKey adds the owner key o (ADR 0250) to the Workspace key of its column, which tenantKeys has
// already made composite: a foreign key over (workspace_id, owner, child) to the child's
// (workspace_id, its owner, id), taking the delete action of the Workspace key, and the unique key
// the child needs. The key takes ON UPDATE CASCADE where its annotation asks, and NO ACTION
// otherwise. An optional edge's Workspace key is SET NULL (child), and so is its owner key: it
// clears only its own column.
func ownerKey(s *atlas.Schema, o tablecolumn.OwnerKey, setNull map[string]atlas.ReferenceOption) error {
	table, ok := s.Table(o.Table)
	if !ok {
		return fmt.Errorf("owner key on %s.%s: the table is not in the schema", o.Table, o.Field)
	}
	var workspaceKey *atlas.ForeignKey
	for _, fk := range table.ForeignKeys {
		if len(fk.Columns) == 2 && fk.Columns[0].Name == tablecolumn.Workspace && fk.Columns[1].Name == o.Field {
			workspaceKey = fk
		}
	}
	if workspaceKey == nil {
		return fmt.Errorf("owner key on %s.%s: the column has no composite Workspace key to sit beside", o.Table, o.Field)
	}
	child := workspaceKey.RefTable
	ws, _ := table.Column(tablecolumn.Workspace)
	owner, ok := table.Column(o.Owner)
	if !ok {
		return fmt.Errorf("owner key on %s.%s: %s has no column %s", o.Table, o.Field, o.Table, o.Owner)
	}
	childWS, _ := child.Column(tablecolumn.Workspace)
	childOwner, ok := child.Column(o.ChildOwner)
	if !ok {
		return fmt.Errorf("owner key on %s.%s: %s has no column %s", o.Table, o.Field, child.Name, o.ChildOwner)
	}
	childID, _ := child.Column(idColumn)
	symbol := o.Table + "_" + o.Field + "_owner"
	unique := child.Name + "_workspace_id_" + o.ChildOwner + "_id"
	for _, name := range []string{symbol, unique} {
		if len(name) > maxIdentifier {
			return fmt.Errorf("owner key on %s.%s: the name %s is %d bytes, over the %d Postgres keeps", o.Table, o.Field, name, len(name), maxIdentifier)
		}
	}
	column, _ := table.Column(o.Field)
	onDelete := workspaceKey.OnDelete
	if onDelete == atlas.SetNull || onDelete == setNullOf(o.Field) {
		onDelete = setNullOf(o.Field)
		setNull[symbol] = onDelete
	}
	onUpdate := atlas.NoAction
	if o.OnUpdateCascade {
		onUpdate = atlas.Cascade
	}
	table.AddForeignKeys(&atlas.ForeignKey{
		Symbol:     symbol,
		Table:      table,
		Columns:    []*atlas.Column{ws, owner, column},
		RefTable:   child,
		RefColumns: []*atlas.Column{childWS, childOwner, childID},
		OnUpdate:   onUpdate,
		OnDelete:   onDelete,
	})
	if !slices.ContainsFunc(child.Indexes, func(i *atlas.Index) bool { return i.Name == unique }) {
		child.AddIndexes(atlas.NewUniqueIndex(unique).AddColumns(childWS, childOwner, childID))
	}
	return nil
}

// setNullOf is the delete action that clears only column.
func setNullOf(column string) atlas.ReferenceOption {
	return atlas.ReferenceOption(string(atlas.SetNull) + " (" + column + ")")
}

// withSetNullColumns puts back on s the delete action each key named in actions takes, where Atlas
// read it as a bare SET NULL.
func withSetNullColumns(s *atlas.Schema, actions map[string]atlas.ReferenceOption) {
	for _, t := range s.Tables {
		for _, fk := range t.ForeignKeys {
			if a, ok := actions[fk.Symbol]; ok && fk.OnDelete == atlas.SetNull {
				fk.OnDelete = a
			}
		}
	}
}

// workspaceOwnedTables are the tables of the Workspace-owned entities, from the manifest of kinds.
func workspaceOwnedTables() map[string]bool {
	owned := map[string]bool{}
	for _, k := range ent.Kinds {
		if k.WorkspaceOwned {
			owned[k.Table] = true
		}
	}
	return owned
}
