package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// servedBeforeTimeout bounds the one read before the configuration loads.
const servedBeforeTimeout = 30 * time.Second

// ErrKeysGone refuses a start without keys on a database a server has started on: a key made now
// would open none of the secrets stored there.
var ErrKeysGone = errors.New("a server has started on this database before, and its keys are gone")

// makeKeys makes the keys the environment and SPHERICON_DATA_DIR lack, before the configuration
// that needs them loads, and returns their variables (ADR 0376). It makes them for a new database
// only.
func makeKeys(ctx context.Context) ([]string, error) {
	missing, err := config.MissingKeys()
	if err != nil || len(missing) == 0 {
		return nil, err
	}
	url, err := config.DatabaseURL()
	if err != nil {
		return nil, err
	}
	served, err := servedBefore(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("look whether the database is new: %w", err)
	}
	if served {
		return nil, fmt.Errorf("%w: neither the environment nor SPHERICON_DATA_DIR has %s. Put the directory back, or set the "+
			"variables from your backup. If the encryption key is lost for good, set a new one (`sphericon genkey`) and run "+
			"`sphericon encryption-key adopt`", ErrKeysGone, strings.Join(missing, " and "))
	}
	if err := config.MakeKeys(); err != nil {
		return nil, err
	}
	return missing, nil
}

// servedBefore reports whether a server has started on the database at url, on a connection of its
// own: the application's needs the keys.
func servedBefore(ctx context.Context, url string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, servedBeforeTimeout)
	defer cancel()
	sqlDB, err := sql.Open("pgx", url)
	if err != nil {
		return false, err
	}
	defer cleanup.Close(sqlDB, "database")
	return instancestates.NewStarts(scoped.NewUnscoped(entclient.Core.New(sqlDB))).Any(ctx)
}
