// Package commandline is the Enterprise Edition's part of the command line: what a binary built with
// the Edition adds to the core's commands (commands.Edition), and what its own commands print.
//
// Governed by ee/LICENSE.
package commandline

import (
	"context"
	"errors"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/wiring"
	"github.com/getsphericon/sphericon/internal/commandline/commands"
)

// Edition is the Enterprise Edition for commands.Main.
var Edition = commands.Edition{
	App:     wiring.Edition,
	License: wiring.CheckLicense,
	Commands: func(p commands.Program) []*cli.Command {
		return []*cli.Command{serviceCredentialCommand(p)}
	},
}

// The names of the flags and arguments the commands read back.
const (
	flagExpiresIn = "expires-in"
	flagID        = "id"
	flagName      = "name"
	flagScopes    = "scopes"
)

// serviceCredentialCommand is `sphericon service-credential create|rotate|revoke|list` (ADR 0026),
// the only way a Service credential is created, rotated or revoked: no endpoint can. A value is
// shown once, when it is created, and only a hash of it is stored. A service may hold two
// active credentials at once, so a rotation is `rotate` (a second credential with the
// same name and scopes) followed by `revoke` of the old one once the service has switched.
func serviceCredentialCommand(p commands.Program) *cli.Command {
	expiresIn := func() cli.Flag {
		return &cli.DurationFlag{
			Name:  flagExpiresIn,
			Usage: "expire the credential this long from now (default: never)",
			Validator: func(v time.Duration) error {
				if v < 0 {
					return errors.New("--expires-in must not be negative (leave it out for a credential that never expires)")
				}
				return nil
			},
		}
	}
	// expiry is the flag's deadline, nil when it was not given.
	expiry := func(cmd *cli.Command) *time.Time {
		in := cmd.Duration(flagExpiresIn)
		if in == 0 {
			return nil
		}
		at := commands.Now().Add(in)
		return &at
	}
	return commands.Group("service-credential", "manage the Service credentials of the Staff surface",
		&cli.Command{
			Name:        "create",
			Usage:       "create a Service credential and print its value once",
			ArgsUsage:   "<name> <scope>[,<scope>...]",
			Description: "scopes: " + KnownScopes(),
			Flags:       []cli.Flag{expiresIn()},
			Arguments: []cli.Argument{
				&cli.StringArg{Name: flagName, Required: true},
				&cli.StringArg{Name: flagScopes, Required: true},
			},
			Action: commands.WithModule(p, wiring.ServiceCredentials, func(ctx context.Context, cmd *cli.Command, credentials *servicecredentials.Module) error {
				issued, err := credentials.IssueServiceCredential(ctx, servicecredentials.IssueInput{
					Name:      cmd.StringArg(flagName),
					Scopes:    ParseScopes(cmd.StringArg(flagScopes)),
					ExpiresAt: expiry(cmd),
				})
				return ReportCredentialIssued(commands.Out(cmd), issued, err)
			}),
		},
		&cli.Command{
			Name:      "rotate",
			Usage:     "issue a second credential with the same name and scopes",
			ArgsUsage: "<id>",
			Flags:     []cli.Flag{expiresIn()},
			Arguments: []cli.Argument{&cli.IntArg{Name: flagID, Required: true}},
			Action: commands.WithModule(p, wiring.ServiceCredentials, func(ctx context.Context, cmd *cli.Command, credentials *servicecredentials.Module) error {
				id := int64(cmd.IntArg(flagID))
				issued, err := credentials.RotateServiceCredential(ctx, id, expiry(cmd))
				return ReportCredentialRotated(commands.Out(cmd), id, issued, err)
			}),
		},
		&cli.Command{
			Name:      "revoke",
			Usage:     "refuse a credential from now on",
			ArgsUsage: "<id>",
			Arguments: []cli.Argument{&cli.IntArg{Name: flagID, Required: true}},
			Action: commands.WithModule(p, wiring.ServiceCredentials, func(ctx context.Context, cmd *cli.Command, credentials *servicecredentials.Module) error {
				id := int64(cmd.IntArg(flagID))
				err := credentials.RevokeServiceCredential(ctx, id)
				return ReportCredentialRevoked(commands.Out(cmd), id, err)
			}),
		},
		&cli.Command{
			Name:      "list",
			Usage:     "list the credentials, optionally of one name",
			ArgsUsage: "[<name>]",
			Arguments: []cli.Argument{&cli.StringArg{Name: flagName}},
			Action: commands.WithModule(p, wiring.ServiceCredentials, func(ctx context.Context, cmd *cli.Command, credentials *servicecredentials.Module) error {
				list, err := credentials.ServiceCredentials(ctx, cmd.StringArg(flagName))
				return ReportCredentials(commands.Out(cmd), list, commands.Now(), err)
			}),
		},
	)
}
