// Package secretoverlap is the overlap of a Webhook endpoint's Key rotation (ADR 0345, ADR 0312):
// how long the secret a rotation replaced keeps signing beside the new one, and whether it still
// does. Both the rotation, which is refused while the overlap runs, and the signing of a delivery
// read it from here.
package secretoverlap

import "time"

// Duration is how long the previous secret signs beside the new one: a day covers a redeploy of a
// receiver, and a longer one would leave a leaked secret valid for longer.
const Duration = 24 * time.Hour

// Runs reports whether the overlap that ends at end is still running at now: a previous secret
// signs until its end, and a nil end is a secret that was never rotated.
func Runs(end *time.Time, now time.Time) bool {
	return end != nil && end.After(now)
}

// End is when the overlap of a rotation that starts at start ends.
func End(start time.Time) time.Time {
	return start.Add(Duration)
}
