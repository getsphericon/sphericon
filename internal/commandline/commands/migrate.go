package commands

import (
	"context"
	"errors"
	"log/slog"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	appdb "github.com/getsphericon/sphericon/internal/infra/db"
)

// migrateCommand is `sphericon migrate`: it applies the pending migrations with no time limit
// and exits (handy for an init container, release job or manual run), or with --status only
// prints what would run, or with --require only says whether a release has migrated.
func migrateCommand() *cli.Command {
	return &cli.Command{
		Name:  "migrate",
		Usage: "apply pending migrations and exit",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: flagStatus, Usage: "print the schema's state and the pending migrations; change nothing"},
			&cli.StringFlag{Name: flagRequire, Usage: "refuse unless this `RELEASE` or a newer one has migrated the database; change nothing (what compose.yaml asks before it replaces the app)"},
			&cli.BoolFlag{Name: flagJSON, Usage: "with --status, print the schema state and the table of Majors as JSON (what `upgrade` reads)"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			status, asJSON := cmd.Bool(flagStatus), cmd.Bool(flagJSON)
			if status && cmd.IsSet(flagRequire) {
				return commandline.Refuse("--require and --status exclude each other")
			}
			if asJSON && !status {
				return cli.Exit("--json needs --status (usage: migrate [--status [--json]])", 1)
			}
			url, err := config.DatabaseURL()
			if err != nil {
				return err
			}
			if cmd.IsSet(flagRequire) {
				return requireRelease(ctx, url, cmd.String(flagRequire))
			}
			if status && asJSON {
				return app.WriteSchemaBoundaries(ctx, url, Out(cmd))
			}
			if status {
				return appdb.WriteStatus(ctx, url, Out(cmd))
			}
			applied, err := appdb.ApplyMigrations(ctx, url)
			if err != nil {
				return err
			}
			slog.InfoContext(ctx, "migrations applied", "count", applied)
			return nil
		},
	}
}

// requireRelease words the refusal for the person at the terminal: Compose shows what the command
// prints when it leaves the running app alone.
func requireRelease(ctx context.Context, url, release string) error {
	err := appdb.RequireRelease(ctx, url, release)
	if refusal, ok := errors.AsType[*appdb.RefusalError](err); ok {
		return commandline.Refuse("%s", refusal.Error())
	}
	return err
}
