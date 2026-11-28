package main

import (
	"context"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
)

// workspaceCommand is `sphericon workspace suspend|unsuspend` (ADR 0007): the bare
// staff member toggle for a Workspace's outbound-sending freeze. Everything above this
// mechanism (the automated detector, a Staff console) is EE.
func workspaceCommand(env string) *cli.Command {
	return group("workspace", "freeze or resume a Workspace's outbound sending",
		&cli.Command{
			Name:      "suspend",
			Usage:     "freeze outbound sending; the owner is told the reason",
			ArgsUsage: "<id> <reason...>",
			Arguments: []cli.Argument{
				&cli.StringArg{Name: flagID, Required: true},
				&cli.StringArgs{Name: flagReason, Max: -1},
			},
			Action: withModule(env, core.Suspender, func(ctx context.Context, cmd *cli.Command, suspender *suspension.Suspender) error {
				id := cmd.StringArg(flagID)
				reason := strings.Join(cmd.StringArgs(flagReason), " ")
				changed, err := suspender.SuspendByPublicID(ctx, id, suspension.SuspendInput{By: suspension.CLI, Reason: reason})
				return commandline.Suspension.Report(out(cmd), id, changed, err)
			}),
		},
		&cli.Command{
			Name:      "unsuspend",
			Usage:     "resume outbound sending",
			ArgsUsage: "<id>",
			Arguments: []cli.Argument{&cli.StringArg{Name: flagID, Required: true}},
			Action: withModule(env, core.Suspender, func(ctx context.Context, cmd *cli.Command, suspender *suspension.Suspender) error {
				id := cmd.StringArg(flagID)
				changed, err := suspender.UnsuspendByPublicID(ctx, id, suspension.CLI)
				return commandline.Unsuspension.Report(out(cmd), id, changed, err)
			}),
		},
	)
}
