// Package releasecheck decides whether the Instance checks for and announces newer releases, and
// whether it tells a Workspace's owner which version runs.
package releasecheck

import (
	"golang.org/x/mod/semver"

	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
)

// Policy holds the Instance's release check settings and running version.
type Policy struct {
	// SaaS is the saas Mode, where the running version is no business of the Workspaces.
	SaaS        bool
	Enabled     bool
	DoNotTrack  bool
	Development bool
	Running     string
}

// Checks reports whether the Instance checks the release source.
func (p Policy) Checks() bool {
	return p.Enabled && !p.DoNotTrack && !p.Development && buildinfo.IsRelease(p.Running)
}

// Newer returns the candidate if the Instance checks releases and it is a stable version newer than the running build.
func (p Policy) Newer(candidate *string) string {
	if candidate == nil || !p.Checks() || !buildinfo.IsRelease(*candidate) ||
		semver.Compare(buildinfo.Semver(*candidate), buildinfo.Semver(p.Running)) <= 0 {
		return ""
	}
	return *candidate
}

// Running is what a Workspace's owner is told of the version that runs.
type Running struct {
	// Version is the bare version, empty in the saas Mode.
	Version string
	// NotesURL is the page with the notes of the release that runs, empty in the saas Mode and for a
	// build that is not a release.
	NotesURL string
}

// ToldToOwner is the running version as a Workspace's owner is told it: nothing in the saas Mode.
func (p Policy) ToldToOwner() Running {
	if p.SaaS {
		return Running{}
	}
	return Running{Version: buildinfo.Bare(p.Running), NotesURL: buildinfo.ReleaseNotesURL(p.Running)}
}
