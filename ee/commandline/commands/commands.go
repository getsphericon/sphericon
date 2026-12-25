// Package commands is the Enterprise Edition's part of the command line: what a binary built with
// the Edition adds to the core's commands (core.Edition).
//
// Governed by ee/LICENSE.
package commands

import (
	"context"
	"errors"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/ee/commandline"
	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/wiring"
	core "github.com/getsphericon/sphericon/internal/commandline/commands"
)

// Edition is the Enterprise Edition for commands.Main.
var Edition = core.Edition{
	App:       wiring.Edition,
	Variables: wiring.Variables(),
	License:   wiring.CheckLicense,
	Commands: func(p core.Program) []*cli.Command {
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
func serviceCredentialCommand(p core.Program) *cli.Command {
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
		at := core.Now().Add(in)
		return &at
	}
	return core.Group("service-credential", "manage the Service credentials of the Staff surface",
		&cli.Command{
			Name:        "create",
			Usage:       "create a Service credential and print its value once",
			ArgsUsage:   "<name> <scope>[,<scope>...]",
			Description: "scopes: " + commandline.KnownScopes(),
			Flags:       []cli.Flag{expiresIn()},
			Arguments: []cli.Argument{
				&cli.StringArg{Name: flagName, Required: true},
				&cli.StringArg{Name: flagScopes, Required: true},
			},
			Action: core.WithModule(p, wiring.ServiceCredentials, func(ctx context.Context, cmd *cli.Command, credentials *servicecredentials.Module) error {
				issued, err := credentials.IssueServiceCredential(ctx, servicecredentials.IssueInput{
					Name:      cmd.StringArg(flagName),
					Scopes:    commandline.ParseScopes(cmd.StringArg(flagScopes)),
					ExpiresAt: expiry(cmd),
				})
				return commandline.ReportCredentialIssued(core.Out(cmd), issued, err)
			}),
		},
		&cli.Command{
			Name:      "rotate",
			Usage:     "issue a second credential with the same name and scopes",
			ArgsUsage: "<id>",
			Flags:     []cli.Flag{expiresIn()},
			Arguments: []cli.Argument{&cli.IntArg{Name: flagID, Required: true}},
			Action: core.WithModule(p, wiring.ServiceCredentials, func(ctx context.Context, cmd *cli.Command, credentials *servicecredentials.Module) error {
				id := int64(cmd.IntArg(flagID))
				issued, err := credentials.RotateServiceCredential(ctx, id, expiry(cmd))
				return commandline.ReportCredentialRotated(core.Out(cmd), id, issued, err)
			}),
		},
		&cli.Command{
			Name:      "revoke",
			Usage:     "refuse a credential from now on",
			ArgsUsage: "<id>",
			Arguments: []cli.Argument{&cli.IntArg{Name: flagID, Required: true}},
			Action: core.WithModule(p, wiring.ServiceCredentials, func(ctx context.Context, cmd *cli.Command, credentials *servicecredentials.Module) error {
				id := int64(cmd.IntArg(flagID))
				err := credentials.RevokeServiceCredential(ctx, id)
				return commandline.ReportCredentialRevoked(core.Out(cmd), id, err)
			}),
		},
		&cli.Command{
			Name:      "list",
			Usage:     "list the credentials, optionally of one name",
			ArgsUsage: "[<name>]",
			Arguments: []cli.Argument{&cli.StringArg{Name: flagName}},
			Action: core.WithModule(p, wiring.ServiceCredentials, func(ctx context.Context, cmd *cli.Command, credentials *servicecredentials.Module) error {
				list, err := credentials.ServiceCredentials(ctx, cmd.StringArg(flagName))
				return commandline.ReportCredentials(core.Out(cmd), list, core.Now(), err)
			}),
		},
	)
}
