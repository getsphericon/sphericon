package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := commandline.ExitCode(newRoot(config.Env()).Run(ctx, os.Args), os.Stderr)
	stop()
	os.Exit(code)
}

// genkeyCommand prints a fresh SPHERICON_ENCRYPTION_KEY, so a binary or image install
// can bootstrap without the Go toolchain. Its stdout is the key and nothing else: scripts
// capture it.
func genkeyCommand() *cli.Command {
	return &cli.Command{
		Name:  "genkey",
		Usage: "print a fresh SPHERICON_ENCRYPTION_KEY",
		Action: func(_ context.Context, cmd *cli.Command) error {
			key, err := secrets.GenerateKeysetBase64()
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(out(cmd), key)
			return nil
		},
	}
}

// serve runs the server until it is interrupted or stops by itself.
func serve(env string) cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		if cmd.Args().Present() {
			return fmt.Errorf("unknown command %q (see `sphericon --help`)", cmd.Args().First())
		}
		return app.Serve(ctx, env)
	}
}
