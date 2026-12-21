// Package mapping holds the goverter converter of the problem package (internal/api/problem).
package mapping

import (
	"time"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func entityID(key int64) string { return convert.ID[string](key) }

// Converter maps the legacy envelope to each remaining Problem Details contract.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend collectTimestamp
// goverter:extend formsTimestamp
// goverter:extend staffTimestamp
// goverter:extend staffeeTimestamp
// goverter:extend serviceTimestamp
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// goverter:enum:transform value
	Code(source validation.Code) siteapi.ProblemCode

	// goverter:ignore Type Instance
	Collect(source *Legacy) collectapi.ProblemDetails
	// goverter:ignore Type Instance
	Forms(source *Legacy) formsapi.ProblemDetails
	// goverter:ignore Type Instance
	Staff(source *Legacy) staffapi.ProblemDetails
	// goverter:ignore Type Instance
	Staffee(source *Legacy) staffeeapi.ProblemDetails
	// goverter:ignore Type Instance
	Service(source *Legacy) serviceapi.ProblemDetails

	// goverter:enum:transform value
	CollectCode(source validation.Code) collectapi.ProblemCode
	// goverter:enum:transform value
	FormsCode(source validation.Code) formsapi.ProblemCode
	// goverter:enum:transform value
	StaffCode(source validation.Code) staffapi.ProblemCode
	// goverter:enum:transform value
	StaffeeCode(source validation.Code) staffeeapi.ProblemCode
	// goverter:enum:transform value
	ServiceCode(source validation.Code) serviceapi.ProblemCode

	// goverter:enum:transform value
	CollectUsedByKind(source liveuse.Kind) collectapi.UsedByKind
	// goverter:enum:transform value
	FormsUsedByKind(source liveuse.Kind) formsapi.UsedByKind
	// goverter:enum:transform value
	StaffUsedByKind(source liveuse.Kind) staffapi.UsedByKind
	// goverter:enum:transform value
	StaffeeUsedByKind(source liveuse.Kind) staffeeapi.UsedByKind
	// goverter:enum:transform value
	ServiceUsedByKind(source liveuse.Kind) serviceapi.UsedByKind
}

// Each contract emits its own Timestamp type over time.Time, which goverter cannot copy field by field.
func collectTimestamp(source time.Time) collectapi.Timestamp {
	return collectapi.Timestamp(source)
}

func staffTimestamp(source time.Time) staffapi.Timestamp { return staffapi.Timestamp(source) }

func staffeeTimestamp(source time.Time) staffeeapi.Timestamp {
	return staffeeapi.Timestamp(source)
}

func serviceTimestamp(source time.Time) serviceapi.Timestamp {
	return serviceapi.Timestamp(source)
}

func formsTimestamp(source time.Time) formsapi.Timestamp { return formsapi.Timestamp(source) }
