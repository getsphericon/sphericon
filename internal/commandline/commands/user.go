package commands

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
)

// userCommand is the `user` group. `create-owner <email> <name...>` (ADR 0042) makes an Owner
// from a shell, with no Sign-up.
// `reset-second-factor <email>` (ADR 0020) is the way back in for a User locked out of
// their Second factor with nobody to reset it in the product (the sole Owner of a
// self-hosted instance).
func userCommand(p Program) *cli.Command {
	return Group("user", "create a first Owner or recover a User's access",
		&cli.Command{
			Name:      "create-owner",
			Usage:     "create a verified User with its first Workspace and print its one-time password",
			ArgsUsage: "<email> <name...>",
			Arguments: []cli.Argument{
				&cli.StringArg{Name: flagEmail, Required: true},
				&cli.StringArgs{Name: flagName, Max: -1},
			},
			Action: WithModule(p, (*app.App).SignUp, func(ctx context.Context, cmd *cli.Command, signUp *signup.OwnerCreation) error {
				email := cmd.StringArg(flagEmail)
				name := rest(cmd, flagName)
				password, err := signUp.CreateOwner(ctx, email, name)
				return commandline.ReportOwnerCreated(Out(cmd), email, password, err)
			}),
		},
		&cli.Command{
			Name:      "reset-second-factor",
			Usage:     "clear a User's Second factor and recovery codes and end their sessions",
			ArgsUsage: "<email>",
			Arguments: []cli.Argument{&cli.StringArg{Name: flagEmail, Required: true}},
			Action: WithModule(p, (*app.App).SecondFactors, func(ctx context.Context, cmd *cli.Command, factors *secondfactors.Module) error {
				email := cmd.StringArg(flagEmail)
				err := factors.ResetByStaff(ctx, email)
				return commandline.ReportSecondFactorReset(Out(cmd), email, err)
			}),
		},
	)
}
