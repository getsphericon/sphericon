package mapping

import (
	"time"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	problemmap "github.com/getsphericon/sphericon/internal/api/problem/mapping"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps classified failures to the Forms contract.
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
	Problem(source *problemmap.Members) formsapi.ProblemDetails

	// goverter:enum:transform value
	Code(source validation.Code) formsapi.ProblemCode
}

func timestamp(source time.Time) formsapi.Timestamp { return formsapi.Timestamp(source) }

func usedByKind(source string) formsapi.UsedByKind {
	return problemmap.UsedByKind[formsapi.UsedByKind](source)
}
