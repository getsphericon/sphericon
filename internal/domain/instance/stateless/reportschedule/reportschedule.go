// Package reportschedule decides when the Instance sends its Telemetry report (ADR 0032).
package reportschedule

import (
	"hash/fnv"
	"time"
)

const (
	// interval is how often an Instance reports: once a day.
	interval = 24 * time.Hour
	// spread is the length of the window an Instance's Telemetry report time is spread over,
	// so Instances that started together do not all report in the same minute.
	spread = 6 * time.Hour
)

// Offset is how far into the day (UTC) the Instance with instanceID sends its Telemetry
// report: a fixed 0 to 6 hours derived from its Instance id, so it is the same every day and
// after every restart.
func Offset(instanceID string) time.Duration {
	h := fnv.New64a()
	_, _ = h.Write([]byte(instanceID))
	return (time.Duration(h.Sum64() % uint64(spread))).Truncate(time.Second)
}

// Due is whether a report is due at now, for the Instance whose notice was acknowledged at
// acknowledgedAt and whose last report went out at lastSentAt (nil when none has). The first one
// goes out once the Instance's offset (Offset) has passed since its notice was acknowledged
// (never at the first tick). After that the report goes out in the day's slot, midnight UTC plus
// the offset, and at least half a day after the last one, so the time of day does not drift and a
// first report sent late in the day is not followed by a second a few hours later.
func Due(instanceID string, acknowledgedAt time.Time, lastSentAt *time.Time, now time.Time) bool {
	offset := Offset(instanceID)
	if lastSentAt == nil {
		return now.Sub(acknowledgedAt) >= offset
	}
	slot := now.UTC().Truncate(interval).Add(offset)
	if slot.After(now) {
		slot = slot.Add(-interval)
	}
	return lastSentAt.Before(slot) && now.Sub(*lastSentAt) >= interval/2
}
