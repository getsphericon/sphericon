package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/commandline"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := commandline.ExitCode(newRoot(config.Env()).Run(ctx, os.Args), os.Stderr)
	stop()
	os.Exit(code)
}
