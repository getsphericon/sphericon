// Package mapping converts refusal details to the forms API contract.
package mapping

import (
	"github.com/getsphericon/sphericon/ent"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func entityID(key int64) formsapi.EntityID { return convert.ID[formsapi.EntityID](key) }

// Converter maps classified refusal details to forms API DTOs.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// goverter:enum:transform value
	Code(source validation.Code) formsapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) formsapi.UsedByKind
	// goverter:useEmptyOnNil:slice
	SoleOwnedWorkspaces(source []*ent.Workspace) []formsapi.SoleOwnedWorkspace
}
