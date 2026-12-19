package sendpolicy_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// The channel's windows are open all day; Germany's numbers only from 9:00 to 17:00 on workdays.
// 2027-01-15 is a Friday; Berlin is an hour ahead of UTC then.
const (
	bostonNumber = "+16175550142"
	berlinNumber = "+49301234567"
	// globalNumber is a global service number: of no country, so in no zone.
	globalNumber = "+80012345678"
)

var friday = time.Date(2027, time.January, 15, 10, 0, 0, 0, time.UTC)

func hours(opens, closes string, days ...localcalendar.Weekday) window.Window {
	hs := make([]window.OpenHours, 0, len(days))
	for _, d := range days {
		h, err := window.ParseHours(d, opens, closes)
		if err != nil {
			panic(err)
		}
		hs = append(hs, h)
	}
	return window.NewWindow(hs)
}

var allDays = []localcalendar.Weekday{
	localcalendar.Monday, localcalendar.Tuesday, localcalendar.Wednesday, localcalendar.Thursday,
	localcalendar.Friday, localcalendar.Saturday, localcalendar.Sunday,
}

func smsRule() sendpolicy.WindowRule {
	own := hours("00:00", "00:00", allDays...)
	return sendpolicy.NewWindowRule(true, &own, map[string]window.Window{
		"DE": hours("09:00", "17:00", allDays[:5]...),
	})
}

func judge(t *testing.T, rule sendpolicy.WindowRule, number string, contactZone *string, at time.Time) sendpolicy.Judgement {
	t.Helper()
	j, err := rule.Judge(number, contactZone, at)
	require.NoError(t, err)
	return j
}

func TestACountrysWindowOutranksTheChannelsForItsNumbers(t *testing.T) {
	saturday := time.Date(2027, time.January, 16, 12, 0, 0, 0, time.UTC)

	german := judge(t, smsRule(), berlinNumber, nil, saturday)
	american := judge(t, smsRule(), bostonNumber, nil, saturday)

	assert.False(t, german.Open)
	assert.WithinDuration(t, time.Date(2027, time.January, 18, 8, 0, 0, 0, time.UTC), german.Opens, 0, "Monday at 9:00 in Berlin")
	assert.True(t, american.Open, "the Channel's window holds the other numbers")
}

// A Channel that takes no country's window judges by its own.
func TestAChannelThatTakesNoCountryIgnoresTheCountriesWindows(t *testing.T) {
	own := hours("00:00", "00:00", allDays...)
	rule := sendpolicy.NewWindowRule(false, &own, map[string]window.Window{"DE": hours("09:00", "17:00", allDays[:5]...)})

	j := judge(t, rule, berlinNumber, nil, time.Date(2027, time.January, 16, 12, 0, 0, 0, time.UTC))

	assert.True(t, j.Open)
}

// A Contact's time zone narrows the window: at 11:00 in Berlin it is 5:00 in New York, so a Berlin
// number of a Contact in New York waits for 9:00 there, 15:00 in Berlin.
func TestAContactsTimeZoneKeepsTheWindowClosedWhereItIsNight(t *testing.T) {
	j := judge(t, smsRule(), berlinNumber, new("America/New_York"), friday)

	assert.False(t, j.Open)
	assert.WithinDuration(t, time.Date(2027, time.January, 15, 14, 0, 0, 0, time.UTC), j.Opens, 0)
}

func TestAContactsTimeZoneThatIsNoZoneCountsForNothing(t *testing.T) {
	j := judge(t, smsRule(), berlinNumber, new("Mars/Olympus_Mons"), friday)

	assert.True(t, j.Open)
}

// From 9:00 to 17:00 in Berlin and in Tokyo, no moment is open in both.
func TestANumberWhoseZonesNeverShareAnOpenMomentHasNoLocalTime(t *testing.T) {
	j := judge(t, smsRule(), berlinNumber, new("Asia/Tokyo"), friday)

	assert.True(t, j.NoLocalTime)
	assert.False(t, j.Open)
	assert.True(t, j.Opens.IsZero(), "no moment opens: not one at the zero time")
}

// A global service number is in no zone: a Contact's valid time zone is then the one zone the
// recipient may be in, and the window is judged there alone.
func TestANumberInNoZoneIsJudgedByTheContactsZoneAlone(t *testing.T) {
	j := judge(t, smsRule(), globalNumber, new("America/New_York"), friday)

	assert.False(t, j.NoLocalTime)
	assert.True(t, j.Open)
	assert.Equal(t, 1, j.Zones)
}

// A global service number of a Contact with no valid time zone is in no zone at all: it has no local
// time.
func TestANumberInNoZoneWithoutTheContactsZoneHasNoLocalTime(t *testing.T) {
	none := judge(t, smsRule(), globalNumber, nil, friday)
	invalid := judge(t, smsRule(), globalNumber, new("Mars/Olympus_Mons"), friday)

	assert.True(t, none.NoLocalTime)
	assert.Zero(t, none.Zones)
	assert.True(t, invalid.NoLocalTime)
}

// A Boston number is in one zone, and a Contact in New York adds none; a Contact in Los Angeles
// adds hers.
func TestAWindowJudgedByOneZoneSaysSo(t *testing.T) {
	alone := judge(t, smsRule(), bostonNumber, nil, friday)
	sameZone := judge(t, smsRule(), bostonNumber, new("America/New_York"), friday)
	otherZone := judge(t, smsRule(), bostonNumber, new("America/Los_Angeles"), friday)

	assert.Equal(t, 1, alone.Zones)
	assert.Equal(t, 1, sameZone.Zones)
	assert.Equal(t, 2, otherZone.Zones)
}

// No law sets hours for email: no window holds it.
func TestARuleWithNoWindowIsOpenAtEveryMoment(t *testing.T) {
	rule := sendpolicy.NewWindowRule(false, nil, map[string]window.Window{})

	j := judge(t, rule, "ada@example.com", nil, time.Date(2027, time.January, 16, 3, 0, 0, 0, time.UTC))

	assert.True(t, j.Open)
	assert.False(t, j.Windowed)
}

// A toll-free number maps to no zone of its country, so it is judged by every zone of the United
// States, Honolulu's included: at 10:00 in New York it is night there, so the window waits for 8:00
// in Honolulu.
func TestANumberWhosePrefixMapsNoZoneWaitsForEveryZoneOfItsCountry(t *testing.T) {
	own := hours("08:00", "20:00", allDays...)
	rule := sendpolicy.NewWindowRule(true, &own, nil)

	j := judge(t, rule, "+18005550142", nil, time.Date(2027, time.January, 15, 15, 0, 0, 0, time.UTC))

	assert.False(t, j.Open)
	assert.Greater(t, j.Zones, 1)
	assert.WithinDuration(t, time.Date(2027, time.January, 15, 18, 0, 0, 0, time.UTC), j.Opens, 0, "8:00 in Honolulu")
}
