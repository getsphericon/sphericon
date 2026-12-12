package clean

import "github.com/getsphericon/sphericon/gen/site"

// Inputs maps the request to the module's input; a field the request does not carry is ignored.
//
// goverter:converter
type Inputs interface {
	// goverter:ignore Email
	Contact(c site.ContactResource) site.ContactResource
}
