package localspan_test

import (
	"archive/zip"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/localspan"
	"github.com/getsphericon/sphericon/internal/vocabulary/localcalendar"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

func TestTheSpanRunsFromTheTimeInTheEastmostZoneToTheTimeInTheWestmost(t *testing.T) {
	cases := []struct {
		name       string
		date       localcalendar.Date
		time       string
		start, end time.Time
	}{
		{"ten in the morning", localcalendar.NewDate(2026, time.November, 21), "10:00",
			time.Date(2026, time.November, 20, 20, 0, 0, 0, time.UTC), time.Date(2026, time.November, 21, 22, 0, 0, 0, time.UTC)},
		{"midnight", localcalendar.NewDate(2026, time.November, 21), "00:00",
			time.Date(2026, time.November, 20, 10, 0, 0, 0, time.UTC), time.Date(2026, time.November, 21, 12, 0, 0, 0, time.UTC)},
		{"the last minute of the year", localcalendar.NewDate(2026, time.December, 31), "23:59",
			time.Date(2026, time.December, 31, 9, 59, 0, 0, time.UTC), time.Date(2027, time.January, 1, 11, 59, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			span, err := localspan.Of(c.date, c.time)

			require.NoError(t, err)
			assert.True(t, c.start.Equal(span.Start), "starts %v, not %v", span.Start, c.start)
			assert.True(t, c.end.Equal(span.End), "ends %v, not %v", span.End, c.end)
			assert.Equal(t, 26*time.Hour, span.End.Sub(span.Start))
		})
	}
}

func TestATimeOfDayThatIsNoneIsRefused(t *testing.T) {
	_, err := localspan.Of(localcalendar.NewDate(2026, time.November, 21), "24:00")

	require.ErrorIs(t, err, localcalendar.ErrLocalDateTime)
}

// The bound the span stands on: no zone of the embedded zone database has an offset outside
// [-12 h, +14 h] over the years a Broadcast can be scheduled in. A Go or tzdata upgrade that
// breaks it fails here.
func TestEveryZoneOfTheZoneDatabaseHasItsOffsetsWithinTheSpan(t *testing.T) {
	names := zoneNames(t)
	assert.Subset(t, names, []string{"Pacific/Kiritimati", "Etc/GMT+12", "Europe/Berlin"}, "the walk reads the whole zone database")

	outside := offsetsOutsideTheSpan(t, names, time.Now().UTC(), 10)

	assert.Empty(t, outside)
}

// offsetsOutsideTheSpan is every "zone at moment: offset" of the zones, over years from from, that
// lies outside [-12 h, +14 h]: it reads each zone at the start and after every change of its offset.
func offsetsOutsideTheSpan(t *testing.T, names []string, from time.Time, years int) []string {
	t.Helper()
	until := from.AddDate(years, 0, 0)
	var outside []string
	for _, name := range names {
		loc, err := timezone.Load(name)
		require.NoError(t, err, name)
		for at, more := from, true; more && at.Before(until); {
			_, offset := at.In(loc).Zone()
			if offset < -12*60*60 || offset > 14*60*60 {
				outside = append(outside, fmt.Sprintf("%s at %v: %d s", name, at, offset))
			}
			_, end := at.In(loc).ZoneBounds()
			at, more = end, !end.IsZero()
		}
	}
	return outside
}

// zoneNames lists the zones of the zone database the Go toolchain embeds in a binary
// (`time/tzdata` is built from the same zip): the standard library lists none.
func zoneNames(t *testing.T) []string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "go", "env", "GOROOT").Output()
	require.NoError(t, err)
	archive, err := zip.OpenReader(filepath.Join(strings.TrimSpace(string(out)), "lib", "time", "zoneinfo.zip"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, archive.Close()) })
	var names []string
	for _, f := range archive.File {
		if !f.FileInfo().IsDir() && f.Name != "UTC" && !strings.HasPrefix(f.Name, "posix") && !strings.HasPrefix(f.Name, "right") {
			names = append(names, f.Name)
		}
	}
	return names
}
