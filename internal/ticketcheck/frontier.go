package ticketcheck

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Pick is a unit of work one can take now: a spec (an issue with open sub-issues) or a standalone
// ready-for-agent ticket.
type Pick struct {
	Number    int
	Title     string
	Spec      bool
	Open      int   // a spec's open sub-issues; 1 for a ticket
	Startable []int // a spec's ready-for-agent sub-issues with no open blocker; the ticket itself when it has none
	// NeedsTriage is a spec's sub-issues with no open blocker that lack ready-for-agent: free, but
	// not to be started until triaged.
	NeedsTriage []int
	Outside     []int // open blockers outside the spec (the ticket's own blockers)
	Unlocks     int   // open tickets outside it that one of its tickets blocks directly
	Taken       []int // open pull requests that close it: someone is on it already
}

// Frontier answers "what can be taken next": every spec and every standalone ready-for-agent
// ticket: the free ones (no open pull request closes them) before the taken, those that wait for
// nothing outside them first, then the ones that unlock the most other work, then the ones with more
// tickets to start at once.
func Frontier(nodes []Node) []Pick {
	blocks := map[int][]int{}
	for i := range nodes {
		n := &nodes[i]
		for _, b := range n.BlockedBy {
			blocks[b] = append(blocks[b], n.Number)
		}
	}
	byNumber := make(map[int]Node, len(nodes))
	for i := range nodes {
		n := &nodes[i]
		byNumber[n.Number] = *n
	}
	pick := func(n *Node, members []int) Pick {
		inside := map[int]bool{n.Number: true}
		for _, m := range members {
			inside[m] = true
		}
		p := Pick{Number: n.Number, Title: n.Title, Spec: len(n.SubIssues) > 0, Open: len(members),
			Taken: n.PullRequests}
		outside, unlocked := map[int]bool{}, map[int]bool{}
		for _, m := range members {
			if len(byNumber[m].BlockedBy) == 0 {
				if slices.Contains(byNumber[m].Labels, "ready-for-agent") {
					p.Startable = append(p.Startable, m)
				} else {
					p.NeedsTriage = append(p.NeedsTriage, m)
				}
			}
			for _, b := range byNumber[m].BlockedBy {
				if !inside[b] {
					outside[b] = true
				}
			}
			for _, u := range blocks[m] {
				if !inside[u] {
					unlocked[u] = true
				}
			}
		}
		p.Outside = slices.Sorted(maps.Keys(outside))
		p.Unlocks = len(unlocked)
		slices.Sort(p.Startable)
		slices.Sort(p.NeedsTriage)
		return p
	}
	var picks []Pick
	for i := range nodes {
		n := &nodes[i]
		switch {
		case len(n.SubIssues) > 0:
			picks = append(picks, pick(n, n.SubIssues))
		case n.Parent == 0 && slices.Contains(n.Labels, "ready-for-agent"):
			picks = append(picks, pick(n, []int{n.Number}))
		}
	}
	slices.SortStableFunc(picks, func(a, b Pick) int {
		return cmp.Or(
			cmp.Compare(len(a.Taken), len(b.Taken)),
			cmp.Compare(len(a.Outside), len(b.Outside)),
			cmp.Compare(b.Unlocks, a.Unlocks),
			cmp.Compare(len(b.Startable), len(a.Startable)),
			cmp.Compare(a.Number, b.Number),
		)
	})
	return picks
}

// String is the pick as `tickets:frontier` prints it.
func (p Pick) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "#%d ", p.Number)
	switch {
	case p.Spec:
		fmt.Fprintf(&b, "spec, %d of %d open tickets startable", len(p.Startable), p.Open)
	case len(p.Startable) > 0:
		b.WriteString("ticket, startable")
	default:
		b.WriteString("ticket, blocked")
	}
	fmt.Fprintf(&b, ", unlocks %d: %s", p.Unlocks, p.Title)
	if p.Spec && len(p.Startable) > 0 {
		fmt.Fprintf(&b, "\n  start with %s", refs(p.Startable))
	}
	if len(p.NeedsTriage) > 0 {
		fmt.Fprintf(&b, "\n  needs triage: %s", refs(p.NeedsTriage))
	}
	if len(p.Outside) > 0 {
		fmt.Fprintf(&b, "\n  waits for %s", refs(p.Outside))
	}
	if len(p.Taken) > 0 {
		fmt.Fprintf(&b, "\n  taken: closed by the open %s", refs(p.Taken))
	}
	return b.String()
}
