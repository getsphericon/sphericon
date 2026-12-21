// Package mapping converts refusal details to the staff API contract.
package mapping

import (
	"github.com/getsphericon/sphericon/ent"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func entityID(key int64) staffapi.EntityID { return convert.ID[staffapi.EntityID](key) }

// Converter maps classified refusal details to staff API DTOs.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// goverter:enum:transform value
	Code(source validation.Code) staffapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) staffapi.UsedByKind
	// goverter:useEmptyOnNil:slice
	SoleOwnedWorkspaces(source []*ent.Workspace) []staffapi.SoleOwnedWorkspace
}
