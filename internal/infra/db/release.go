package db

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"

	"golang.org/x/mod/semver"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
)

// reachTimeout bounds how long RequireRelease looks for the database.
const reachTimeout = 5 * time.Second

// RequireRelease is `sphericon migrate --require`: it refuses (with a *RefusalError) while neither
// release nor a newer one has migrated the database, and changes nothing. compose.yaml asks it in the
// running container before `docker compose up` replaces that container (ADR 0413).
//
// It passes when there is nothing to compare: a release that is not one (an image tag such as
// "latest"), or a database that does not answer, since Compose may have stopped it for the same
// Upgrade and a refusal would then leave both down.
func RequireRelease(ctx context.Context, url, release string) error {
	if !buildinfo.IsRelease(release) {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, guardTimeout)
	defer cancel()
	_, err := withDB(url, func(sqlDB *sql.DB) (struct{}, error) { return struct{}{}, requireRelease(ctx, sqlDB, release) })
	return err
}

func requireRelease(ctx context.Context, sqlDB *sql.DB, release string) error {
	reach, cancel := context.WithTimeout(ctx, reachTimeout)
	defer cancel()
	if err := sqlDB.PingContext(reach); err != nil {
		slog.WarnContext(ctx, "the database does not answer, so whether it is migrated is not known", "err", err)
		return nil
	}
	by, err := migratedBy(ctx, stateClient(sqlDB))
	if err != nil {
		return err
	}
	if semver.Compare(by, buildinfo.Semver(release)) >= 0 {
		return nil
	}
	return &RefusalError{message: fmt.Sprintf(
		"sphericon %s has not migrated the database yet, so the running app stays. "+
			"Upgrade with `docker compose run --rm migrate && docker compose up -d`, or put the previous compose.yaml back. Upgrade guide: %s",
		buildinfo.Bare(release), docslinks.Upgrading)}
}

// recordRelease notes that the migrations of version have run to their end. The newest release stays:
// an older one that runs again after it, as the previous compose.yaml does, takes nothing back. A build
// that is not a release leaves the row as it is.
func recordRelease(ctx context.Context, sqlDB *sql.DB, version string) error {
	if !buildinfo.IsRelease(version) {
		return nil
	}
	client := stateClient(sqlDB)
	by, err := migratedBy(ctx, client)
	if err != nil {
		return err
	}
	if semver.Compare(by, buildinfo.Semver(version)) >= 0 {
		return nil
	}
	if err := client.SchemaState.UpdateOneID(stateRow).SetMigratedBy(buildinfo.Semver(version)).Exec(ctx); err != nil {
		return fmt.Errorf("record the release that migrated: %w", err)
	}
	return nil
}

// migratedBy is the newest release that has migrated the database, empty when none has: semver takes
// that for older than any release.
func migratedBy(ctx context.Context, client *ent.Client) (string, error) {
	row, err := client.SchemaState.Get(ctx, stateRow)
	if err != nil {
		return "", fmt.Errorf("read the release that migrated: %w", err)
	}
	if row.MigratedBy == nil {
		return "", nil
	}
	return *row.MigratedBy, nil
}

func stateClient(sqlDB *sql.DB) *ent.Client {
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, sqlDB)))
}
