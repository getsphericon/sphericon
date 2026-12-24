package upgradecheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/upgradecheck"
)

func TestIsBreaking(t *testing.T) {
	for _, tc := range []struct {
		name, message string
		want          bool
	}{
		{"plain feat", "feat: add a thing", false},
		{"bang", "feat!: drop a column", true},
		{"scoped bang", "refactor(staff)!: rename the table", true},
		{"bang in the middle of a subject is not a marker", "fix: handle a!: b", false},
		{"footer", "feat: x\n\nbody\n\nBREAKING CHANGE: the column is gone", true},
		{"hyphenated footer", "feat: x\n\nBREAKING-CHANGE: gone", true},
		{"footer text in prose does not count", "feat: x\n\nthis is not a BREAKING CHANGE: really", false},
		{"unconventional subject", "Merge branch main", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, upgradecheck.IsBreaking(tc.message))
		})
	}
}

type breakingCase struct {
	name, title string
	commits     []string
}

func TestCheckBreakingAcceptsANoteThatReachesTheChangelog(t *testing.T) {
	for _, tc := range []breakingCase{
		{"nothing breaking", "feat: a", []string{"feat: a"}},
		{"after the text of the change", "feat!: a", []string{"feat!: a\n\nBREAKING CHANGE: the column is gone. Upgrade: run sphericon migrate"}},
		{"after a wrapped text", "feat!: a", []string{"feat!: a\n\nBREAKING CHANGE: the column\nis gone. Upgrade: run\nsphericon migrate"}},
		{"on the marker", "feat!: a", []string{"feat!: a\n\nBREAKING CHANGE: Upgrade: run sphericon migrate"}},
		{"nothing to do", "feat!: a", []string{"feat!: a\n\nBREAKING CHANGE: the field is renamed. Upgrade: none"}},
		{"breaking commit satisfied by another commit", "feat: a", []string{"feat: a\n\nBREAKING CHANGE: x", "docs: b\n\nBREAKING CHANGE: y. Upgrade: do y"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := upgradecheck.CheckBreaking(tc.title, tc.commits)

			require.NoError(t, err)
		})
	}
}

func TestCheckBreakingRefusesABreakingChangeWhoseNoteIsMissingOrLost(t *testing.T) {
	for _, tc := range []breakingCase{
		{"breaking title without a footer", "feat!: a", []string{"feat!: a"}},
		{"breaking commit under a plain title", "feat: a", []string{"feat!: a", "fix: b"}},
		{"a note that starts a line is a footer of its own", "feat!: a", []string{"feat!: a\n\nBREAKING CHANGE: x\nUpgrade: do y"}},
		{"an indented note replaces the text of the change", "feat!: a", []string{"feat!: a\n\nBREAKING CHANGE: x\n  Upgrade: do y"}},
		{"a note outside the footer", "feat!: a", []string{"feat!: a\n\nRenamed. Upgrade: do y\n\nBREAKING CHANGE: x"}},
		{"a note in a paragraph after the footer", "feat!: a", []string{"feat!: a\n\nBREAKING CHANGE: x\n\nRenamed. Upgrade: do y"}},
		{"empty note", "feat!: a", []string{"feat!: a\n\nBREAKING CHANGE: x. Upgrade:   "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := upgradecheck.CheckBreaking(tc.title, tc.commits)

			require.ErrorContains(t, err, "Upgrade:")
		})
	}
}
