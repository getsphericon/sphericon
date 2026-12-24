// Package upgradenote reads the Upgrade notes (GLOSSARY), the `Upgrade:` entries, out of release-please's CHANGELOG.md, where they sit in the
// `BREAKING CHANGES` section (release-please renders the text of a `BREAKING CHANGE:` footer and no
// other footer): what a
// Self-hoster must do for a release (ADR 0034). The binary embeds the changelog of its own
// release (see Embedded), so the notes are readable offline; `sphericon upgrade-notes` and
// `sphericon upgrade` both read them through this package.
package upgradenote

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
)

// Release is one `## ` section of the changelog.
type Release struct {
	// Version is the release number without a leading "v" ("0.2.0").
	Version string
	// Upgrades are the release's `Upgrade:` entries, in file order, with the marker removed and
	// without the `Upgrade: none` ones, which leave a Self-hoster nothing to do.
	Upgrades []string
}

var (
	// "## [0.2.0](compare-url) (date)" or "## 0.1.0 (date)".
	heading = regexp.MustCompile(`^##\s+\[?v?(\d+\.\d+\.\d+[0-9A-Za-z.+-]*?)\]?(?:[\s(]|$)`)
	// "### ⚠ BREAKING CHANGES": the only section that carries Upgrade entries.
	breakingSection = regexp.MustCompile(`^###\s+\W*BREAKING CHANGES\s*$`)
	// The marker, bold or not, starts a line or follows the text of the change: release-please joins
	// the lines of a footer into one.
	upgradeLine = regexp.MustCompile(`(?:^|\s)(?:\*\*)?Upgrade:(?:\*\*)?\s*(.*)$`)
)

// Parse returns the releases of a changelog in file order (newest first).
func Parse(text string) []Release {
	var releases []Release
	open := false     // the last Upgrade line may continue on the next line
	breaking := false // inside the BREAKING CHANGES section of the current release
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if m := heading.FindStringSubmatch(line); m != nil {
			releases = append(releases, Release{Version: m[1]})
			open, breaking = false, false
			continue
		}
		if len(releases) == 0 {
			continue
		}
		if strings.HasPrefix(line, "#") {
			breaking, open = breakingSection.MatchString(line), false
			continue
		}
		if !breaking {
			continue
		}
		cur := &releases[len(releases)-1]
		if m := upgradeLine.FindStringSubmatch(line); m != nil {
			note := strings.TrimSpace(m[1])
			open = note != "none"
			if open {
				cur.Upgrades = append(cur.Upgrades, note)
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		if open && trimmed != "" && !strings.HasPrefix(trimmed, "- ") && !strings.HasPrefix(trimmed, "* ") {
			last := len(cur.Upgrades) - 1
			cur.Upgrades[last] += " " + trimmed
			continue
		}
		open = false
	}
	return releases
}

// Since keeps the releases newer than since ("v0.1.9" or "0.1.9") that have Upgrade entries.
func Since(releases []Release, since string) ([]Release, error) {
	base := buildinfo.Semver(since)
	if !semver.IsValid(base) {
		return nil, fmt.Errorf("%q is not a version", since)
	}
	var out []Release
	for _, r := range releases {
		if len(r.Upgrades) > 0 && semver.Compare(buildinfo.Semver(r.Version), base) > 0 {
			out = append(out, r)
		}
	}
	return out, nil
}

// Render prints releases as a version line followed by one bullet per entry, a blank line
// between releases; nothing for no releases.
func Render(releases []Release) string {
	var b strings.Builder
	for i, r := range releases {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(r.Version + "\n")
		for _, u := range r.Upgrades {
			b.WriteString("  - " + u + "\n")
		}
	}
	return b.String()
}
