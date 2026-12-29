package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func providersCommand(p Program) *cli.Command {
	const providerArg = "provider"
	return Group("providers", "inspect Provider execution and provision managed accounts",
		managedAccountCommand(p),
		&cli.Command{
			Name:      "affected",
			Usage:     "list Connections before withdrawing a Provider",
			ArgsUsage: "<provider>",
			Arguments: []cli.Argument{
				&cli.StringArg{Name: providerArg, Required: true},
			},
			Action: WithModule(p, (*app.App).ConnectionWithdrawal, func(ctx context.Context, cmd *cli.Command, withdrawal *connections.Withdrawal) error {
				rows, err := withdrawal.Affected(ctx, providers.ID(cmd.StringArg(providerArg)))
				return commandline.ReportProviderWithdrawal(Out(cmd), rows, err)
			}),
		},
	)
}

func managedAccountCommand(p Program) *cli.Command {
	return &cli.Command{
		Name:      "provision-account",
		Usage:     "provision a managed Connection of a Provider and its first sender; read authorization JSON from stdin",
		ArgsUsage: "<workspace-id> <provider> <connection-name>",
		Arguments: []cli.Argument{
			&cli.Int64Arg{Name: flagWorkspaceID, Required: true},
			&cli.StringArg{Name: flagProvider, Required: true},
			&cli.StringArg{Name: flagConnectionName, Required: true},
		},
		Flags: []cli.Flag{
			&cli.StringFlag{Name: flagChannel, Value: string(channels.SMS), Usage: "the Channel of the first sender"},
			&cli.StringMapFlag{Name: flagSenderSetting, Usage: "a value of the sender, as the Provider's use schema names it (name=value, repeatable)"},
			&cli.BoolFlag{Name: flagDefault, Usage: "make the sender the Workspace's default for its Channel"},
			&cli.BoolFlag{Name: flagAllowRotation, Usage: "allow Workspace managers to replace account credentials"},
			&cli.BoolFlag{Name: flagAllowPause, Usage: "allow Workspace managers to pause or resume the Connection"},
			&cli.BoolFlag{Name: flagAllowDelete, Usage: "allow Workspace managers to delete the Connection after its uses are removed"},
		},
		Action: withCore(p, func(ctx context.Context, cmd *cli.Command, a *app.App) error {
			const maxAuthorizationSize = 64 << 10
			raw, err := io.ReadAll(io.LimitReader(cmd.Root().Reader, maxAuthorizationSize+1))
			if err != nil {
				return errors.New("could not read authorization from stdin")
			}
			var authorization map[string]string
			if len(raw) > maxAuthorizationSize || json.Unmarshal(raw, &authorization) != nil || authorization == nil {
				return errors.New("expected an authorization JSON object on stdin of at most 64 KiB")
			}
			module, err := a.Integrations()
			if err != nil {
				return err
			}
			scope, err := a.SystemScope(cmd.Int64Arg(flagWorkspaceID))
			if err != nil {
				return err
			}
			sender, err := module.ProvisionManaged(ctx, scope, integrations.ManagedInput{
				Channel:   channels.Channel(cmd.String(flagChannel)),
				Sender:    cmd.StringMap(flagSenderSetting),
				IsDefault: cmd.Bool(flagDefault),
				Account: connections.ManagedInput{
					CreateInput: connections.CreateInput{
						Name:          cmd.StringArg(flagConnectionName),
						ProviderID:    providers.ID(cmd.StringArg(flagProvider)),
						Authorization: authorization,
					},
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
			_, err = fmt.Fprintf(Out(cmd), "Connection %d, sender %d\n", *sender.Config.Generic.ConnectionID, sender.Row.ID)
			return err
		}),
	}
}
