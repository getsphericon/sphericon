package upgrade_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"iter"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/instance/upgrade"
	"github.com/getsphericon/sphericon/internal/infra/releasehost"
)

var linuxArm = releasehost.Platform{OS: "linux", Arch: "arm64"}

// release writes sphericon_<version>_linux_arm64.tar.gz whose binary is a script: `migrate`
// drops a marker next to it (or fails), `upgrade-notes` prints notes.
func release(t *testing.T, dir, version, notes string, failMigrate bool) {
	t.Helper()
	migrate := `echo ran > "$(dirname "$0")/migrated"`
	if failMigrate {
		migrate = `echo boom >&2; exit 3`
	}
	script := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\nmigrate) %s ;;\nupgrade-notes) printf '%%s' '%s' ;;\nesac\n", migrate, notes)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "sphericon", Mode: 0o755, Size: int64(len(script))}))
	_, err := tw.Write([]byte(script))
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())

	name := fmt.Sprintf("sphericon_%s_linux_arm64.tar.gz", version)
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644))
	sum := sha256.Sum256(buf.Bytes())
	f, err := os.OpenFile(filepath.Join(dir, "checksums.txt"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	require.NoError(t, err)
	_, err = fmt.Fprintf(f, "%s  %s\n", hex.EncodeToString(sum[:]), name)
	require.NoError(t, err)
	require.NoError(t, f.Close())
}

type setup struct {
	dir, install, target string
}

func newSetup(t *testing.T) setup {
	t.Helper()
	install := t.TempDir()
	target := filepath.Join(install, "sphericon")
	require.NoError(t, os.WriteFile(target, []byte("old binary"), 0o755))
	return setup{dir: t.TempDir(), install: install, target: target}
}

// seams are an Upgrader's over the setup's directory of releases, on a bare host; a test that
// needs another seam changes it before it builds the Upgrader (with). Run's own GitHub is no test's.
func (s setup) seams() upgrade.Seams {
	return upgrade.Seams{Source: upgrade.DirSource(s.dir), Container: func() upgrade.Container { return upgrade.BareHost }}
}

// upgrader steps and walks from the setup's directory of releases.
func (s setup) upgrader() *upgrade.Upgrader { return with(s.seams()) }

// with is the Upgrader over seams.
func with(seams upgrade.Seams) *upgrade.Upgrader { return upgrade.New(nil, seams) }

func (s setup) opts(version string) upgrade.Options {
	return upgrade.Options{Target: s.target, Current: "v0.1.0", Version: version, Platform: linuxArm}
}

// drain runs an Upgrade to its end: what it yielded, and the error it ended with.
func drain(progress iter.Seq2[upgrade.Progress, error]) ([]upgrade.Progress, error) {
	var got []upgrade.Progress
	for p, err := range progress {
		if err != nil {
			return got, err
		}
		got = append(got, p)
	}
	return got, nil
}

// of keeps the Progress of the kind T, in order.
func of[T upgrade.Progress](progress []upgrade.Progress) []T {
	var kept []T
	for _, p := range progress {
		if v, ok := p.(T); ok {
			kept = append(kept, v)
		}
	}
	return kept
}

func (s setup) read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.install, name))
	require.NoError(t, err)
	return string(b)
}

func (s setup) exists(name string) bool {
	_, err := os.Stat(filepath.Join(s.install, name))
	return err == nil
}

func TestUpgradeMigratesWithTheNewBinarySwapsAndKeepsTheOldOne(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", false)

	got, err := drain(s.upgrader().Step(t.Context(), s.opts("")))

	require.NoError(t, err)
	assert.Equal(t, []upgrade.Installed{{
		Version: "0.2.0", Binary: s.target, Old: s.target + ".old",
		Service: "sphericon",
	}}, of[upgrade.Installed](got), "installed, with the service to restart")
	previous := s.read(t, "sphericon.old")
	assert.Equal(t, "old binary", previous)
	binary := s.read(t, "sphericon")
	assert.Contains(t, binary, "upgrade-notes")
	assert.True(t, s.exists("migrated"))
	assert.False(t, s.exists("sphericon.new"))
}

func TestUpgradeWithAChecksumMismatchChangesNothing(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", false)
	require.NoError(t, os.WriteFile(filepath.Join(s.dir, "checksums.txt"),
		[]byte(fmt.Sprintf("%064d  sphericon_0.2.0_linux_arm64.tar.gz\n", 0)), 0o644))

	_, err := drain(s.upgrader().Step(t.Context(), s.opts("")))

	require.ErrorContains(t, err, "checksum")
	binary := s.read(t, "sphericon")
	assert.Equal(t, "old binary", binary)
	assert.False(t, s.exists("migrated"))
	assert.False(t, s.exists("sphericon.old"))
	assert.False(t, s.exists("sphericon.new"))
}

func TestUpgradeStopsBeforeTheSwapWhenTheMigrationFails(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", true)

	_, err := drain(s.upgrader().Step(t.Context(), s.opts("")))

	require.ErrorContains(t, err, "nothing was swapped")
	binary := s.read(t, "sphericon")
	assert.Equal(t, "old binary", binary)
	assert.False(t, s.exists("sphericon.old"))
	assert.False(t, s.exists("sphericon.new"))
}

func TestUpgradeWaitsForYesWhenThereAreNotes(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "0.2.0\n  - export your segments\n", false)

	got, err := drain(s.upgrader().Step(t.Context(), s.opts("")))

	require.ErrorIs(t, err, upgrade.ErrNeedsConfirmation)
	assert.Equal(t, []upgrade.Notes{{From: "v0.1.0", To: "0.2.0", Text: "0.2.0\n  - export your segments\n"}}, of[upgrade.Notes](got))
	binary := s.read(t, "sphericon")
	assert.Equal(t, "old binary", binary)
	assert.False(t, s.exists("migrated"))

	o := s.opts("")
	o.Yes = true
	_, err = drain(s.upgrader().Step(t.Context(), o))

	require.NoError(t, err)
	assert.True(t, s.exists("migrated"))
	previous := s.read(t, "sphericon.old")
	assert.Equal(t, "old binary", previous)
}

func TestUpgradeRefusesInAContainerAndNamesTheCommand(t *testing.T) {
	for kind, want := range map[upgrade.Container]string{upgrade.Docker: "docker", upgrade.Helm: "helm upgrade"} {
		s := newSetup(t)
		release(t, s.dir, "0.2.0", "", false)
		seams := s.seams()
		seams.Container = func() upgrade.Container { return kind }

		_, err := drain(with(seams).Step(t.Context(), s.opts("")))

		require.ErrorContains(t, err, want)
		binary := s.read(t, "sphericon")
		assert.Equal(t, "old binary", binary)
	}
}

func TestUpgradeRefusesADowngradeAndLeavesACurrentInstanceAlone(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.0.9", "", false)
	_, err := drain(s.upgrader().Step(t.Context(), s.opts("v0.0.9")))
	require.ErrorIs(t, err, upgrade.ErrDowngrade)

	s2 := newSetup(t)
	release(t, s2.dir, "0.1.0", "", false)
	got, err := drain(s2.upgrader().Step(t.Context(), s2.opts("")))
	require.NoError(t, err)
	assert.Equal(t, []upgrade.Progress{upgrade.AlreadyRunning{Version: "0.1.0"}}, got)
	binary := s2.read(t, "sphericon")
	assert.Equal(t, "old binary", binary)
}

func TestUpgradeTakesTheNewestReleaseInTheDirectoryUnlessOnePinned(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", false)
	release(t, s.dir, "0.10.0", "", false)

	pinned, err := drain(s.upgrader().Step(t.Context(), s.opts("v0.2.0")))
	require.NoError(t, err)
	assert.Equal(t, []string{"0.2.0"}, versions(of[upgrade.Installed](pinned)))

	s2 := newSetup(t)
	release(t, s2.dir, "0.2.0", "", false)
	release(t, s2.dir, "0.10.0", "", false)
	newest, err := drain(s2.upgrader().Step(t.Context(), s2.opts("")))
	require.NoError(t, err)
	assert.Equal(t, []string{"0.10.0"}, versions(of[upgrade.Installed](newest)))
}

func TestUpgradeNeedsAnArchiveForThisPlatform(t *testing.T) {
	s := newSetup(t)

	_, err := drain(s.upgrader().Step(t.Context(), s.opts("v0.2.0")))

	require.ErrorIs(t, err, os.ErrNotExist)
	binary := s.read(t, "sphericon")
	assert.Equal(t, "old binary", binary)
}

func TestTheRestartHintNamesTheServiceItWasGiven(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", false)
	o := s.opts("")
	o.Service = "sphericon-prod"

	got, err := drain(s.upgrader().Step(t.Context(), o))

	require.NoError(t, err)
	installed := of[upgrade.Installed](got)
	installedVersions := versions(installed)
	require.Equal(t, []string{"0.2.0"}, installedVersions)
	assert.Equal(t, "sphericon-prod", installed[0].Service)
	assert.False(t, installed[0].Restarted, "the restart is left to the Self-hoster")
}

func TestPostSwapStepDecidesWhatTheInstallReports(t *testing.T) {
	s := newSetup(t)
	release(t, s.dir, "0.2.0", "", false)
	seams := s.seams()
	seams.PostSwap = func(_ context.Context, r upgrade.Result) (upgrade.Installed, error) {
		return upgrade.Installed{Result: r, Service: "custom", Restarted: true}, nil
	}

	got, err := drain(with(seams).Step(t.Context(), s.opts("")))

	require.NoError(t, err)
	installed := of[upgrade.Installed](got)
	installedVersions := versions(installed)
	require.Equal(t, []string{"0.2.0"}, installedVersions)
	assert.Equal(t, "custom", installed[0].Service)
	assert.True(t, installed[0].Restarted)
}
