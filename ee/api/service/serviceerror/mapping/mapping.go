// Package mapping converts refusal details to the service API contract.
package mapping

import (
	"github.com/getsphericon/sphericon/ent"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func entityID(key int64) serviceapi.EntityID { return convert.ID[serviceapi.EntityID](key) }

// Converter maps classified refusal details to service API DTOs.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// goverter:enum:transform value
	Code(source validation.Code) serviceapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) serviceapi.UsedByKind
	// goverter:useEmptyOnNil:slice
	SoleOwnedWorkspaces(source []*ent.Workspace) []serviceapi.SoleOwnedWorkspace
}
