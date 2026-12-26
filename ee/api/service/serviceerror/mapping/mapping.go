// Package mapping converts classified failures to the service API contract.
package mapping

import (
	"net/http"
	"time"

	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps a classified failure to the service API's Problem Details.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:extend optTimestamp
// goverter:extend optDebug
// goverter:extend optNonEmpty
// goverter:extend optNonZero
// goverter:extend github.com/getsphericon/sphericon/ee/gen/service:NewOptStringFromPtr
// goverter:extend github.com/getsphericon/sphericon/ee/gen/service:NewOptInt32FromPtr
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// No problem has a type or an instance URI: the code says what it is.
	// goverter:map Type | noURI
	// goverter:map Instance | noURI
	// goverter:map Status Title | title
	// goverter:map Fields Errors
	// goverter:map ServedVersions | noVersions
	Problem(source response.Failure) serviceapi.ProblemDetails
	// goverter:map Path Pointer | pointer
	Field(source response.FieldFailure) serviceapi.FieldProblem
	Debug(source response.Diagnostics) serviceapi.ProblemDebug
	// goverter:enum:transform value
	Code(source validation.Code) serviceapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) serviceapi.UsedByKind
}

func entityID(key int64) serviceapi.EntityID { return convert.ID[serviceapi.EntityID](key) }

func noURI() serviceapi.OptString { return serviceapi.OptString{} }

// noVersions leaves the served versions out: only the external API has versions a request names.
func noVersions() []serviceapi.APIVersion { return nil }

func title(status int) serviceapi.OptString { return serviceapi.NewOptString(http.StatusText(status)) }

func pointer(path response.Path) string { return path.Pointer() }

func optNonEmpty(text string) serviceapi.OptString {
	return convert.OptNonZero[serviceapi.OptString](text)
}

func optNonZero(number int) serviceapi.OptInt32 {
	return convert.OptNonZero[serviceapi.OptInt32](narrow.Int32(number))
}

func optTimestamp(at *time.Time) serviceapi.OptTimestamp {
	return convert.OptVia[serviceapi.OptTimestamp](at, func(at time.Time) serviceapi.Timestamp { return serviceapi.Timestamp(at) })
}

func optDebug(c Converter, debug *response.Diagnostics) serviceapi.OptProblemDebug {
	return convert.OptVia[serviceapi.OptProblemDebug](debug, c.Debug)
}
