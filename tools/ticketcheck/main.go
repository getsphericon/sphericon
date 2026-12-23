// Command ticketcheck runs the checks of internal/ticketcheck: that every ADR says whether it is
// built (`adrs`, part of `mise run check:adr`), that a ticket ready for an agent is ready
// (`issues`, `mise run tickets:check`), and that a ticket or a spec written on disk is, before it is
// published (`draft`, `mise run tickets:draft`).
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/ticketcheck"
)

const (
	adrDir     = "docs/adr"
	flagParent = "parent"
	argFile    = "file"
)

func main() {
	if err := newRoot().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func newRoot() *cli.Command {
	return &cli.Command{
		Name:  "ticketcheck",
		Usage: "whether ADRs are built, and whether a ticket ready for an agent is ready: built ADRs, native edges, a sliced spec",
		Action: func(_ context.Context, cmd *cli.Command) error {
			if cmd.Args().Present() {
				return fmt.Errorf("unknown command %q (see `ticketcheck --help`)", cmd.Args().First())
			}
			return errors.New("a command is required (see `ticketcheck --help`)")
		},
		Commands: []*cli.Command{
			{
				Name:  "adrs",
				Usage: "every ADR's `build:` field is valid, and every ADR from " + strconv.Itoa(ticketcheck.RecordedFrom) + " on has one",
				Action: func(context.Context, *cli.Command) error {
					adrs, err := ticketcheck.LoadADRs(adrDir)
					if err != nil {
						return err
					}
					return ticketcheck.CheckADRs(adrs)
				},
			},
			{
				Name:      "issues",
				Usage:     "the named issues, or every open ready-for-agent issue, build on built ADRs, carry a native edge for each `Blocked by` issue, are sliced when a spec, and name the implementing sub-issue in hand-offs to open sliced specs",
				ArgsUsage: "[<number>...]",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					adrs, err := ticketcheck.LoadADRs(adrDir)
					if err != nil {
						return err
					}
					return ticketcheck.CheckIssues(ctx, cmd.Root().Writer, adrs, cmd.Args().Slice())
				},
			},
			{
				Name: "draft",
				Usage: "the named Markdown files, a ticket or a spec before it is published (a first `# ` line is its " +
					"title), build on built ADRs and name the implementing sub-issue in hand-offs; the native edges " +
					"and a spec's slices wait for `issues` once it is published",
				Arguments: []cli.Argument{&cli.StringArgs{Name: argFile, Min: 1, Max: -1}},
				Flags: []cli.Flag{&cli.IntFlag{
					Name:  flagParent,
					Usage: "the spec the drafts will be sub-issues of: the ADRs its `build:` lists are theirs, its native edges their waits",
				}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					adrs, err := ticketcheck.LoadADRs(adrDir)
					if err != nil {
						return err
					}
					return ticketcheck.CheckDrafts(ctx, cmd.Root().Writer, adrs, cmd.Int(flagParent), cmd.StringArgs(argFile))
				},
			},
			{
				Name: "frontier",
				Usage: "what can be taken next: every spec and standalone ready-for-agent ticket, the ones " +
					"that wait for nothing outside them first, then by the open tickets they unlock",
				Action: func(ctx context.Context, _ *cli.Command) error {
					nodes, err := ticketcheck.Tracker{}.OpenGraph(ctx)
					if err != nil {
						return err
					}
					picks := ticketcheck.Frontier(nodes)
					for i := range picks {
						fmt.Println(picks[i])
					}
					return nil
				},
			},
			{
				Name: "graph",
				Usage: "every open issue with its native blockers, how many tickets it waits for, the edges to a " +
					"whole spec and the edges another edge already implies, longest wait first",
				Action: func(ctx context.Context, _ *cli.Command) error {
					nodes, err := ticketcheck.Tracker{}.OpenGraph(ctx)
					if err != nil {
						return err
					}
					rows := ticketcheck.Graph(nodes)
					for i := range rows {
						fmt.Println(rows[i])
					}
					return nil
				},
			},
		},
	}
}
