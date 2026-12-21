// Package resources translates the generated collect contract into domain values.
package resources

import (
	"time"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// Converter maps observations reported by the Tracker.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend optionalString
// goverter:extend timestampOut
type Converter interface {
	// goverter:enum:transform value
	ObservationDevice(source collectapi.OnsiteFormObservationDevice) onsiteformdef.FigureDevice

	// goverter:enum:transform value
	ObservationKind(source collectapi.OnsiteFormObservationKind) onsiteformdef.ObservationKind
	// goverter:enum:transform value
	ObservationStep(source collectapi.OnsiteFormObservationStep) onsiteformdef.Step
	// goverter:map EntryCampaign.Value EntryCampaign
	ResponseContext(source collectapi.FormResponseContext) onsiteforms.ResponseContext

	TelegramStartLink(source integrations.StartLink) *collectapi.CollectTelegramStartLink
}

func timestampOut(t time.Time) collectapi.Timestamp { return collectapi.Timestamp(t) }

func optionalString(source collectapi.OptString) string { return source.Or("") }
