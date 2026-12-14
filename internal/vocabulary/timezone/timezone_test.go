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
