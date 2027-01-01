package upgrade_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/instance/upgrade"
	"github.com/getsphericon/sphericon/internal/infra/releasehost"
)

// boundaries is what a fake release's `migrate --status --json` prints: the database at
// stateMajor and the binary's table of three Majors, floors v0.3.2 and v0.5.1.
func boundaries(t *testing.T, stateMajor int) string {
	t.Helper()
	type major struct {
		Major int    `json:"major"`
		Floor string `json:"floor"`
	}
	raw, err := json.Marshal(struct {
		State  major   `json:"state"`
		Majors []major `json:"majors"`
	}{
		State:  major{Major: stateMajor, Floor: "v0.0.0"},
		Majors: []major{{Major: 1, Floor: "v0.0.0"}, {Major: 2, Floor: "v0.3.2"}, {Major: 3, Floor: "v0.5.1"}},
	})
	require.NoError(t, err)
	return string(raw)
}

// walkRelease writes a release whose binary appends its version to `installed` next to it on
// `migrate`, and prints status on `migrate --status --json`.
func walkRelease(t *testing.T, dir, version, status string) {
	t.Helper()
	walkReleaseWithNotes(t, dir, version, status, "")
}

// walkReleaseWithNotes is walkRelease whose `upgrade-notes` prints notes.
func walkReleaseWithNotes(t *testing.T, dir, version, status, notes string) {
	t.Helper()
	script := fmt.Sprintf("#!/bin/sh\ncase \"$*\" in\n"+
		"'migrate --status --json') printf '%%s' '%s' ;;\n"+
		"upgrade-notes*) printf '%%s' '%s' ;;\n"+
		"migrate) echo %s >> \"$(dirname \"$0\")/installed\" ;;\n"+
		"esac\n", status, notes, version)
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

func (s setup) installed(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.install, "installed"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	return strings.Fields(string(b))
}

func versions(rs []upgrade.Installed) []string {
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.Version)
	}
	return out
}

func TestWalkInstallsTheLastReleaseOfEachMajorThenTheTarget(t *testing.T) {
	s := newSetup(t)
	for _, v := range []string{"0.3.2", "0.4.0", "0.5.1", "0.6.0"} { // 0.4.0 is no boundary
		walkRelease(t, s.dir, v, boundaries(t, 1))
	}
	o := s.opts("")

	got, err := drain(s.upgrader().Walk(t.Context(), o))

	require.NoError(t, err)
	assert.Equal(t, []string{"0.3.2", "0.5.1", "0.6.0"}, versions(of[upgrade.Installed](got)))
	steps := s.installed(t)
	assert.Equal(t, []string{"0.3.2", "0.5.1", "0.6.0"}, steps)
}

func TestWalkSkipsMajorsTheDatabaseAlreadyPassed(t *testing.T) {
	s := newSetup(t)
	for _, v := range []string{"0.3.2", "0.5.1", "0.6.0"} {
		walkRelease(t, s.dir, v, boundaries(t, 2))
	}
	o := s.opts("")
	o.Current = "v0.4.0"

	got, err := drain(s.upgrader().Walk(t.Context(), o))

	require.NoError(t, err)
	assert.Equal(t, []string{"0.5.1", "0.6.0"}, versions(of[upgrade.Installed](got)))
}

func TestWalkInsideAMajorIsOneStep(t *testing.T) {
	s := newSetup(t)
	for _, v := range []string{"0.5.1", "0.5.4", "0.6.0"} {
		walkRelease(t, s.dir, v, boundaries(t, 3))
	}
	o := s.opts("")
	o.Current = "v0.5.2"

	got, err := drain(s.upgrader().Walk(t.Context(), o))

	require.NoError(t, err)
	assert.Equal(t, []string{"0.6.0"}, versions(of[upgrade.Installed](got)))
}

func TestWalkToAPinnedTargetStopsBeforeLaterBoundaries(t *testing.T) {
	s := newSetup(t)
	for _, v := range []string{"0.3.2", "0.4.0", "0.5.1"} {
		walkRelease(t, s.dir, v, boundaries(t, 1))
	}
	o := s.opts("v0.4.0")

	got, err := drain(s.upgrader().Walk(t.Context(), o))

	require.NoError(t, err)
	assert.Equal(t, []string{"0.3.2", "0.4.0"}, versions(of[upgrade.Installed](got)))
}

func TestWalkWithAMissingArchiveRefusesBeforeInstallingAnything(t *testing.T) {
	s := newSetup(t)
	for _, v := range []string{"0.5.1", "0.6.0"} { // 0.3.2 is missing
		walkRelease(t, s.dir, v, boundaries(t, 1))
	}
	o := s.opts("")

	_, err := drain(s.upgrader().Walk(t.Context(), o))

	require.ErrorContains(t, err, "0.3.2")
	steps := s.installed(t)
	assert.Empty(t, steps)
	binary := s.read(t, "sphericon")
	assert.Equal(t, "old binary", binary)
	assert.False(t, s.exists("sphericon.old"))
}

// Every release of the walk has its Upgrade notes shown, and --yes asked for, before the first
// migration or swap: here the notes sit in the target's changelog, which covers both Majors.
func TestWalkShowsTheNotesOfEveryReleaseAndWaitsForYesBeforeChangingAnything(t *testing.T) {
	s := newSetup(t)
	notes := "0.3.2\n  - export your segments\n\n0.6.0\n  - set SPHERICON_FOO\n"
	for _, v := range []string{"0.3.2", "0.5.1"} {
		walkRelease(t, s.dir, v, boundaries(t, 1))
	}
	walkReleaseWithNotes(t, s.dir, "0.6.0", boundaries(t, 1), notes)

	got, err := drain(s.upgrader().Walk(t.Context(), s.opts("")))

	require.ErrorIs(t, err, upgrade.ErrNeedsConfirmation)
	assert.Equal(t, []upgrade.Notes{{From: "v0.1.0", To: "0.6.0", Text: notes}}, of[upgrade.Notes](got), "the notes of both Majors, from the target")
	steps := s.installed(t)
	assert.Empty(t, steps)
	binary := s.read(t, "sphericon")
	assert.Equal(t, "old binary", binary)
	assert.False(t, s.exists("sphericon.old"))
	assert.False(t, s.exists("sphericon.new"))
	assert.False(t, s.exists("sphericon.plan"))

	o := s.opts("")
	o.Yes = true
	got, err = drain(s.upgrader().Walk(t.Context(), o))

	require.NoError(t, err)
	assert.Equal(t, []string{"0.3.2", "0.5.1", "0.6.0"}, versions(of[upgrade.Installed](got)))
	shown := of[upgrade.Notes](got)
	assert.Equal(t, []upgrade.Notes{{From: "v0.1.0", To: "0.6.0", Text: notes}}, shown, "the notes are shown once, not per step")
	assert.False(t, s.exists("sphericon.plan"))
}

// onceSource lets the target's archive be fetched one time only.
type onceSource struct {
	upgrade.Source

	target string
	used   bool
}

func (o *onceSource) Fetch(ctx context.Context, version string, p releasehost.Platform) (releasehost.Release, error) {
	if version == o.target {
		if o.used {
			return releasehost.Release{}, errors.New("the target was fetched twice")
		}
		o.used = true
	}
	return o.Source.Fetch(ctx, version, p)
}

func TestWalkInstallsTheTargetFromTheCopyItStagedInsteadOfFetchingItAgain(t *testing.T) {
	s := newSetup(t)
	for _, v := range []string{"0.3.2", "0.5.1", "0.6.0"} {
		walkRelease(t, s.dir, v, boundaries(t, 1))
	}
	seams := s.seams()
	seams.Source = &onceSource{Source: seams.Source, target: "0.6.0"}

	got, err := drain(with(seams).Walk(t.Context(), s.opts("")))

	require.NoError(t, err)
	assert.Equal(t, []string{"0.3.2", "0.5.1", "0.6.0"}, versions(of[upgrade.Installed](got)))
	steps := s.installed(t)
	assert.Equal(t, []string{"0.3.2", "0.5.1", "0.6.0"}, steps)
}
