// Package tags stands in for a domain module: its Create writes a row, as ent's does.
package tags

import "github.com/getsphericon/sphericon/ent"

type Module struct{}

type CreateInput struct{ Name string }

// Create writes a Tag.
func (*Module) Create(CreateInput) error { return nil }

// CreateMany writes several Tags.
func (*Module) CreateMany(...CreateInput) error { return nil }

// Rename is no create, and writes nothing here.
func (*Module) Rename(int64, string) error { return nil }

// Create is a package function of the module.
func Create(CreateInput) error { return nil }

// Archive writes through ent.
func (*Module) Archive(c *ent.Client) { c.Tag.UpdateOneID(1).ExecX() } // want Archive:"writes through module"

// Retire writes through a function of its own package that writes.
func (m *Module) Retire(c *ent.Client) { m.drop(c) } // want Retire:"writes through module"

func (*Module) drop(c *ent.Client) { c.Tag.DeleteOneID(1) } // want drop:"writes through module"

// Count reads.
func (*Module) Count(c *ent.Client) { c.Tag.Query() }

// Advance writes through an interface of ent whose method carries on a write.
func (*Module) Advance(st ent.TagStore) { st.Swap() } // want Advance:"writes through module"

// Peek reads through it.
func (*Module) Peek(st ent.TagStore) { st.Load() }
