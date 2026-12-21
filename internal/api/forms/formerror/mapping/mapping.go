// Package mapping converts classified failures to the forms API contract.
package mapping

import (
	"net/http"
	"time"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Converter maps a classified failure to the forms API's Problem Details.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:extend optTimestamp
// goverter:extend optDebug
// goverter:extend optNonEmpty
// goverter:extend optNonZero
// goverter:extend github.com/getsphericon/sphericon/gen/forms:NewOptStringFromPtr
// goverter:extend github.com/getsphericon/sphericon/gen/forms:NewOptInt32FromPtr
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// No problem has a type or an instance URI: the code says what it is.
	// goverter:map Type | noURI
	// goverter:map Instance | noURI
	// goverter:map Status Title | title
	// goverter:map Fields Errors
	// goverter:map ServedVersions | noVersions
	Problem(source response.Failure) formsapi.ProblemDetails
	// goverter:map Path Pointer | pointer
	Field(source response.FieldFailure) formsapi.FieldProblem
	Debug(source response.Diagnostics) formsapi.ProblemDebug
	// goverter:enum:transform value
	Code(source validation.Code) formsapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) formsapi.UsedByKind
}

func entityID(key int64) formsapi.EntityID { return convert.ID[formsapi.EntityID](key) }

func noURI() formsapi.OptString { return formsapi.OptString{} }

// noVersions leaves the served versions out: only the external API has versions a request names.
func noVersions() []formsapi.APIVersion { return nil }

func title(status int) formsapi.OptString { return formsapi.NewOptString(http.StatusText(status)) }

func pointer(path response.Path) string { return path.Pointer() }

func optNonEmpty(text string) formsapi.OptString { return convert.OptNonZero[formsapi.OptString](text) }

func optNonZero(number int) formsapi.OptInt32 {
	return convert.OptNonZero[formsapi.OptInt32](narrow.Int32(number))
}

func optTimestamp(at *time.Time) formsapi.OptTimestamp {
	return convert.OptVia[formsapi.OptTimestamp](at, func(at time.Time) formsapi.Timestamp { return formsapi.Timestamp(at) })
}

func optDebug(c Converter, debug *response.Diagnostics) formsapi.OptProblemDebug {
	return convert.OptVia[formsapi.OptProblemDebug](debug, c.Debug)
}
