// Package mapping holds the goverter converter of the problem package (internal/api/problem).
package mapping

import (
	"github.com/getsphericon/sphericon/ent"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// SiteEntityID is the EntityID a row's key is written as in the site's problem details.
func SiteEntityID(key int64) siteapi.EntityID { return convert.ID[siteapi.EntityID](key) }

// Converter maps what a refusal names to the problem model's members, and the site's problem,
// which Of builds, to the same model of every other surface: each contract emits its own Go types
// of the one ProblemDetails of typespec/common. The generated implementation (ConverterImpl)
// lives in converter_gen.go.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend SiteEntityID
// goverter:extend externalTimestamp
// goverter:extend collectTimestamp
// goverter:extend formsTimestamp
// goverter:extend staffTimestamp
// goverter:extend staffeeTimestamp
// goverter:extend serviceTimestamp
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	SoleOwnedWorkspace(source *ent.Workspace) siteapi.SoleOwnedWorkspace
	// goverter:useEmptyOnNil:slice
	SoleOwnedWorkspaces(source []*ent.Workspace) []siteapi.SoleOwnedWorkspace
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) siteapi.UsedByKind
	// goverter:enum:transform value
	Code(source validation.Code) siteapi.ProblemCode

	External(source *siteapi.ProblemDetails) externalapi.ProblemDetails
	Collect(source *siteapi.ProblemDetails) collectapi.ProblemDetails
	Forms(source *siteapi.ProblemDetails) formsapi.ProblemDetails
	Staff(source *siteapi.ProblemDetails) staffapi.ProblemDetails
	Staffee(source *siteapi.ProblemDetails) staffeeapi.ProblemDetails
	Service(source *siteapi.ProblemDetails) serviceapi.ProblemDetails

	// goverter:enum:transform value
	ExternalCode(source siteapi.ProblemCode) externalapi.ProblemCode
	// goverter:enum:transform value
	CollectCode(source siteapi.ProblemCode) collectapi.ProblemCode
	// goverter:enum:transform value
	FormsCode(source siteapi.ProblemCode) formsapi.ProblemCode
	// goverter:enum:transform value
	StaffCode(source siteapi.ProblemCode) staffapi.ProblemCode
	// goverter:enum:transform value
	StaffeeCode(source siteapi.ProblemCode) staffeeapi.ProblemCode
	// goverter:enum:transform value
	ServiceCode(source siteapi.ProblemCode) serviceapi.ProblemCode

	// goverter:enum:transform value
	ExternalUsedByKind(source siteapi.UsedByKind) externalapi.UsedByKind
	// goverter:enum:transform value
	CollectUsedByKind(source siteapi.UsedByKind) collectapi.UsedByKind
	// goverter:enum:transform value
	FormsUsedByKind(source siteapi.UsedByKind) formsapi.UsedByKind
	// goverter:enum:transform value
	StaffUsedByKind(source siteapi.UsedByKind) staffapi.UsedByKind
	// goverter:enum:transform value
	StaffeeUsedByKind(source siteapi.UsedByKind) staffeeapi.UsedByKind
	// goverter:enum:transform value
	ServiceUsedByKind(source siteapi.UsedByKind) serviceapi.UsedByKind

	// goverter:enum:transform value
	ExternalAPIVersion(source siteapi.APIVersion) externalapi.APIVersion
	// goverter:enum:transform value
	CollectAPIVersion(source siteapi.APIVersion) collectapi.APIVersion
	// goverter:enum:transform value
	FormsAPIVersion(source siteapi.APIVersion) formsapi.APIVersion
	// goverter:enum:transform value
	StaffAPIVersion(source siteapi.APIVersion) staffapi.APIVersion
	// goverter:enum:transform value
	StaffeeAPIVersion(source siteapi.APIVersion) staffeeapi.APIVersion
	// goverter:enum:transform value
	ServiceAPIVersion(source siteapi.APIVersion) serviceapi.APIVersion
}

// Each contract emits its own Timestamp type over time.Time, which goverter cannot copy field by field.
func externalTimestamp(source siteapi.Timestamp) externalapi.Timestamp {
	return externalapi.Timestamp(source)
}

func collectTimestamp(source siteapi.Timestamp) collectapi.Timestamp {
	return collectapi.Timestamp(source)
}

func staffTimestamp(source siteapi.Timestamp) staffapi.Timestamp { return staffapi.Timestamp(source) }

func staffeeTimestamp(source siteapi.Timestamp) staffeeapi.Timestamp {
	return staffeeapi.Timestamp(source)
}

func serviceTimestamp(source siteapi.Timestamp) serviceapi.Timestamp {
	return serviceapi.Timestamp(source)
}

func formsTimestamp(source siteapi.Timestamp) formsapi.Timestamp { return formsapi.Timestamp(source) }
