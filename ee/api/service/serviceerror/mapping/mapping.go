package mapping

import (
	"time"

	serviceapi "github.com/getsphericon/sphericon/gen/service"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps classified failures to the Service contract.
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
	Problem(source *problemmap.Members) serviceapi.ProblemDetails

	// goverter:enum:transform value
	Code(source validation.Code) serviceapi.ProblemCode
}

func timestamp(source time.Time) serviceapi.Timestamp { return serviceapi.Timestamp(source) }

func usedByKind(source string) serviceapi.UsedByKind {
	return problemmap.UsedByKind[serviceapi.UsedByKind](source)
}
