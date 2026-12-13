// Package tagging stands in for a use case that writes through a module of another package.
package tagging

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
)

// Tidy writes through the tags module.
func Tidy(c *ent.Client) { (&tags.Module{}).Archive(c) }

// Look reads through it.
func Look(c *ent.Client) { (&tags.Module{}).Count(c) }
