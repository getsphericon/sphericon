// Package releasehost reads the project's releases from the release host, GitHub Releases
// (ADR 0195): the newest stable release the Release check (ADR 0032) and `upgrade --check` ask
// for, and the archives `sphericon upgrade` installs (ADR 0034). It holds the value types a
// release source names, which the in-place upgrade's directory source uses too.
package releasehost

import (
	"path/filepath"
	"strings"
)

// Platform is the OS and architecture a release archive is built for.
type Platform struct{ OS, Arch string }

// ChecksumsName is a release's file of the sha256 sums of its archives.
const ChecksumsName = "checksums.txt"

const archivePrefix = "sphericon_"

func archiveSuffix(p Platform) string { return "_" + p.OS + "_" + p.Arch + ".tar.gz" }

// ArchiveName is the release archive for a version (no leading "v") and platform, as the
// release build names it.
func ArchiveName(version string, p Platform) string {
	return archivePrefix + version + archiveSuffix(p)
}

// ArchiveVersion is the version of the release archive called name; ok is false when name is no
// archive of the platform.
func ArchiveVersion(name string, p Platform) (version string, ok bool) {
	rest, ok := strings.CutPrefix(name, archivePrefix)
	if !ok {
		return "", false
	}
	return strings.CutSuffix(rest, archiveSuffix(p))
}

// Release is one release's archive and checksums.txt, staged on local disk.
type Release struct {
	Version       string // without the leading "v"
	ArchiveName   string
	ArchivePath   string
	ChecksumsPath string
	// Cleanup removes what the source staged; nil when nothing was (a directory source).
	Cleanup func()
}

// StagedIn is the release of a version and platform whose files lie in dir, under the names the
// release build gives them.
func StagedIn(dir, version string, p Platform) Release {
	name := ArchiveName(version, p)
	return Release{
		Version:       version,
		ArchiveName:   name,
		ArchivePath:   filepath.Join(dir, name),
		ChecksumsPath: filepath.Join(dir, ChecksumsName),
	}
}
