// Package tags stands in for a domain module: its Create writes a row, as ent's does.
package tags

type Module struct{}

type CreateInput struct{ Name string }

// Create writes a Tag.
func (*Module) Create(CreateInput) error { return nil }

// CreateMany writes several Tags.
func (*Module) CreateMany(...CreateInput) error { return nil }

// Rename is no create.
func (*Module) Rename(int64, string) error { return nil }

// Create is a package function of the module.
func Create(CreateInput) error { return nil }
