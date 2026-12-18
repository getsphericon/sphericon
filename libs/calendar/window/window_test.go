package window_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// testingT is a *testing.T or a *rapid.T.
type testingT interface {
	require.TestingT
	Helper()
}

func zone(t testingT, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	return loc
}

func utc(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}

// everyDay is a window open from opens to closes, in minutes of the day, every day of the week.
func everyDay(opens, closes int) window.Window {
	hours := lo.Map(localcalendar.Weekdays, func(day localcalendar.Weekday, _ int) window.OpenHours {
		return window.OpenHours{Day: day, StartMinute: opens, EndMinute: closes}
	})
	return window.NewWindow(hours)
}

// 2027-01-15 is a Friday; New York is five hours behind UTC then, Honolulu ten and Tokyo nine ahead.
func TestTheWindowOpensWhenItIsOpenInEveryZone(t *testing.T) {
	schedule := everyDay(8*60, 20*60)
	cases := []struct {
		name  string
		zones []string
		at    time.Time
		open  bool
		want  time.Time
	}{
		{"open in its one zone", []string{"America/New_York"}, utc(2027, time.January, 15, 14, 0), true, time.Time{}},
		{"22:00 in its one zone waits for 8:00 there", []string{"America/New_York"}, utc(2027, time.January, 16, 3, 0), false, utc(2027, time.January, 16, 13, 0)},
		{"open in one zone waits for the other", []string{"America/New_York", "Pacific/Honolulu"}, utc(2027, time.January, 15, 14, 0), false, utc(2027, time.January, 15, 18, 0)},
		{"a zone that opens while another closes waits for the overlap", []string{"America/New_York", "Asia/Tokyo"}, utc(2027, time.January, 15, 3, 0), false, utc(2027, time.January, 15, 23, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			zones := lo.Map(c.zones, func(name string, _ int) *time.Location { return zone(t, name) })

			got := schedule.Evaluate(c.at, zones)

			require.True(t, got.HasOverlap())
			assert.Equal(t, c.open, got.Open())
			assert.WithinDuration(t, c.want, got.Opens(), 0)
		})
	}
}

// From 9:00 to 17:00, New York and Tokyo are never open at once.
func TestAWindowNeverOpenInEveryZoneAtOnceOpensNone(t *testing.T) {
	schedule := everyDay(9*60, 17*60)
	zones := []*time.Location{zone(t, "America/New_York"), zone(t, "Asia/Tokyo")}

	got := schedule.Evaluate(utc(2027, time.January, 15, 3, 0), zones)

	assert.False(t, got.HasOverlap())
}

// A window open on workdays only, read on a Friday evening, opens on Monday morning.
func TestAWindowClosedOnSomeDaysOpensOnTheNextDayItHas(t *testing.T) {
	workdays := lo.Map([]localcalendar.Weekday{localcalendar.Monday, localcalendar.Tuesday, localcalendar.Wednesday,
		localcalendar.Thursday, localcalendar.Friday}, func(day localcalendar.Weekday, _ int) window.OpenHours {
		return window.OpenHours{Day: day, StartMinute: 9 * 60, EndMinute: 17 * 60}
	})
	schedule := window.NewWindow(workdays)

	got := schedule.Evaluate(utc(2027, time.January, 15, 17, 0), []*time.Location{zone(t, "Europe/Berlin")})

	require.True(t, got.HasOverlap())
	assert.WithinDuration(t, utc(2027, time.January, 18, 8, 0), got.Opens(), 0)
}

// zones hold daylight-saving changes north and south, half-hour offsets and a change at midnight.
var zones = []string{"UTC", "Europe/Berlin", "America/New_York", "Pacific/Honolulu", "Asia/Kolkata", "Asia/Tokyo",
	"Pacific/Auckland", "Australia/Lord_Howe", "America/Santiago", "America/Havana"}

// openInAll is the model of a window: open at t when, in every zone, t reads as a minute inside the
// day's hours.
func openInAll(hours []window.OpenHours, zones []*time.Location, t time.Time) bool {
	for _, loc := range zones {
		local := t.In(loc)
		minute := local.Hour()*60 + local.Minute()
		day := localcalendar.DateOf(local).Weekday()
		if !lo.ContainsBy(hours, func(h window.OpenHours) bool {
			return h.Day == day && h.StartMinute <= minute && minute < h.EndMinute
		}) {
			return false
		}
	}
	return true
}

// firstOpenMinute is the model's first moment from at on, minute by minute, at which the window is
// open in every zone within a week, and whether there is one.
func firstOpenMinute(hours []window.OpenHours, zones []*time.Location, at time.Time) (time.Time, bool) {
	if openInAll(hours, zones, at) {
		return at, true
	}
	for t := at.Truncate(time.Minute).Add(time.Minute); !t.After(at.Add(7 * 24 * time.Hour)); t = t.Add(time.Minute) {
		if openInAll(hours, zones, t) {
			return t, true
		}
	}
	return time.Time{}, false
}

func drawHours(t *rapid.T) []window.OpenHours {
	days := rapid.SliceOfNDistinct(rapid.SampledFrom(localcalendar.Weekdays), 1, 7, func(d localcalendar.Weekday) localcalendar.Weekday { return d }).Draw(t, "days")
	return lo.Map(days, func(day localcalendar.Weekday, _ int) window.OpenHours {
		opens := rapid.IntRange(0, 1439).Draw(t, "opens")
		closes := rapid.IntRange(opens+1, 1440).Draw(t, "closes")
		return window.OpenHours{Day: day, StartMinute: opens, EndMinute: closes}
	})
}

// The moment the window opens is the model's first minute open in every zone, and none is found
// exactly when the model finds none within the week.
func TestTheWindowStartMinuteTheFirstMinuteOpenInEveryZone(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		hours := drawHours(t)
		names := rapid.SliceOfNDistinct(rapid.SampledFrom(zones), 1, 3, func(z string) string { return z }).Draw(t, "zones")
		locs := lo.Map(names, func(name string, _ int) *time.Location { return zone(t, name) })
		at := time.Unix(rapid.Int64Range(1_700_000_000, 1_900_000_000).Draw(t, "at"), 0)

		schedule := window.NewWindow(hours)
		got := schedule.Evaluate(at, locs)

		want, found := firstOpenMinute(hours, locs, at)
		assert.Equal(t, found, got.HasOverlap())
		assert.Equal(t, want.Equal(at), got.Open())
		next := lo.Ternary(want.Equal(at), time.Time{}, want)
		assert.WithinDuration(t, next, got.Opens(), 0)
	})
}

func TestAnAllDayWindowNeverCloses(t *testing.T) {
	schedule := everyDay(0, 24*60)
	got := schedule.Evaluate(utc(2027, time.January, 15, 18, 0), []*time.Location{time.UTC})
	require.True(t, got.Open())
	assert.Nil(t, got.Closes())
}

func TestEvaluateDistinguishesWaitingOpenAndNoOverlap(t *testing.T) {
	places := []*time.Location{zone(t, "America/New_York"), zone(t, "Pacific/Honolulu")}
	at := utc(2027, time.January, 15, 18, 0)
	schedule := everyDay(8*60, 20*60)

	wait := schedule.Evaluate(at.Add(-time.Minute), places)
	require.True(t, wait.HasOverlap())
	assert.False(t, wait.Open())
	assert.WithinDuration(t, at, wait.Opens(), 0)
	assert.Nil(t, wait.Closes())

	now := schedule.Evaluate(at, places)
	require.True(t, now.Open())
	assert.Equal(t, time.Time{}, now.Opens())
	end := now.Closes()
	require.NotNil(t, end)
	assert.Equal(t, utc(2027, time.January, 16, 1, 0), *end)

	narrow := everyDay(8*60, 9*60)
	miss := narrow.Evaluate(at, places)
	assert.False(t, miss.HasOverlap())
}

func TestParseHoursTreatsOnlyAClosingMidnightAsTheDaysEnd(t *testing.T) {
	h, err := window.ParseHours(localcalendar.Monday, "00:00", "00:00")
	require.NoError(t, err)
	assert.Equal(t, window.OpenHours{Day: localcalendar.Monday, StartMinute: 0, EndMinute: 1440}, h)
	opens, closes := h.Times()
	assert.Equal(t, "00:00", opens)
	assert.Equal(t, "00:00", closes)

	for _, tc := range []struct {
		opens, closes string
		want          error
	}{
		{"8:00", "12:00", window.ErrOpens},
		{"08:00", "24:00", window.ErrCloses},
		{"08:00", "08:00", window.ErrHoursOrder},
		{"20:00", "08:00", window.ErrHoursOrder},
	} {
		_, err := window.ParseHours(localcalendar.Monday, tc.opens, tc.closes)
		assert.ErrorIs(t, err, tc.want)
	}
}

func TestAnOpeningAtTheZeroInstantStillOverlaps(t *testing.T) {
	schedule := everyDay(0, 60)
	before := time.Time{}.Add(-time.Minute)
	got := schedule.Evaluate(before, []*time.Location{time.UTC})
	assert.True(t, got.HasOverlap())
}

func FuzzWindowHoursRoundTrip(f *testing.F) {
	f.Add("00:00", "00:00")
	f.Add("08:30", "17:45")
	f.Add("17:00", "08:00")
	f.Add("09:00", "24:00")
	f.Fuzz(func(t *testing.T, opens, closes string) {
		h, err := window.ParseHours(localcalendar.Monday, opens, closes)
		_, startErr := time.Parse("15:04", opens)
		_, endErr := time.Parse("15:04", closes)
		valid := startErr == nil && endErr == nil && len(opens) == 5 && len(closes) == 5
		want := valid && (closes == "00:00" || opens < closes)
		require.Equal(t, want, err == nil)
		from, until := h.Times()
		assert.Equal(t, lo.Ternary(want, opens, "00:00"), from)
		assert.Equal(t, lo.Ternary(want, closes, "00:00"), until)
	})
}

func TestAClosingTimeBelongsToTheCaller(t *testing.T) {
	schedule := everyDay(9*60, 17*60)
	at := utc(2027, time.January, 15, 10, 0)
	got := schedule.Evaluate(at, []*time.Location{time.UTC})
	end := got.Closes()
	require.NotNil(t, end)
	*end = at
	again := got.Closes()
	require.NotNil(t, again)
	assert.Equal(t, utc(2027, time.January, 15, 17, 0), *again)
}
