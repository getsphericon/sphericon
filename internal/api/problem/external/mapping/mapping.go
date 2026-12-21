// Package mapping converts refusal details to the external API contract.
package mapping

import (
	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func entityID(key int64) externalapi.EntityId { return convert.ID[externalapi.EntityId](key) }

// Converter maps classified refusal details to external API DTOs.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// goverter:enum:transform value
	Code(source validation.Code) externalapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) externalapi.UsedByKind
	// goverter:useEmptyOnNil:slice
	SoleOwnedWorkspaces(source []*ent.Workspace) []externalapi.SoleOwnedWorkspace
}
