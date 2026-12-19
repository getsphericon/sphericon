package sends

import "github.com/getsphericon/sphericon/ent"

// The Broadcast's own context, and a context above it, may name it.
func Take(b *ent.Broadcast, c *ent.Contact) *ent.Broadcast { return b }
