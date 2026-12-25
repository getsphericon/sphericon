package commands

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/healthcheck"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
)

// healthcheckCommand is `sphericon healthcheck`: the image's HEALTHCHECK. It exits non-zero
// unless the server on this host answers its /healthz with 200.
func healthcheckCommand() *cli.Command {
	return &cli.Command{
		Name:  "healthcheck",
		Usage: "exit 0 when the server on this host answers /healthz, 1 otherwise",
		Action: func(ctx context.Context, _ *cli.Command) error {
			listener, err := config.PublicListener()
			if err != nil {
				return err
			}
			return healthcheck.Probe(ctx, httptelemetry.New(), listener.LocalAddr())
		},
	}
}
