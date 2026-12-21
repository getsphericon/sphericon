package mapping

import (
	"time"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps classified failures to the Staff contract.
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
	Problem(source *problemmap.Members) staffapi.ProblemDetails

	// goverter:enum:transform value
	Code(source validation.Code) staffapi.ProblemCode
}

func timestamp(source time.Time) staffapi.Timestamp { return staffapi.Timestamp(source) }

func usedByKind(source string) staffapi.UsedByKind {
	return problemmap.UsedByKind[staffapi.UsedByKind](source)
}
