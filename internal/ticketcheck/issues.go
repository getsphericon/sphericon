package ticketcheck

import (
	"context"
	"fmt"
	"io"
	"strconv"
)

// CheckIssues reviews the issues args number, or every open ready-for-agent issue when it is empty,
// against the ADRs and the tracker, and writes each one that fails with its findings.
func CheckIssues(ctx context.Context, w io.Writer, adrs []ADR, args []string) error {
	tracker := Tracker{}
	issues, err := selectIssues(ctx, tracker, args)
	if err != nil {
		return err
	}
	tickets, err := tracker.Tickets(ctx, adrs, issues)
	if err != nil {
		return err
	}
	failed := writeFailed(w, issues, func(i int) (Report, string) {
		return Review(issues[i], adrs, tickets), fmt.Sprintf("#%d %s", issues[i].Number, issues[i].Title)
	})
	if failed > 0 {
		return fmt.Errorf("%d ticket(s) not ready for an agent: wait for a ticket that builds each unbuilt ADR "+
			"(a native edge) or add a line `Without ADR <NNNN>: <why>`, give each `Blocked by` issue a native edge, "+
			"slice a spec with `/to-tickets`, and name its implementing sub-issue in hand-offs", failed)
	}
	return nil
}

// selectIssues returns the named issues, or every open ready-for-agent issue.
func selectIssues(ctx context.Context, tracker Tracker, args []string) ([]Issue, error) {
	if len(args) == 0 {
		return tracker.Ready(ctx)
	}
	var issues []Issue
	for _, arg := range args {
		number, err := strconv.Atoi(arg)
		if err != nil {
			return nil, fmt.Errorf("%q is not an issue number", arg)
		}
		issue, err := tracker.Issue(ctx, number)
		if err != nil {
			return nil, err
		}
		issues = append(issues, issue)
	}
	return issues, nil
}

// writeFailed writes each of the issues whose review fails, under its header, and returns how many
// did. check reviews the issue at an index and names its header.
func writeFailed(w io.Writer, issues []Issue, check func(i int) (Report, string)) int {
	failed := 0
	for i := range issues {
		report, header := check(i)
		if !report.Failed() {
			continue
		}
		failed++
		report.Write(w, header)
	}
	return failed
}
