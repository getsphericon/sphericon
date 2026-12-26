// Package mapping converts classified failures to the staffee API contract.
package mapping

import (
	"net/http"
	"time"

	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps a classified failure to the staffee API's Problem Details.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:extend optTimestamp
// goverter:extend optDebug
// goverter:extend optNonEmpty
// goverter:extend optNonZero
// goverter:extend github.com/getsphericon/sphericon/ee/gen/staffee:NewOptStringFromPtr
// goverter:extend github.com/getsphericon/sphericon/ee/gen/staffee:NewOptInt32FromPtr
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// No problem has a type or an instance URI: the code says what it is.
	// goverter:map Type | noURI
	// goverter:map Instance | noURI
	// goverter:map Status Title | title
	// goverter:map Fields Errors
	// goverter:map ServedVersions | noVersions
	Problem(source response.Failure) staffeeapi.ProblemDetails
	// goverter:map Path Pointer | pointer
	Field(source response.FieldFailure) staffeeapi.FieldProblem
	Debug(source response.Diagnostics) staffeeapi.ProblemDebug
	// goverter:enum:transform value
	Code(source validation.Code) staffeeapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) staffeeapi.UsedByKind
}

func entityID(key int64) staffeeapi.EntityID { return convert.ID[staffeeapi.EntityID](key) }

func noURI() staffeeapi.OptString { return staffeeapi.OptString{} }

// noVersions leaves the served versions out: only the external API has versions a request names.
func noVersions() []staffeeapi.APIVersion { return nil }

func title(status int) staffeeapi.OptString { return staffeeapi.NewOptString(http.StatusText(status)) }

func pointer(path response.Path) string { return path.Pointer() }

func optNonEmpty(text string) staffeeapi.OptString {
	return convert.OptNonZero[staffeeapi.OptString](text)
}

func optNonZero(number int) staffeeapi.OptInt32 {
	return convert.OptNonZero[staffeeapi.OptInt32](narrow.Int32(number))
}

func optTimestamp(at *time.Time) staffeeapi.OptTimestamp {
	return convert.OptVia[staffeeapi.OptTimestamp](at, func(at time.Time) staffeeapi.Timestamp { return staffeeapi.Timestamp(at) })
}

func optDebug(c Converter, debug *response.Diagnostics) staffeeapi.OptProblemDebug {
	return convert.OptVia[staffeeapi.OptProblemDebug](debug, c.Debug)
}
