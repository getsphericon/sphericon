package main

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
)

func verificationMailCommand(env string) *cli.Command {
	return group("verification-mail", "manage the Instance's Sign-up verification mail", &cli.Command{
		Name:  "recover",
		Usage: "queue original verification mail blocked by sender configuration and report outcomes as JSON lines",
		Action: withModule(env, core.VerificationRecovery, func(ctx context.Context, cmd *cli.Command, recovery *noticedelivery.VerificationRecovery) error {
			return commandline.RecoverVerificationMail(ctx, out(cmd), recovery)
		}),
	})
}
