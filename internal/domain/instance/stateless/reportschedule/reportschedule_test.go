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
