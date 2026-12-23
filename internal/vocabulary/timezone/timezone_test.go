package timezone_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

func TestAnUnsetZoneIsUTC(t *testing.T) {
	loc, err := timezone.Location(nil)
	require.NoError(t, err)
	assert.Equal(t, time.UTC, loc)

	name := timezone.Name(nil)
	assert.Equal(t, "UTC", name)
}

func TestUnknownNamesAreRefused(t *testing.T) {
	for _, name := range []string{"", "Local", "Mars/Olympus_Mons", "../etc/passwd"} {
		_, err := timezone.Load(name)
		require.ErrorIs(t, err, timezone.ErrUnknown, name)
	}
}

func TestAKnownNameLoadsItsZone(t *testing.T) {
	loc, err := timezone.Load("America/New_York")
	require.NoError(t, err)
	assert.Equal(t, "America/New_York", loc.String())

	again, err := timezone.Load("America/New_York")
	require.NoError(t, err)
	assert.Same(t, loc, again, "a zone is read once")
}

// The zone is the Contact's when the zone database loads it, by the Report day's rule, and the
// Workspace's otherwise, UTC while that is unset.
func TestTheZoneIsTheContactsElseTheWorkspaces(t *testing.T) {
	cases := []struct {
		name      string
		contact   *string
		workspace *string
		want      string
	}{
		{"the Contact's", new("Europe/Berlin"), new("America/New_York"), "Europe/Berlin"},
		{"an unknown Contact zone", new("Mars/Olympus_Mons"), new("America/New_York"), "America/New_York"},
		{"the machine's zone", new("Local"), new("America/New_York"), "America/New_York"},
		{"an empty Contact zone", new(""), new("America/New_York"), "America/New_York"},
		{"no Contact zone", nil, new("America/New_York"), "America/New_York"},
		{"no zone at all", nil, nil, "UTC"},
		{"an unknown Contact zone and no Workspace zone", new("Mars/Olympus_Mons"), nil, "UTC"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			loc, err := timezone.Zone(c.contact, c.workspace)
			require.NoError(t, err)
			got := loc.String()

			assert.Equal(t, c.want, got)
		})
	}
}

// A Workspace's zone is checked when it is written, so one the zone database does not load is a
// fault, never a fallback.
func TestAnUnknownWorkspaceZoneIsAnError(t *testing.T) {
	_, err := timezone.Zone(new("Europe/Berlin"), new("Mars/Olympus_Mons"))

	require.ErrorContains(t, err, `unknown time zone: "Mars/Olympus_Mons"`)
}
