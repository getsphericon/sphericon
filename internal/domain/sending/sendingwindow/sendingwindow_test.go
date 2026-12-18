package sendingwindow_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Globex's texts may go at any hour, but Germany's numbers only from 9:00 to 17:00 on workdays
// (fixtures/sending_windows.yml). 2027-01-15 is a Friday; Berlin is an hour ahead of UTC then.
const (
	bostonNumber = "+16175550142"
	berlinNumber = "+49301234567"
	// globalNumber is a global service number: of no country, so in no zone.
	globalNumber = "+80012345678"
)

var friday = time.Date(2027, time.January, 15, 10, 0, 0, 0, time.UTC)

func globexSMS(t *testing.T, env *testhelper.TestEnv) sendingwindow.Rule {
	t.Helper()
	rule, err := sendingwindow.New().Rule(t.Context(), env.DB.Scoped(fixtures.GlobexID), channels.SMS)
	require.NoError(t, err)
	return rule
}

func judge(t *testing.T, rule sendingwindow.Rule, number string, contactZone *string, at time.Time) sendingwindow.Judgement {
	t.Helper()
	j, err := rule.Judge(number, contactZone, at)
	require.NoError(t, err)
	return j
}

func TestACountrysWindowOutranksTheChannelsForItsNumbers(t *testing.T) {
	env := testhelper.Setup(t)
	rule := globexSMS(t, env)
	saturday := time.Date(2027, time.January, 16, 12, 0, 0, 0, time.UTC)

	german := judge(t, rule, berlinNumber, nil, saturday)
	american := judge(t, rule, bostonNumber, nil, saturday)

	assert.False(t, german.Open)
	assert.WithinDuration(t, time.Date(2027, time.January, 18, 8, 0, 0, 0, time.UTC), german.Opens, 0, "Monday at 9:00 in Berlin")
	assert.True(t, american.Open, "the Channel's window holds the other numbers")
}

// A Contact's time zone narrows the window: at 11:00 in Berlin it is 5:00 in New York, so a Berlin
// number of a Contact in New York waits for 9:00 there, 15:00 in Berlin.
func TestAContactsTimeZoneKeepsTheWindowClosedWhereItIsNight(t *testing.T) {
	env := testhelper.Setup(t)

	j := judge(t, globexSMS(t, env), berlinNumber, new("America/New_York"), friday)

	assert.False(t, j.Open)
	assert.WithinDuration(t, time.Date(2027, time.January, 15, 14, 0, 0, 0, time.UTC), j.Opens, 0)
}

func TestAContactsTimeZoneThatIsNoZoneCountsForNothing(t *testing.T) {
	env := testhelper.Setup(t)

	j := judge(t, globexSMS(t, env), berlinNumber, new("Mars/Olympus_Mons"), friday)

	assert.True(t, j.Open)
}

// From 9:00 to 17:00 in Berlin and in Tokyo, no moment is open in both.
func TestANumberWhoseZonesNeverShareAnOpenMomentHasNoLocalTime(t *testing.T) {
	env := testhelper.Setup(t)

	j := judge(t, globexSMS(t, env), berlinNumber, new("Asia/Tokyo"), friday)

	assert.True(t, j.NoLocalTime)
	assert.False(t, j.Open)
	assert.True(t, j.Opens.IsZero(), "no moment opens: not one at the zero time")
}

// A global service number is in no zone: a Contact's valid time zone is then the one zone the
// recipient may be in, and the window is judged there alone.
func TestANumberInNoZoneIsJudgedByTheContactsZoneAlone(t *testing.T) {
	env := testhelper.Setup(t)

	j := judge(t, globexSMS(t, env), globalNumber, new("America/New_York"), friday)

	assert.False(t, j.NoLocalTime)
	assert.True(t, j.Open)
	assert.Equal(t, 1, j.Zones)
}

// A global service number of a Contact with no valid time zone is in no zone at all: it has no local
// time.
func TestANumberInNoZoneWithoutTheContactsZoneHasNoLocalTime(t *testing.T) {
	env := testhelper.Setup(t)

	none := judge(t, globexSMS(t, env), globalNumber, nil, friday)
	invalid := judge(t, globexSMS(t, env), globalNumber, new("Mars/Olympus_Mons"), friday)

	assert.True(t, none.NoLocalTime)
	assert.Zero(t, none.Zones)
	assert.True(t, invalid.NoLocalTime)
}

// A Boston number is in one zone, and a Contact in New York adds none; a Contact in Los Angeles
// adds hers.
func TestAWindowJudgedByOneZoneSaysSo(t *testing.T) {
	env := testhelper.Setup(t)
	rule := globexSMS(t, env)

	alone := judge(t, rule, bostonNumber, nil, friday)
	sameZone := judge(t, rule, bostonNumber, new("America/New_York"), friday)
	otherZone := judge(t, rule, bostonNumber, new("America/Los_Angeles"), friday)

	assert.Equal(t, 1, alone.Zones)
	assert.Equal(t, 1, sameZone.Zones)
	assert.Equal(t, 2, otherZone.Zones)
}

// No law sets hours for email: no window holds it.
func TestAChannelWithNoWindowIsOpenAtEveryMoment(t *testing.T) {
	env := testhelper.Setup(t)
	rule, err := sendingwindow.New().Rule(t.Context(), env.DB.Scoped(fixtures.GlobexID), channels.Email)
	require.NoError(t, err)

	j := judge(t, rule, "ada@example.com", nil, time.Date(2027, time.January, 16, 3, 0, 0, 0, time.UTC))

	assert.True(t, j.Open)
	assert.False(t, j.Windowed)
}
