package upgradenote_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/instance/upgradenote"
)

const sample = `# Changelog

## [1.0.0](https://github.com/o/r/compare/v0.2.0...v1.0.0) (2026-11-01)

### ⚠ BREAKING CHANGES

* **segments:** remove Segment type
Upgrade: run the segment export first,
then install 1.0.0.

### Features

- **api:** a thing ([abc](https://example.com))

## [0.2.0](https://github.com/o/r/compare/v0.1.0...v0.2.0) (2026-10-20)

### ⚠ BREAKING CHANGES

* **config:** Upgrade: set SPHERICON_FOO before the restart

### Features

- **api:** another thing
- Upgrade: not a release note outside the breaking section

## [0.1.10](https://github.com/o/r/compare/v0.1.9...v0.1.10) (2026-10-12)

### Bug Fixes

- **x:** nothing to do

## 0.1.0 (2026-10-10)

### ⚠ BREAKING CHANGES

- **x:** **Upgrade:** first release note
`

// versions are the versions of releases, in their order.
func versions(releases []upgradenote.Release) []string {
	return lo.Map(releases, func(r upgradenote.Release, _ int) string { return r.Version })
}

func TestParseReadsEveryReleaseNewestFirstWithItsUpgradeEntries(t *testing.T) {
	got := upgradenote.Parse(sample)

	releases := versions(got)
	require.Equal(t, []string{"1.0.0", "0.2.0", "0.1.10", "0.1.0"}, releases)
	assert.Equal(t, []string{"run the segment export first, then install 1.0.0."}, got[0].Upgrades)
	assert.Equal(t, []string{"set SPHERICON_FOO before the restart"}, got[1].Upgrades)
	assert.Empty(t, got[2].Upgrades)
	assert.Equal(t, []string{"first release note"}, got[3].Upgrades)
}

// release-please joins the lines of a footer into one, so the note follows the text of the change.
func TestParseReadsANoteThatFollowsTheTextOfItsEntry(t *testing.T) {
	got := upgradenote.Parse("## [0.19.0](https://example.com) (2026-12-24)\n\n### ⚠ BREAKING CHANGES\n\n" +
		"* **forms:** a form shows on the first trigger. Upgrade: review the forms that set more than one trigger.\n" +
		"* the preset columns are gone. Upgrade: nothing to do.\n")

	assert.Equal(t, []upgradenote.Release{{
		Version:  "0.19.0",
		Upgrades: []string{"review the forms that set more than one trigger.", "nothing to do."},
	}}, got)
}

func TestParseLeavesOutAChangeWithNothingToDo(t *testing.T) {
	got := upgradenote.Parse("## 1.0.0 (2026-11-01)\n\n### ⚠ BREAKING CHANGES\n\n" +
		"* **api:** a field is renamed. Upgrade: none\n" +
		"* **config:** a variable is renamed. Upgrade: none of the old names work, set SPHERICON_FOO\n")

	assert.Equal(t, []upgradenote.Release{{
		Version:  "1.0.0",
		Upgrades: []string{"none of the old names work, set SPHERICON_FOO"},
	}}, got)
}

// Whatever the text of a change is, the note after it is read whole and without that text.
func TestParseReadsTheSameNoteWhateverTextComesBeforeIt(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		bullet := rapid.SampledFrom([]string{"* ", "- "}).Draw(rt, "bullet")
		// Printable ASCII without "U", so the text holds no marker of its own.
		change := rapid.StringMatching(`[ -TV-~]{0,80}`).Draw(rt, "change")
		marker := rapid.SampledFrom([]string{"Upgrade:", "**Upgrade:**"}).Draw(rt, "marker")
		note := rapid.StringMatching(`[!-~]([ -~]{0,80}[!-~])?`).Draw(rt, "note")
		entry := bullet + change + " " + marker + " " + note

		got := upgradenote.Parse("## 1.0.0 (2026-11-01)\n\n### ⚠ BREAKING CHANGES\n\n" + entry + "\n")

		require.Equalf(rt, []upgradenote.Release{{Version: "1.0.0", Upgrades: []string{note}}}, got, "%q", entry)
	})
}

func TestSinceKeepsOnlyReleasesAfterTheVersionThatHaveNotes(t *testing.T) {
	got, err := upgradenote.Since(upgradenote.Parse(sample), "v0.1.9")

	require.NoError(t, err)
	releases := versions(got)
	assert.Equal(t, []string{"1.0.0", "0.2.0"}, releases)
}

func TestSinceTheNewestVersionIsEmpty(t *testing.T) {
	got, err := upgradenote.Since(upgradenote.Parse(sample), "1.0.0")

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestSinceRejectsAnInvalidVersion(t *testing.T) {
	_, err := upgradenote.Since(upgradenote.Parse(sample), "latest")

	assert.ErrorContains(t, err, `"latest" is not a version`)
}

func TestRender(t *testing.T) {
	got, err := upgradenote.Since(upgradenote.Parse(sample), "0.1.10")
	require.NoError(t, err)

	assert.Equal(t, "1.0.0\n  - run the segment export first, then install 1.0.0.\n\n0.2.0\n  - set SPHERICON_FOO before the restart\n", upgradenote.Render(got))
}

func TestRenderNothing(t *testing.T) {
	assert.Empty(t, upgradenote.Render(nil))
}
