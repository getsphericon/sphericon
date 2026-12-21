package mapping

import (
	"time"

	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps classified failures to the Enterprise Staff contract.
//
// goverter:converter
// goverter:matchIgnoreCase
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend timestamp
// goverter:extend usedByKind
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// goverter:ignore ServedVersions
	Problem(source *problemmap.Members) staffeeapi.ProblemDetails

	// goverter:enum:transform value
	Code(source validation.Code) staffeeapi.ProblemCode
}

func timestamp(source time.Time) staffeeapi.Timestamp { return staffeeapi.Timestamp(source) }

func usedByKind(source string) staffeeapi.UsedByKind {
	return problemmap.UsedByKind[staffeeapi.UsedByKind](source)
}
