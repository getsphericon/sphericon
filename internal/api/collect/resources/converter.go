// Package resources translates the generated collect contract into domain values.
package resources

import (
	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// Converter maps observations reported by the Tracker.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend optionalString
type Converter interface {
	// goverter:enum:transform value
	ObservationDevice(source collectapi.OnsiteFormObservationDevice) onsiteformdailyfigures.Device

	// goverter:enum:transform value
	ObservationKind(source collectapi.OnsiteFormObservationKind) onsiteformdef.ObservationKind
	// goverter:enum:transform value
	ObservationStep(source collectapi.OnsiteFormObservationStep) onsiteformdef.Step
	// goverter:map EntryCampaign.Value EntryCampaign
	ResponseContext(source collectapi.FormResponseContext) onsiteforms.ResponseContext
}

func optionalString(source collectapi.OptString) string { return source.Or("") }
