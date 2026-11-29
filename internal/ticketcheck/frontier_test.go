package ticketcheck_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/ticketcheck"
)

func TestFrontierPutsFreeWorkFirstAndCountsWhatItUnlocks(t *testing.T) {
	// Spec #10 has #11 (free) and #12 (behind #11); #12 blocks #30 outside it. Spec #20 has #21,
	// which waits for #40, a ticket outside it. #40 and #30 are standalone ready-for-agent tickets;
	// #50 is a standalone ticket nobody marked ready; spec #60 is taken: pull request #99 closes it.
	nodes := []ticketcheck.Node{
		{Number: 10, Title: "Spec A", SubIssues: []int{11, 12}},
		{Number: 11, Title: "A one", Parent: 10},
		{Number: 12, Title: "A two", Parent: 10, BlockedBy: []int{11}},
		{Number: 20, Title: "Spec B", SubIssues: []int{21}},
		{Number: 21, Title: "B one", Parent: 20, BlockedBy: []int{40}},
		{Number: 30, Title: "Uses A", Labels: []string{"ready-for-agent"}, BlockedBy: []int{12}},
		{Number: 40, Title: "Needed by B", Labels: []string{"ready-for-agent"}},
		{Number: 50, Title: "Not ready"},
		{Number: 60, Title: "Spec C", SubIssues: []int{61}, PullRequests: []int{99}},
		{Number: 61, Title: "C one", Parent: 60},
	}
	picks := ticketcheck.Frontier(nodes)
	numbers := make([]int, len(picks))
	for i, p := range picks {
		numbers[i] = p.Number
	}
	require.Equal(t, []int{10, 40, 20, 30, 60}, numbers)

	require.Equal(t, "#10 spec, 1 of 2 open tickets startable, unlocks 1: Spec A\n  start with #11", picks[0].String())
	require.Equal(t, "#40 ticket, startable, unlocks 1: Needed by B", picks[1].String())
	require.Equal(t, "#20 spec, 0 of 1 open tickets startable, unlocks 0: Spec B\n  waits for #40", picks[2].String())
	require.Equal(t, "#30 ticket, blocked, unlocks 0: Uses A\n  waits for #12", picks[3].String())
	require.Equal(t, "#60 spec, 1 of 1 open tickets startable, unlocks 0: Spec C\n  start with #61\n"+
		"  taken: closed by the open #99", picks[4].String())
}
