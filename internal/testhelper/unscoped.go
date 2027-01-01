package testhelper

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// UnscopedOf is the access across Workspaces of c, a client or a transaction's client, for a test
// that arranges or reads rows of any Workspace on it (the harness is the one place a test gets
// it, as easement says: a test of a package builds none of its own).
func UnscopedOf(c *ent.Client) *scoped.Unscoped { return scoped.NewUnscoped(c) }
