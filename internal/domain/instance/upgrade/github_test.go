package upgrade_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/instance/upgrade"
	"github.com/getsphericon/sphericon/internal/infra/releasehost/releasehosttest"
)

func TestUpgradeDownloadsTheLatestRelease(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", false)
	gh := releasehosttest.New(t, s.dir, releasehosttest.Published{Tag: "v0.2.0"})
	seams := s.seams()
	seams.Source = gh

	got, err := drain(with(seams).Step(t.Context(), s.opts("")))

	require.NoError(t, err)
	assert.Equal(t, []string{"0.2.0"}, versions(of[upgrade.Installed](got)))
	previous := s.read(t, "sphericon.old")
	assert.Equal(t, "old binary", previous)
	assert.True(t, s.exists("migrated"))
}

func TestUpgradeDownloadsThePinnedRelease(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", false)
	release(t, s.dir, "0.3.0", "", false)
	gh := releasehosttest.New(t, s.dir, releasehosttest.Published{Tag: "v0.3.0"}, releasehosttest.Published{Tag: "v0.2.0"})
	seams := s.seams()
	seams.Source = gh

	got, err := drain(with(seams).Step(t.Context(), s.opts("v0.2.0")))

	require.NoError(t, err)
	assert.Equal(t, []string{"0.2.0"}, versions(of[upgrade.Installed](got)))
}

func TestUpgradeRefusesADowngradeFromGitHub(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.0.9", "", false)
	gh := releasehosttest.New(t, s.dir, releasehosttest.Published{Tag: "v0.0.9"})
	seams := s.seams()
	seams.Source = gh

	_, err := drain(with(seams).Step(t.Context(), s.opts("v0.0.9")))

	assert.ErrorIs(t, err, upgrade.ErrDowngrade)
}

func TestUpgradeRejectsATamperedDownload(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", false)
	require.NoError(t, os.WriteFile(filepath.Join(s.dir, "sphericon_0.2.0_linux_arm64.tar.gz"), []byte("tampered"), 0o644))
	gh := releasehosttest.New(t, s.dir, releasehosttest.Published{Tag: "v0.2.0"})
	seams := s.seams()
	seams.Source = gh

	_, err := drain(with(seams).Step(t.Context(), s.opts("")))

	require.ErrorContains(t, err, "checksum mismatch")
	binary := s.read(t, "sphericon")
	assert.Equal(t, "old binary", binary)
}
