// Package orderofmagnitude rounds a count to its order of magnitude, the one place the Telemetry
// report (ADR 0032) drops an exact number: the report's counts go out only as the band they fall in.
package orderofmagnitude

import telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"

// Of is the order of magnitude n falls in, as the Telemetry contract names it.
func Of(n int) telemetryapi.OrderOfMagnitude {
	switch {
	case n <= 0:
		return telemetryapi.OrderOfMagnitude0
	case n < 10:
		return telemetryapi.OrderOfMagnitude19
	case n < 100:
		return telemetryapi.OrderOfMagnitude1099
	case n < 1_000:
		return telemetryapi.OrderOfMagnitude100999
	case n < 10_000:
		return telemetryapi.OrderOfMagnitude10009999
	case n < 100_000:
		return telemetryapi.OrderOfMagnitude1000099999
	case n < 1_000_000:
		return telemetryapi.OrderOfMagnitude100000999999
	}
	return telemetryapi.OrderOfMagnitude1000000
}
