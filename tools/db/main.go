// Command db runs the development database tasks of internal/infra/devdb: it creates and drops this
// checkout's database, starts a test run on the test database, and writes the next goose migration
// from the ent schema.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/devdb"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// flagName is the name of the `generate` argument, declared and looked up by this constant so a
// misspelt lookup fails to compile instead of reading a zero value.
const flagName = "name"

func main() {
	if err := newRoot().Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

func newRoot() *cli.Command {
	return &cli.Command{
		Name:  "db",
		Usage: "database tasks of the dev workflow",
		Action: func(_ context.Context, cmd *cli.Command) error {
			if cmd.Args().Present() {
				return fmt.Errorf("unknown command %q (see `db --help`)", cmd.Args().First())
			}
			return errors.New("a command is required (see `db --help`)")
		},
		Commands: []*cli.Command{
			{
				Name:  "create",
				Usage: "create this checkout's database",
				Action: func(ctx context.Context, _ *cli.Command) error {
					return onDatabase(ctx, devdb.Create)
				},
			},
			{
				Name:  "drop",
				Usage: "drop this checkout's database",
				Action: func(ctx context.Context, _ *cli.Command) error {
					return onDatabase(ctx, devdb.Drop)
				},
			},
			{
				Name:  "mark-test-run",
				Usage: "start a test run on this checkout's test database: its fixtures are dated from now, or from the last run's start when that was minutes ago",
				Action: func(ctx context.Context, _ *cli.Command) error {
					return onDatabase(ctx, markTestRun)
				},
			},
			{
				Name:      "generate",
				Usage:     "write the next migration from the ent schema",
				ArgsUsage: "<migration-name>",
				Arguments: []cli.Argument{&cli.StringArg{Name: flagName, Required: true}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return devdb.GenerateMigration(ctx, "migrations", os.Getenv("SPHERICON_DIFF_DATABASE_URL"), cmd.StringArg(flagName))
				},
			},
		},
	}
}

// onDatabase runs task on the database SPHERICON_DATABASE_URL of this environment points at and logs what
// it did.
func onDatabase(ctx context.Context, task func(ctx context.Context, dsn string) (string, error)) error {
	cfg, err := config.Load(config.Env())
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	done, err := task(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	log.Print(done)
	return nil
}

// runReuse is how long the runs that follow one keep its fixtures: a repeated run of a few tests then
// starts at once, and not after the seconds the template takes to build. The fixtures date rows by the
// hour and more, so rows this old mean what they say.
const runReuse = 15 * time.Minute

// markTestRun writes the start of a test run on the test database at dsn (fixtures.MarkRun): every
// test process of the run dates the fixtures from it, so they are loaded once per run.
func markTestRun(ctx context.Context, dsn string) (string, error) {
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return "", err
	}
	defer cleanup.Close(sqlDB, "test database")
	loader, err := ownDigest()
	if err != nil {
		return "", err
	}
	at, err := fixtures.MarkRun(ctx, sqlDB, loader, runReuse)
	if err != nil {
		return "", err
	}
	return "the test run's fixtures are dated from " + at.UTC().Format(time.RFC3339), nil
}

// ownDigest is the SHA-256 of this program, which the fixture loader and all it depends on is built
// into: a change to any of it is another digest.
func ownDigest() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	program, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer cleanup.Close(program, "own program")
	sum := sha256.New()
	if _, err := io.Copy(sum, program); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}
