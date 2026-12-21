// Package mapping converts classified failures to the staff API contract.
package mapping

import (
	"net/http"
	"time"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps a classified failure to the staff API's Problem Details.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:extend optTimestamp
// goverter:extend optDebug
// goverter:extend optNonEmpty
// goverter:extend optNonZero
// goverter:extend github.com/getsphericon/sphericon/gen/staff:NewOptStringFromPtr
// goverter:extend github.com/getsphericon/sphericon/gen/staff:NewOptInt32FromPtr
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// No problem has a type or an instance URI: the code says what it is.
	// goverter:map Type | noURI
	// goverter:map Instance | noURI
	// goverter:map Status Title | title
	// goverter:map Fields Errors
	// goverter:map ServedVersions | noVersions
	Problem(source response.Failure) staffapi.ProblemDetails
	// goverter:map Path Pointer | pointer
	Field(source response.FieldFailure) staffapi.FieldProblem
	Debug(source response.Diagnostics) staffapi.ProblemDebug
	// goverter:enum:transform value
	Code(source validation.Code) staffapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) staffapi.UsedByKind
}

func entityID(key int64) staffapi.EntityID { return convert.ID[staffapi.EntityID](key) }

func noURI() staffapi.OptString { return staffapi.OptString{} }

// noVersions leaves the served versions out: only the external API has versions a request names.
func noVersions() []staffapi.APIVersion { return nil }

func title(status int) staffapi.OptString { return staffapi.NewOptString(http.StatusText(status)) }

func pointer(path response.Path) string { return path.Pointer() }

func optNonEmpty(text string) staffapi.OptString { return convert.OptNonZero[staffapi.OptString](text) }

func optNonZero(number int) staffapi.OptInt32 {
	return convert.OptNonZero[staffapi.OptInt32](narrow.Int32(number))
}

func optTimestamp(at *time.Time) staffapi.OptTimestamp {
	return convert.OptVia[staffapi.OptTimestamp](at, func(at time.Time) staffapi.Timestamp { return staffapi.Timestamp(at) })
}

func optDebug(c Converter, debug *response.Diagnostics) staffapi.OptProblemDebug {
	return convert.OptVia[staffapi.OptProblemDebug](debug, c.Debug)
}
