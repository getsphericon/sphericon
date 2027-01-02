package occurrenceskip_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/occurrenceskip"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

func TestAnOccurrenceIsLateOnceMoreThanAnHourHasPassed(t *testing.T) {
	at := time.Date(2026, time.October, 26, 13, 0, 0, 0, time.UTC)

	assert.False(t, occurrenceskip.Late(at, at))
	assert.False(t, occurrenceskip.Late(at, at.Add(time.Hour)))
	assert.True(t, occurrenceskip.Late(at, at.Add(time.Hour+time.Microsecond)))
}

func TestTheReasonOfAnOccurrenceUnderAHold(t *testing.T) {
	cases := []struct {
		hold holdreason.Reason
		want seriesdef.SkipReason
	}{
		{holdreason.NoIntegration, seriesdef.SkipNotSendable},
		{holdreason.TemplateUnavailable, seriesdef.SkipNotSendable},
		{holdreason.WorkspaceSuspended, seriesdef.SkipHeld},
		{holdreason.StaffHold, seriesdef.SkipHeld},
		{holdreason.NoConnection, seriesdef.SkipHeld},
		{holdreason.ProviderStopped, seriesdef.SkipHeld},
		{holdreason.ProviderRefused, seriesdef.SkipHeld},
	}
	for _, c := range cases {
		t.Run(string(c.hold), func(t *testing.T) {
			assert.Equal(t, c.want, occurrenceskip.UnderHold(c.hold))
		})
	}
}
