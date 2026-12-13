package widgets

import "github.com/getsphericon/sphericon/ent"

func Bad(c *ent.Client, tx *ent.Tx, u *ent.Unscoped) {
	_ = c.Widget                  // want `rule 18: Widget is Workspace-owned`
	_ = tx.Widget                 // want `rule 18: Widget is Workspace-owned`
	_ = tx.Client().Widget        // want `rule 18: Widget is Workspace-owned`
	_ = ent.NewUnscoped(c).Widget // reached through the access across Workspaces
}

func Good(c *ent.Client, tx *ent.Tx, u *ent.Unscoped) {
	_ = u.Widget
	_ = ent.NewUnscoped(tx.Client()).Widget
	_ = c.Person
	_ = tx.Person
	_ = u.Person
	_ = c.Tag
}
