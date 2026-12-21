// Package mapping converts refusal details to the staffee API contract.
package mapping

import (
	"github.com/getsphericon/sphericon/ent"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func entityID(key int64) staffeeapi.EntityID { return convert.ID[staffeeapi.EntityID](key) }

// Converter maps classified refusal details to staffee API DTOs.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// goverter:enum:transform value
	Code(source validation.Code) staffeeapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) staffeeapi.UsedByKind
	// goverter:useEmptyOnNil:slice
	SoleOwnedWorkspaces(source []*ent.Workspace) []staffeeapi.SoleOwnedWorkspace
}
