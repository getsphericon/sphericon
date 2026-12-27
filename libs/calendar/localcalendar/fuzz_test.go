package localcalendar_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// hhmm is the local time decision 6 of #1613 takes: HH:MM in whole minutes, 00:00 to 23:59.
var hhmm = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// A local time comes from a request or an agent: it is taken exactly when it is HH:MM.
func FuzzALocalTimeIsTakenOnlyAsHHMM(f *testing.F) {
	for _, seed := range []string{"09:00", "00:00", "23:59", "24:00", "9:00", "10:60", "10:00:00", "", "+1:00", "1٠:00"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, localTime string) {
		_, err := localcalendar.NewTimeOfDay(localTime, nil)

		taken := err == nil
		want := hhmm.MatchString(localTime)
		assert.Equal(t, want, taken, "%q", localTime)
	})
}

// The two readers of an ISO form agree: what holds a date is a moment too.
func FuzzAnISODateIsAnISOMoment(f *testing.F) {
	for _, seed := range []string{"2026-01-15T20:00:00Z", "2026-01-15T23:00:00-05:00", "2026-01-15T23:30:00", "2026-01-15", "01/15/2026", "2026-02-30", "tomorrow", ""} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value string) {
		_, dated := localcalendar.ISODate(value, time.UTC)

		_, err := localcalendar.ISOMoment(value, time.UTC)
		assert.True(t, !dated || err == nil, "%q", value)
	})
}
