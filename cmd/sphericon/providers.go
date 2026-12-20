package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func providersCommand(env string) *cli.Command {
	const providerArg = "provider"
	return group("providers", "inspect Provider execution and provision managed accounts",
		managedVonageCommand(env),
		&cli.Command{
			Name:      "affected",
			Usage:     "list Connections before withdrawing a Provider",
			ArgsUsage: "<provider>",
			Arguments: []cli.Argument{
				&cli.StringArg{Name: providerArg, Required: true},
			},
			Action: withModule(env, core.ConnectionWithdrawal, func(ctx context.Context, cmd *cli.Command, withdrawal *connections.Withdrawal) error {
				rows, err := withdrawal.Affected(ctx, providers.ID(cmd.StringArg(providerArg)))
				return commandline.ReportProviderWithdrawal(out(cmd), rows, err)
			}),
		},
	)
}

func managedVonageCommand(env string) *cli.Command {
	return &cli.Command{
		Name:      "provision-vonage",
		Usage:     "provision a managed Connection and SMS sender; read authorization JSON from stdin",
		ArgsUsage: "<workspace-id> <connection-name> <sender>",
		Arguments: []cli.Argument{
			&cli.Int64Arg{Name: flagWorkspaceID, Required: true},
			&cli.StringArg{Name: flagConnectionName, Required: true},
			&cli.StringArg{Name: flagSender, Required: true},
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: flagDefault, Usage: "make the sender the Workspace's default for SMS"},
			&cli.BoolFlag{Name: flagAllowRotation, Usage: "allow Workspace managers to replace account credentials"},
			&cli.BoolFlag{Name: flagAllowPause, Usage: "allow Workspace managers to pause or resume the Connection"},
			&cli.BoolFlag{Name: flagAllowDelete, Usage: "allow Workspace managers to delete the Connection after its uses are removed"},
		},
		Action: withCore(env, func(ctx context.Context, cmd *cli.Command, c core) error {
			const maxAuthorizationSize = 64 << 10
			raw, err := io.ReadAll(io.LimitReader(cmd.Root().Reader, maxAuthorizationSize+1))
			if err != nil {
				return errors.New("could not read authorization from stdin")
			}
			var authorization map[string]string
			if len(raw) > maxAuthorizationSize || json.Unmarshal(raw, &authorization) != nil || authorization == nil {
				return errors.New("expected an authorization JSON object on stdin of at most 64 KiB")
			}
			sender, err := c.ProvisionManagedVonage(ctx, cmd.Int64Arg(flagWorkspaceID), integrations.ManagedVonageInput{
				IsDefault: cmd.Bool(flagDefault),
				Account: connections.ManagedVonageInput{
					Name:          cmd.StringArg(flagConnectionName),
					Authorization: authorization,
					Sender:        connections.SMSSenderOptions{Settings: map[string]string{providers.SMSSenderSetting: cmd.StringArg(flagSender)}},
					Controls: connections.MemberControls{
						ChangeAuthorization: cmd.Bool(flagAllowRotation),
						SetPause:            cmd.Bool(flagAllowPause),
						Delete:              cmd.Bool(flagAllowDelete),
					},
				},
			})
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(out(cmd), "Connection %d, sender %d\n", *sender.Config.Generic.ConnectionID, sender.Row.ID)
			return err
		}),
	}
}
