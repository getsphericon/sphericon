// Package mapping converts refusal details to the collect API contract.
package mapping

import (
	"github.com/getsphericon/sphericon/ent"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func entityID(key int64) collectapi.EntityID { return convert.ID[collectapi.EntityID](key) }

// Converter maps classified refusal details to collect API DTOs.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// goverter:enum:transform value
	Code(source validation.Code) collectapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) collectapi.UsedByKind
	// goverter:useEmptyOnNil:slice
	SoleOwnedWorkspaces(source []*ent.Workspace) []collectapi.SoleOwnedWorkspace
}
