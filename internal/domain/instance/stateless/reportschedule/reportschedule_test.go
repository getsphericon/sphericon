package reportschedule_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/instance/stateless/reportschedule"
)

// An Instance reports at a fixed time of day: the same offset for its id every time, within the
// six hours the reports are spread over.
func TestOffsetIsAStableTimeOfDayDerivedFromTheInstanceID(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		id := rapid.String().Draw(rt, "id")

		first, second := reportschedule.Offset(id), reportschedule.Offset(id)

		assert.Equalf(rt, first, second, "%q: the offset is stable", id)
		assert.GreaterOrEqual(rt, first, time.Duration(0))
		assert.Less(rt, first, 6*time.Hour)
	})
}

// instance is an Instance whose offset is 36 minutes and 17 seconds: the FNV-1a hash of its id,
// worked out apart from the package.
const (
	instance = "instance-1"
	offset   = 36*time.Minute + 17*time.Second
)

func TestOffsetSurvivesARestart(t *testing.T) {
	assert.Equal(t, offset, reportschedule.Offset(instance))
}

func TestTheFirstReportIsDueOnceTheOffsetHasPassedSinceTheNotice(t *testing.T) {
	acknowledged := time.Date(2026, 11, 1, 15, 0, 0, 0, time.UTC)

	assert.False(t, reportschedule.Due(instance, acknowledged, nil, acknowledged))
	assert.False(t, reportschedule.Due(instance, acknowledged, nil, acknowledged.Add(offset-time.Second)))
	assert.True(t, reportschedule.Due(instance, acknowledged, nil, acknowledged.Add(offset)))
}

func TestALaterReportIsDueInTheDaysSlot(t *testing.T) {
	midnight := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	slot := midnight.Add(offset)
	tests := []struct {
		name string
		last time.Time
		now  time.Time
		want bool
	}{
		{"at the slot, a day after the last", slot.Add(-24 * time.Hour), slot, true},
		{"a second before the slot", slot.Add(-24 * time.Hour), slot.Add(-time.Second), false},
		{"sent in this slot already", slot, slot.Add(23 * time.Hour), false},
		{"half a day after a report sent late the day before", slot.Add(-12 * time.Hour), slot, true},
		{"less than half a day after it", slot.Add(-12*time.Hour + time.Second), slot, false},
		{"the slot missed yesterday, before today's", slot.Add(-72 * time.Hour), midnight, true},
		{"the slot read in another time zone", slot.Add(-24 * time.Hour), slot.In(time.FixedZone("UTC-8", -8*3600)), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, reportschedule.Due(instance, time.Time{}, &tt.last, tt.now))
		})
	}
}
