// Package releasehost reads the project's releases from the release host, GitHub Releases
// (ADR 0195): the newest stable release the Release check (ADR 0032) and `upgrade --check` ask
// for, and the archives `sphericon upgrade` installs (ADR 0034). It holds the value types a
// release source names, which the in-place upgrade's directory source uses too.
package releasehost

import "fmt"

// Platform is the OS and architecture a release archive is built for.
type Platform struct{ OS, Arch string }

// ArchiveName is the release archive for a version (no leading "v") and platform, as the
// release build names it.
func ArchiveName(version string, p Platform) string {
	return fmt.Sprintf("sphericon_%s_%s_%s.tar.gz", version, p.OS, p.Arch)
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
