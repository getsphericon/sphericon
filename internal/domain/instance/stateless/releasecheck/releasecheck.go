// Package releasecheck decides whether the Instance checks for and announces newer releases.
package releasecheck

import (
	"golang.org/x/mod/semver"

	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
)

// Policy holds the Instance's release check settings and running version.
type Policy struct {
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
