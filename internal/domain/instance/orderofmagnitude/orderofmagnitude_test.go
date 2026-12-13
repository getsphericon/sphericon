package orderofmagnitude_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/instance/orderofmagnitude"
)

// A count is reported as the order of magnitude it falls in, never as itself: each boundary reads on
// the side it belongs to.
func TestACountIsReportedAsItsOrderOfMagnitude(t *testing.T) {
	for count, want := range map[int]telemetryapi.OrderOfMagnitude{
		0:         telemetryapi.OrderOfMagnitude0,
		1:         telemetryapi.OrderOfMagnitude19,
		9:         telemetryapi.OrderOfMagnitude19,
		10:        telemetryapi.OrderOfMagnitude1099,
		99:        telemetryapi.OrderOfMagnitude1099,
		100:       telemetryapi.OrderOfMagnitude100999,
		999:       telemetryapi.OrderOfMagnitude100999,
		1_000:     telemetryapi.OrderOfMagnitude10009999,
		9_999:     telemetryapi.OrderOfMagnitude10009999,
		10_000:    telemetryapi.OrderOfMagnitude1000099999,
		99_999:    telemetryapi.OrderOfMagnitude1000099999,
		100_000:   telemetryapi.OrderOfMagnitude100000999999,
		999_999:   telemetryapi.OrderOfMagnitude100000999999,
		1_000_000: telemetryapi.OrderOfMagnitude1000000,
	} {
		assert.Equal(t, want, orderofmagnitude.Of(count), "%d", count)
	}
}
