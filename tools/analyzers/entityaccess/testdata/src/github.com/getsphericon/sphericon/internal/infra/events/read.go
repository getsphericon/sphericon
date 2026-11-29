package events

import "github.com/getsphericon/sphericon/ent"

func foreignClient(c *ent.Client) {
	_ = c.Tag // want "internal/infra/events reads Tag, a table internal/domain/contacts/tags owns"
}
