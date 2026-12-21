package mapping

import (
	"time"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps classified failures to the Collect contract.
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
	Problem(source *problemmap.Members) collectapi.ProblemDetails

	// goverter:enum:transform value
	Code(source validation.Code) collectapi.ProblemCode
}

func timestamp(source time.Time) collectapi.Timestamp { return collectapi.Timestamp(source) }

func usedByKind(source string) collectapi.UsedByKind {
	return problemmap.UsedByKind[collectapi.UsedByKind](source)
}
