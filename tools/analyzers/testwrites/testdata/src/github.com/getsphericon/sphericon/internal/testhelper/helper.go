package testhelper

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
)

// Seed creates a row for every test that calls it, so it gives the reason a test would.
func Seed(c *ent.Client) { // want Seed:"writes through helper"
	c.Tag.Create().SaveX() // want `^rule 10:`

	// test writes: the row is what every caller of the helper checks the hook of
	c.Tag.Create().SaveX()
}

// Archive writes through a module, so it gives the reason a test would.
func Archive(c *ent.Client) { // want Archive:"writes through helper"
	(&tags.Module{}).Archive(c) // want `^rule 10: a test writes rows through a module of another package`
}

// Read writes nothing.
func Read(c *ent.Client) { c.Tag.Query() }
