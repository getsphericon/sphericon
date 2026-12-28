package releasecheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/instance/stateless/releasecheck"
)

func TestReleaseCheckAvailability(t *testing.T) {
	const running = "v1.2.3"
	assert.True(t, releasecheck.Policy{Enabled: true, Running: running}.Checks())
	assert.False(t, releasecheck.Policy{Enabled: false, Running: running}.Checks())
	assert.False(t, releasecheck.Policy{Enabled: true, DoNotTrack: true, Running: running}.Checks())
	assert.False(t, releasecheck.Policy{Enabled: true, Development: true, Running: running}.Checks())
	assert.False(t, releasecheck.Policy{Enabled: true, Running: "v1.2.3-rc.1"}.Checks())
}

func TestCachedReleaseMustStillBeNewer(t *testing.T) {
	check := releasecheck.Policy{Enabled: true, Running: "v1.2.3"}
	assert.Equal(t, "1.3.0", check.Newer(new("1.3.0")))
	assert.Empty(t, check.Newer(new("1.3.0-rc.1")))
	assert.Empty(t, check.Newer(new("1.2.2")))
	assert.Empty(t, check.Newer(new("1.2.3")))
	assert.Empty(t, check.Newer(nil))
	check.Enabled = false
	assert.Empty(t, check.Newer(new("1.3.0")))
}

// Only a release has notes to link, and a saas Instance tells an owner neither.
func TestWhatAnOwnerIsToldOfTheRunningVersion(t *testing.T) {
	const notes = "https://github.com/getsphericon/sphericon/releases/tag/v1.2.3"
	assert.Equal(t, releasecheck.Running{Version: "1.2.3", NotesURL: notes}, releasecheck.Policy{Running: "1.2.3"}.ToldToOwner())
	assert.Equal(t, releasecheck.Running{Version: "1.2.3", NotesURL: notes}, releasecheck.Policy{Running: "v1.2.3"}.ToldToOwner())
	assert.Equal(t, releasecheck.Running{Version: "1.2.3-rc.1"}, releasecheck.Policy{Running: "v1.2.3-rc.1"}.ToldToOwner())
	assert.Equal(t, releasecheck.Running{Version: "dev"}, releasecheck.Policy{Running: "dev"}.ToldToOwner())
	assert.Equal(t, releasecheck.Running{}, releasecheck.Policy{SaaS: true, Running: "1.2.3"}.ToldToOwner())
}
