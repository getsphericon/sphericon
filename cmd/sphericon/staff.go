package main

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/kernel/emailaddress"
)

// staffCommand bootstraps Staff access and recovers Staff credentials on every Instance (ADR 0226).
func staffCommand(env string) *cli.Command {
	return group("staff", "manage platform Staff members",
		&cli.Command{
			Name:      "create",
			Usage:     "bootstrap the first Staff member and print their one-time password",
			ArgsUsage: "<email>",
			Arguments: []cli.Argument{&cli.StringArg{Name: flagEmail, Required: true}},
			Action: withModule(env, core.StaffMembers, func(ctx context.Context, cmd *cli.Command, members *staffmembers.Module) error {
				email := cmd.StringArg(flagEmail)
				password, err := members.Create(ctx, email)
				return commandline.ReportStaffCreated(out(cmd), email, password, err)
			}),
		},
		&cli.Command{
			Name:      "reset-password",
			Usage:     "generate a new password for a Staff member and end their sessions",
			ArgsUsage: "<email>",
			Arguments: []cli.Argument{&cli.StringArg{Name: flagEmail, Required: true}},
			Action: withModule(env, core.StaffMembers, func(ctx context.Context, cmd *cli.Command, members *staffmembers.Module) error {
				email := cmd.StringArg(flagEmail)
				address, err := emailaddress.Parse(email)
				if err != nil {
					// What is no address is held by no Staff member.
					return commandline.ReportStaffPasswordReset(out(cmd), email, "", staffmembers.ErrNotFound)
				}
				password, err := members.ResetPassword(ctx, address)
				return commandline.ReportStaffPasswordReset(out(cmd), email, password, err)
			}),
		},
		&cli.Command{
			Name:      "reset-totp",
			Usage:     "clear a Staff member's TOTP and end their sessions",
			ArgsUsage: "<email>",
			Arguments: []cli.Argument{&cli.StringArg{Name: flagEmail, Required: true}},
			Action: withModule(env, core.StaffMembers, func(ctx context.Context, cmd *cli.Command, members *staffmembers.Module) error {
				email := cmd.StringArg(flagEmail)
				err := members.ResetTOTP(ctx, email)
				return commandline.ReportTOTPReset(out(cmd), email, err)
			}),
		},
	)
}
