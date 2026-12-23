package ticketcheck_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/ticketcheck"
)

func TestParseDraftTakesItsFirstHeadingAsTheTitle(t *testing.T) {
	for name, tc := range map[string]struct {
		text  string
		title string
		body  string
	}{
		"a heading":    {"# 03: Window form of Wait until (ADR 0126)\n\nExtends ADR 0136.\n", "03: Window form of Wait until (ADR 0126)", "Extends ADR 0136.\n"},
		"no heading":   {"Extends ADR 0136.\n\n# Later\n", "", "Extends ADR 0136.\n\n# Later\n"},
		"a subheading": {"## What to build\n\nx\n", "", "## What to build\n\nx\n"},
		"windows":      {"# Title\r\n\r\nBody\r\n", "Title", "Body\r\n"},
	} {
		t.Run(name, func(t *testing.T) {
			draft := ticketcheck.ParseDraft(tc.text)
			require.Equal(t, ticketcheck.Issue{Title: tc.title, Body: tc.body}, draft)
		})
	}
}

// Whatever a draft holds parses without a panic, its title on one line and its body the end of the text.
func FuzzParseDraft(f *testing.F) {
	f.Add("")
	f.Add("# 03: Window form of Wait until (ADR 0126)\n\nExtends ADR 0136.\n")
	f.Add("#\n")
	f.Add("# Title\r\n\r\nBody\r\n")
	f.Add("## What to build\n")
	f.Fuzz(func(t *testing.T, text string) {
		draft := ticketcheck.ParseDraft(text)
		require.NotContains(t, draft.Title, "\n")
		require.Truef(t, strings.HasSuffix(text, draft.Body), "%q: body %q is not the end of the text", text, draft.Body)
	})
}

func TestReviewDraftHoldsAnUnbuiltADRItNeitherWaitsForNorWaives(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want []string
	}{
		"an unbuilt ADR":         {"Builds on ADR 0136.\n", []string{"ADR 0136 is not built, and no ticket builds it yet"}},
		"an ADR a ticket builds": {"Extends ADR 0126.\n", []string{"ADR 0126 is not built yet: #1400 builds it"}},
		"waived":                 {"Builds on ADR 0136.\n\nWithout ADR 0136: the draft only reads it.\n", nil},
		"waited for":             {"Extends ADR 0126.\n\nBlocked by #1400.\n", nil},
		"only built ADRs":        {"Follows ADRs 0080 and 0149, and ADR 0120 once #1300 landed.\n", nil},
	} {
		t.Run(name, func(t *testing.T) {
			report := ticketcheck.ReviewDraft(ticketcheck.Issue{Body: tc.body}, decisions(t), openTickets(1400))
			require.Equal(t, tc.want, report.Lines())
		})
	}
}

func TestReviewDraftLeavesWhatNeedsThePublishedIssue(t *testing.T) {
	spec := "## Problem Statement\n\nx\n\n## User Stories\n\n1. As a marketer\n\n## Implementation Decisions\n\n- y\n"
	for name, draft := range map[string]ticketcheck.Issue{
		"a Blocked by line with no native edge": {Body: "Blocked by #1400.\n"},
		"a spec with no slices":                 {Body: spec},
	} {
		t.Run(name, func(t *testing.T) {
			report := ticketcheck.ReviewDraft(draft, decisions(t), openTickets(1400))
			require.False(t, report.Failed())
		})
	}
}

func TestReviewDraftTakesTheADRsOfItsTitleAndOfItsParentSpecAsItsOwn(t *testing.T) {
	for name, draft := range map[string]ticketcheck.Issue{
		"the title":      {Title: "03: Window form of Wait until (ADR 0126)", Body: "Builds ADR 0126.\n"},
		"the parent":     {Parent: 1400, Body: "Builds a slice of ADR 0126.\n"},
		"the parsed one": ticketcheck.ParseDraft("# Window form of Wait until (ADR 0126)\n\nBuilds ADR 0126.\n"),
	} {
		t.Run(name, func(t *testing.T) {
			report := ticketcheck.ReviewDraft(draft, decisions(t), openTickets(1400))
			require.Empty(t, report.Lines())
		})
	}
}

func TestReviewDraftHoldsAHandOffToASlicedSpec(t *testing.T) {
	const spec = "## User Stories\n\n## Implementation Decisions"
	tickets := tracked{open: []int{10, 11}, bodies: map[int]string{10: spec}, slices: map[int][]int{10: {11}}}
	report := ticketcheck.ReviewDraft(ticketcheck.Issue{Body: "Whichever lands second: this ticket or #10.\n"}, nil, tickets)
	require.Equal(t, []string{"the hand-off names sliced spec #10: name the sub-issue that builds the part"}, report.Lines())
}

// fakeTracker puts a fake gh first on PATH: #1400 is open and builds ADR 0126, every other issue was
// completed, and spec #1500 is natively blocked by #1400.
func fakeTracker(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	gh := `#!/bin/sh
case "$*" in
"issue list"*) printf '1400 OPEN \n1300 CLOSED COMPLETED\n' ;;
"api graphql"*) printf '{"data":{"repository":{}}}\n' ;;
*/issues/1500/dependencies/blocked_by*) printf '1400\n' ;;
*) echo "unexpected gh $*" >&2; exit 1 ;;
esac
`
	require.NoError(t, os.WriteFile(filepath.Join(bin, "gh"), []byte(gh), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// draftFile is a draft on disk: its file name and its text.
type draftFile struct{ name, text string }

// writeDrafts writes the drafts to a directory and returns their paths in the order given.
func writeDrafts(t *testing.T, files ...draftFile) []string {
	t.Helper()
	dir := t.TempDir()
	paths := make([]string, 0, len(files))
	for _, file := range files {
		path := filepath.Join(dir, file.name)
		require.NoError(t, os.WriteFile(path, []byte(file.text), 0o600))
		paths = append(paths, path)
	}
	return paths
}

// draftDecisions are the ADRs of the fake tracker: 0126 built by open #1400, 0136 unbuilt, 0149 built.
func draftDecisions(t *testing.T) []ticketcheck.ADR {
	t.Helper()
	return []ticketcheck.ADR{
		adr(t, "0126-wait-until.md", "---\nbuild: [1400]\n---\n"),
		adr(t, "0136-awaited.md", "---\nbuild: none\n---\n"),
		adr(t, "0149-audience.md", "---\nbuild: done\n---\n"),
	}
}

func checkDrafts(t *testing.T, parent int, paths ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := ticketcheck.CheckDrafts(t.Context(), &out, draftDecisions(t), parent, paths)
	return out.String(), err
}

func TestCheckDraftsNamesTheUnbuiltADRsOfEachDraftThatFails(t *testing.T) {
	fakeTracker(t)
	paths := writeDrafts(t,
		draftFile{"01-ready.md", "# 01: Audience picker\n\nFollows ADR 0149.\n\nWithout ADR 0136: it only reads the field.\n"},
		draftFile{"02-unbuilt.md", "# 02: Awaited reply\n\nBuilds on ADRs 0136 and 0126.\n"},
	)
	out, err := checkDrafts(t, 0, paths...)
	require.ErrorContains(t, err, "1 draft(s) not ready for an agent")
	require.Contains(t, out, paths[1]+": 02: Awaited reply\n"+
		"  ADR 0126 is not built yet: #1400 builds it\n"+
		"  ADR 0136 is not built, and no ticket builds it yet\n")
	require.NotContains(t, out, paths[0])
	require.Contains(t, out, "not checked in a draft: the native edge of each issue a `Blocked by` line names, and a spec's slices")
}

func TestCheckDraftsPassesWhatIsBuiltWaitedForOrWaived(t *testing.T) {
	fakeTracker(t)
	paths := writeDrafts(t,
		draftFile{"spec.md", "# Spec: awaited replies\n\n## User Stories\n\n1. x\n\n## Implementation Decisions\n\nFollows ADR 0149.\n"},
		draftFile{"slice.md", "# 03: Window form\n\nExtends ADR 0126.\n\nBlocked by #1400.\n"},
	)
	_, err := checkDrafts(t, 0, paths...)
	require.NoError(t, err)
}

func TestCheckDraftsOfASliceWaitsForWhatItsParentSpecWaitsFor(t *testing.T) {
	fakeTracker(t)
	paths := writeDrafts(t, draftFile{"slice.md", "# 03: Window form\n\nExtends ADR 0126.\n"})
	out, err := checkDrafts(t, 0, paths...)
	require.ErrorContains(t, err, "not ready for an agent")
	require.Contains(t, out, paths[0]+": 03: Window form\n  ADR 0126 is not built yet: #1400 builds it\n")
	_, err = checkDrafts(t, 1500, paths...)
	require.NoError(t, err)
}

func TestCheckDraftsNamesAFileItCannotRead(t *testing.T) {
	fakeTracker(t)
	_, err := checkDrafts(t, 0, filepath.Join(t.TempDir(), "missing.md"))
	require.ErrorContains(t, err, "missing.md")
}
