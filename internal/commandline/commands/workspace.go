package commands

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
)

// workspaceCommand is `sphericon workspace suspend|unsuspend` (ADR 0007): the bare
// staff member toggle for a Workspace's outbound-sending freeze. Everything above this
// mechanism (the automated detector, a Staff console) is EE.
func workspaceCommand(p Program) *cli.Command {
	return Group("workspace", "freeze or resume a Workspace's outbound sending",
		&cli.Command{
			Name:      "suspend",
			Usage:     "freeze outbound sending; the owner is told the reason",
			ArgsUsage: "<id> <reason...>",
			Arguments: []cli.Argument{
				&cli.Int64Arg{Name: flagID, Required: true},
				&cli.StringArgs{Name: flagReason, Max: -1},
			},
			Action: WithModule(p, (*app.App).Suspender, func(ctx context.Context, cmd *cli.Command, suspender *suspension.Suspender) error {
				id := cmd.Int64Arg(flagID)
				reason := rest(cmd, flagReason)
				changed, err := suspender.Suspend(ctx, id, suspension.SuspendInput{By: suspension.CLI, Reason: reason})
				return commandline.Suspension.Report(Out(cmd), id, changed, err)
			}),
		},
		&cli.Command{
			Name:      "unsuspend",
			Usage:     "resume outbound sending",
			ArgsUsage: "<id>",
			Arguments: []cli.Argument{&cli.Int64Arg{Name: flagID, Required: true}},
			Action: WithModule(p, (*app.App).Suspender, func(ctx context.Context, cmd *cli.Command, suspender *suspension.Suspender) error {
				id := cmd.Int64Arg(flagID)
				changed, err := suspender.Unsuspend(ctx, id, suspension.CLI)
				return commandline.Unsuspension.Report(Out(cmd), id, changed, err)
			}),
		},
	)
}
