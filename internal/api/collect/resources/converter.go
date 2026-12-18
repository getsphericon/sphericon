// Package resources translates the generated collect contract into domain values.
package resources

import (
	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
)

// Converter maps the device reported by the Tracker.
//
// goverter:converter
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
type Converter interface {
	// goverter:enum:transform value
	ObservationDevice(source collectapi.OnsiteFormObservationDevice) onsiteformdailyfigures.Device
}
