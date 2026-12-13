package widgets

import (
	"testing"

	"github.com/getsphericon/sphericon/ent"
)

func TestBad(t *testing.T) {
	var c *ent.Client
	var u *ent.Unscoped
	_ = c.Widget // want `rule 18: Widget is Workspace-owned`
	_ = u.Widget
}
