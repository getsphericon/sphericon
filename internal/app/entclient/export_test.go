package entclient

import (
	"entgo.io/ent/dialect"

	"github.com/getsphericon/sphericon/ent"
)

// Over is the application's client over drv, for a test that watches the statements it sends.
func (c Clients) Over(drv dialect.Driver) *ent.Client { return c.over(drv) }
