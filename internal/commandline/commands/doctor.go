package commands

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/doctor"
)

// doctorCommand is `sphericon doctor [--json]`: it checks the Instance's configuration the way
// the server reads it and prints one line per check with a fix for each failure (exit 1 when
// any failed, doctor.ErrChecksFailed).
func doctorCommand(p Program) *cli.Command {
	return &cli.Command{
		Name:  "doctor",
		Usage: "check this Instance's configuration and say how to fix what is wrong",
		Flags: []cli.Flag{&cli.BoolFlag{Name: flagJSON, Usage: "print the report as JSON, for monitoring"}},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			seams := doctor.DefaultSeams()
			seams.License, seams.EditionVariables = p.edition.License, p.edition.Variables
			return doctor.Diagnose(ctx, p.env, seams, Out(cmd), cmd.Bool(flagJSON))
		},
	}
}
