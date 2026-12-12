package bad

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/gen/site"
)

// Converter maps ent rows to the API resources.
//
// goverter:converter
type Converter interface {
	// goverter:ignore Email
	Contact(c *ent.Contact) site.ContactResource // want `rule 1: Contact carries goverter:ignore on a response converter.*fix: .*goverter:map`
	Plain(c *ent.Contact) site.ContactResource
}
