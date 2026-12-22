// Package mapping converts classified failures to the external API contract.
package mapping

import (
	"net/http"
	"time"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// Converter maps a classified failure to the external API's Problem Details.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend entityID
// goverter:extend optTimestamp
// goverter:extend optDebug
// goverter:extend optKeyRotation
// goverter:extend optNonEmpty
// goverter:extend optNonZero
// goverter:extend github.com/getsphericon/sphericon/gen/external:NewOptStringFromPtr
// goverter:extend github.com/getsphericon/sphericon/gen/external:NewOptInt32FromPtr
// goverter:useZeroValueOnPointerInconsistency
type Converter interface {
	// No problem has a type or an instance URI: the code says what it is.
	// goverter:map Type | noURI
	// goverter:map Instance | noURI
	// goverter:map Status Title | title
	// goverter:map Fields Errors
	// goverter:map Code ServedVersions | servedVersions
	Problem(source response.Failure) externalapi.ProblemDetails
	// goverter:map Path Pointer | pointer
	Field(source response.FieldFailure) externalapi.FieldProblem
	Debug(source response.Diagnostics) externalapi.ProblemDebug
	// goverter:enum:transform value
	Code(source validation.Code) externalapi.ProblemCode
	// goverter:enum:transform value
	UsedByKind(source liveuse.Kind) externalapi.UsedByKind
}

func entityID(key int64) externalapi.EntityID { return convert.ID[externalapi.EntityID](key) }

func noURI() externalapi.OptString { return externalapi.OptString{} }

func title(status int) externalapi.OptString {
	return externalapi.NewOptString(http.StatusText(status))
}

func pointer(path response.Path) string { return path.Pointer() }

func optNonEmpty(text string) externalapi.OptString {
	return convert.OptNonZero[externalapi.OptString](text)
}

func optNonZero(number int) externalapi.OptInt32 {
	return convert.OptNonZero[externalapi.OptInt32](narrow.Int32(number))
}

func optTimestamp(at *time.Time) externalapi.OptTimestamp {
	return convert.OptVia[externalapi.OptTimestamp](at, func(at time.Time) externalapi.Timestamp { return externalapi.Timestamp(at) })
}

func optDebug(c Converter, debug *response.Diagnostics) externalapi.OptProblemDebug {
	return convert.OptVia[externalapi.OptProblemDebug](debug, c.Debug)
}

func optKeyRotation(rotation *response.KeyRotation) externalapi.OptKeyRotationRefusal {
	return convert.OptVia[externalapi.OptKeyRotationRefusal](rotation, func(r response.KeyRotation) externalapi.KeyRotationRefusal {
		return externalapi.KeyRotationRefusal{
			StartedAt:            externalapi.Timestamp(r.StartedAt),
			PreviousKeyExpiresAt: externalapi.Timestamp(r.PreviousKeyExpiresAt),
		}
	})
}

// servedVersions names the versions a request may ask for, only to one that asked for another.
func servedVersions(code validation.Code) []externalapi.APIVersion {
	if code != validation.CodeUnknownAPIVersion {
		return nil
	}
	versions := make([]externalapi.APIVersion, len(apiversion.Versions))
	for i, version := range apiversion.Versions {
		versions[i] = externalapi.APIVersion(version)
	}
	return versions
}
