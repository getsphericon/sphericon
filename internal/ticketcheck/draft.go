package ticketcheck

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
)

// ParseDraft reads a ticket or a spec written on disk before it is published: a first line that is a
// `# ` heading is its title (the to-tickets template's `# <NN>: <title>`), the rest its body.
func ParseDraft(text string) Issue {
	first, rest, _ := strings.Cut(text, "\n")
	title, ok := strings.CutPrefix(strings.TrimRight(first, "\r"), "# ")
	if !ok {
		return Issue{Body: text}
	}
	return Issue{Title: strings.TrimSpace(title), Body: strings.TrimLeft(rest, "\r\n")}
}

// ReviewDraft checks what a draft shows before it is published: the unbuilt ADRs it builds on, and
// the sliced specs its hand-offs name. A `Blocked by` line counts as the wait it will be. The native
// edges those lines want and a spec's slices exist only once it is published, so they are not checked.
func ReviewDraft(draft Issue, adrs []ADR, tickets Tickets) Report {
	gaps := Check(draft, adrs, tickets)
	specs := handOffSpecs(draft.Body, tickets)
	return Report{Gaps: gaps, HandOffSpecs: specs}
}

// CheckDrafts reviews the drafts at paths against the ADRs and the tracker, and writes each draft that
// fails with its findings. A parent is the spec the drafts will be sub-issues of: the ADRs its
// `build:` lists are theirs, and its native edges are their waits, as they will be once published.
func CheckDrafts(ctx context.Context, w io.Writer, adrs []ADR, parent int, paths []string) error {
	drafts := make([]Issue, 0, len(paths))
	for _, path := range paths {
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		draft := ParseDraft(string(text))
		draft.Parent = parent
		drafts = append(drafts, draft)
	}
	if parent != 0 {
		waits, err := nativeBlockers(ctx, parent)
		if err != nil {
			return err
		}
		for i := range drafts {
			drafts[i].BlockedBy = waits
		}
	}
	tickets, err := Tracker{}.Tickets(ctx, adrs, drafts)
	if err != nil {
		return err
	}
	failed := 0
	for i, draft := range drafts {
		report := ReviewDraft(draft, adrs, tickets)
		if !report.Failed() {
			continue
		}
		failed++
		report.Write(w, paths[i]+": "+draft.Title)
	}
	fmt.Fprintln(w, "not checked in a draft: the native edge of each issue a `Blocked by` line names, and a spec's "+
		"slices; `mise run tickets:check -- <number>` checks them once it is published")
	if failed > 0 {
		return fmt.Errorf("%d draft(s) not ready for an agent: wait for a ticket that builds each unbuilt ADR "+
			"(a `Blocked by` line, a native edge once published) or add a line `Without ADR <NNNN>: <why>`, and "+
			"name the implementing sub-issue in hand-offs", failed)
	}
	return nil
}
