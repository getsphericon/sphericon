package ticketcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// ReadyLabel marks a ticket an agent may take.
const ReadyLabel = "ready-for-agent"

// LoadADRs reads every ADR of a directory.
func LoadADRs(dir string) ([]ADR, error) {
	names, err := filepath.Glob(filepath.Join(dir, "[0-9][0-9][0-9][0-9]-*.md"))
	if err != nil {
		return nil, err
	}
	adrs := make([]ADR, 0, len(names))
	for _, name := range names {
		text, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		adr, err := ParseADR(name, string(text))
		if err != nil {
			return nil, err
		}
		adrs = append(adrs, adr)
	}
	return adrs, nil
}

// Tracker reads the issues of the repository through the gh CLI.
type Tracker struct{}

type ghLabel struct {
	Name string `json:"name"`
}

// Tickets returns how each issue stands, open, closed as completed or closed as not planned (a
// number that is no issue counts as completed), and the sub-issues of every open ticket an ADR's
// `build:` lists. The same query checks the specs named in hand-off lines.
func (Tracker) Tickets(ctx context.Context, adrs []ADR, issues []Issue) (Tickets, error) {
	states, err := issueStates(ctx)
	if err != nil {
		return nil, err
	}
	t := tracked{states: states, subIssues: map[int][]int{}, bodies: map[int]string{}}
	var listed []int
	for _, adr := range adrs {
		for _, n := range adr.Build.Tickets {
			if t.State(n) == Open && !slices.Contains(listed, n) {
				listed = append(listed, n)
			}
		}
	}
	for _, issue := range issues {
		for _, n := range handOffTargets(issue.Body) {
			if _, exists := states[n]; exists && !slices.Contains(listed, n) {
				listed = append(listed, n)
			}
		}
	}
	if len(listed) == 0 {
		return t, nil
	}
	var query strings.Builder
	query.WriteString("query($owner: String!, $name: String!) { repository(owner: $owner, name: $name) {")
	for _, n := range listed {
		fmt.Fprintf(&query, " i%d: issue(number: %d) { body subIssues(first: 100) { nodes { number } } }", n, n)
	}
	query.WriteString(" } }")
	out, err := gh(ctx, "api", "graphql", "-F", "owner={owner}", "-F", "name={repo}", "-f", "query="+query.String())
	if err != nil {
		return nil, err
	}
	var found struct {
		Data struct {
			Repository map[string]struct {
				Body      string `json:"body"`
				SubIssues struct {
					Nodes []struct {
						Number int `json:"number"`
					} `json:"nodes"`
				} `json:"subIssues"`
			} `json:"repository"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &found); err != nil {
		return nil, fmt.Errorf("gh api graphql: %w", err)
	}
	for _, n := range listed {
		issue := found.Data.Repository["i"+strconv.Itoa(n)]
		t.bodies[n] = issue.Body
		for _, node := range issue.SubIssues.Nodes {
			t.subIssues[n] = append(t.subIssues[n], node.Number)
		}
	}
	return t, nil
}

type tracked struct {
	states    map[int]TicketState
	subIssues map[int][]int
	bodies    map[int]string
}

func (t tracked) State(n int) TicketState {
	if state, ok := t.states[n]; ok {
		return state
	}
	return Completed
}

func (t tracked) SubIssues(n int) []int { return t.subIssues[n] }

func (t tracked) Body(n int) string { return t.bodies[n] }

func issueStates(ctx context.Context) (map[int]TicketState, error) {
	out, err := gh(ctx, "issue", "list", "--state", "all", "--limit", "100000", "--json", "number,state,stateReason",
		"--jq", `.[] | "\(.number) \(.state) \(.stateReason)"`)
	if err != nil {
		return nil, err
	}
	states := map[int]TicketState{}
	for line := range strings.Lines(out) {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		n, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, fmt.Errorf("gh issue list: %q is not a number", fields[0])
		}
		switch {
		case fields[1] == "OPEN":
			states[n] = Open
		case len(fields) > 2 && fields[2] == "NOT_PLANNED":
			states[n] = NotPlanned
		default:
			states[n] = Completed
		}
	}
	return states, nil
}

// ticketFields selects what an Issue is made of: a sub-issue waits for what its parent waits for.
const ticketFields = `fragment ticket on Issue {
  number title body
  parent { number blockedBy(first: 100) { nodes { number } } }
  blockedBy(first: 100) { nodes { number } }
  subIssues(first: 100) { nodes { number } }
}`

type ghRefs struct {
	Nodes []struct {
		Number int `json:"number"`
	} `json:"nodes"`
}

func (r ghRefs) numbers() []int {
	numbers := make([]int, 0, len(r.Nodes))
	for _, node := range r.Nodes {
		numbers = append(numbers, node.Number)
	}
	return numbers
}

type ghTicket struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Parent *struct {
		Number    int    `json:"number"`
		BlockedBy ghRefs `json:"blockedBy"`
	} `json:"parent"`
	BlockedBy ghRefs `json:"blockedBy"`
	SubIssues ghRefs `json:"subIssues"`
}

func (g *ghTicket) issue() Issue {
	issue := Issue{Number: g.Number, Title: g.Title, Body: g.Body,
		BlockedBy: g.BlockedBy.numbers(), SubIssues: g.SubIssues.numbers()}
	if g.Parent != nil {
		issue.Parent = g.Parent.Number
		issue.BlockedBy = append(issue.BlockedBy, g.Parent.BlockedBy.numbers()...)
	}
	return issue
}

// Ready returns the open issues labelled ready-for-agent, newest first, in one paginated query.
func (Tracker) Ready(ctx context.Context) ([]Issue, error) {
	const query = `query($owner: String!, $name: String!, $label: String!, $endCursor: String) {
  repository(owner: $owner, name: $name) {
    issues(states: OPEN, labels: [$label], orderBy: {field: CREATED_AT, direction: DESC}, first: 100, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes { ...ticket }
    }
  }
}
` + ticketFields
	out, err := gh(ctx, "api", "graphql", "--paginate", "--slurp",
		"-F", "owner={owner}", "-F", "name={repo}", "-f", "label="+ReadyLabel, "-f", "query="+query)
	if err != nil {
		return nil, err
	}
	var pages []struct {
		Data struct {
			Repository struct {
				Issues struct {
					Nodes []ghTicket `json:"nodes"`
				} `json:"issues"`
			} `json:"repository"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &pages); err != nil {
		return nil, fmt.Errorf("gh api graphql: %w", err)
	}
	var issues []Issue
	for _, page := range pages {
		found := page.Data.Repository.Issues.Nodes
		for i := range found {
			issues = append(issues, found[i].issue())
		}
	}
	return issues, nil
}

// Issue returns one issue.
func (Tracker) Issue(ctx context.Context, number int) (Issue, error) {
	const query = `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) { issue(number: $number) { ...ticket } }
}
` + ticketFields
	out, err := gh(ctx, "api", "graphql",
		"-F", "owner={owner}", "-F", "name={repo}", "-F", "number="+strconv.Itoa(number), "-f", "query="+query)
	if err != nil {
		return Issue{}, err
	}
	var found struct {
		Data struct {
			Repository struct {
				Issue ghTicket `json:"issue"`
			} `json:"repository"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &found); err != nil {
		return Issue{}, fmt.Errorf("gh api graphql: %w", err)
	}
	return found.Data.Repository.Issue.issue(), nil
}

// nativeBlockers reads the issues that natively block one, every page of them.
func nativeBlockers(ctx context.Context, number int) ([]int, error) {
	endpoint := fmt.Sprintf("repos/{owner}/{repo}/issues/%d/dependencies/blocked_by", number)
	out, err := gh(ctx, "api", "--paginate", endpoint, "--jq", ".[].number")
	if err != nil {
		return nil, err
	}
	var found []int
	for field := range strings.FieldsSeq(out) {
		n, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("%s of #%d: %q is not a number", endpoint, number, field)
		}
		found = append(found, n)
	}
	return found, nil
}

func gh(ctx context.Context, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("gh %s: %w\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.String(), nil
}

// OpenGraph reads every open issue with its labels, its parent, its edges to other open issues and
// the open pull requests that close it, in one paginated query.
func (Tracker) OpenGraph(ctx context.Context) ([]Node, error) {
	const query = `query($owner: String!, $name: String!, $endCursor: String) {
  repository(owner: $owner, name: $name) {
    issues(states: OPEN, first: 100, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes {
        number title
        labels(first: 20) { nodes { name } }
        parent { number }
        blockedBy(first: 100) { nodes { number state } }
        subIssues(first: 100) { nodes { number state } }
        closedByPullRequestsReferences(first: 10, includeClosedPrs: false) { nodes { number } }
      }
    }
  }
}`
	out, err := gh(ctx, "api", "graphql", "--paginate", "--slurp",
		"-F", "owner={owner}", "-F", "name={repo}", "-f", "query="+query)
	if err != nil {
		return nil, err
	}
	type ref struct {
		Number int    `json:"number"`
		State  string `json:"state"`
	}
	var pages []struct {
		Data struct {
			Repository struct {
				Issues struct {
					Nodes []struct {
						Number int    `json:"number"`
						Title  string `json:"title"`
						Labels struct {
							Nodes []ghLabel `json:"nodes"`
						} `json:"labels"`
						Parent    *ref `json:"parent"`
						BlockedBy struct {
							Nodes []ref `json:"nodes"`
						} `json:"blockedBy"`
						SubIssues struct {
							Nodes []ref `json:"nodes"`
						} `json:"subIssues"`
						PullRequests struct {
							Nodes []ref `json:"nodes"`
						} `json:"closedByPullRequestsReferences"`
					} `json:"nodes"`
				} `json:"issues"`
			} `json:"repository"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &pages); err != nil {
		return nil, fmt.Errorf("gh api graphql: %w", err)
	}
	open := func(refs []ref) []int {
		var numbers []int
		for _, r := range refs {
			if r.State == "OPEN" {
				numbers = append(numbers, r.Number)
			}
		}
		return numbers
	}
	var nodes []Node
	for _, page := range pages {
		issues := page.Data.Repository.Issues.Nodes
		for i := range issues {
			issue := &issues[i]
			node := Node{Number: issue.Number, Title: issue.Title,
				BlockedBy: open(issue.BlockedBy.Nodes), SubIssues: open(issue.SubIssues.Nodes)}
			for _, label := range issue.Labels.Nodes {
				node.Labels = append(node.Labels, label.Name)
			}
			if issue.Parent != nil {
				node.Parent = issue.Parent.Number
			}
			for _, pr := range issue.PullRequests.Nodes {
				node.PullRequests = append(node.PullRequests, pr.Number)
			}
			nodes = append(nodes, node)
		}
	}
	return nodes, nil
}
