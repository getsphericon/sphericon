// Package imagetype names the file types an uploaded Image may have.
package imagetype

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Type is the file type of an Image.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Type string

const (
	PNG  Type = "png"
	JPEG Type = "jpeg"
	GIF  Type = "gif"
)

// typeOrder is every Type, in the order of the closed list.
var typeOrder = closedset.Order[Type]{
	PNG:  0,
	JPEG: 1,
	GIF:  2,
}

// Values is every Type as a string, for the ent enum columns typed with it.
func (Type) Values() []string { return typeOrder.Values() }
