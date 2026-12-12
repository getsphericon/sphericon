package bad

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/gen/site"
)

// WholeIgnore carries goverter:ignore on the interface's doc, which applies to every method.
//
// goverter:converter
// goverter:ignore Email
type WholeIgnore interface {
	Contact(c *ent.Contact) site.ContactResource // want `rule 1: Contact carries goverter:ignore on a response converter.*fix: .*goverter:map`
}
