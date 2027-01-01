package doctor

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
)

// ErrChecksFailed is what Diagnose returns when a check failed: the report it printed already
// says what, so the caller only exits non-zero.
var ErrChecksFailed = errors.New("doctor: a check failed")

// Timeouts of a run: the whole run, the database probe and the HTTP fetch.
const (
	runTimeout   = 2 * time.Minute
	probeTimeout = 10 * time.Second
	httpTimeout  = 10 * time.Second
)

// Seams are the reaches outside the process that Diagnose makes, so a test swaps them.
type Seams struct {
	Now             func() time.Time
	ProbeSystemMail func(ctx context.Context, cfg *config.Config) error
	HTTP            *http.Client
	LookupTXT       domainname.TXTLookup
	// License is the Edition's check of the License key (Input.License); nil for the core alone.
	License func(cfg *config.Config, now time.Time) Check
	// EditionVariables are the variables of the environment the Edition reads: known, and redacted where
	// their name says they hold a secret.
	EditionVariables []string
}

// DefaultSeams are the real ones: the clock, the System sender, the network and the host's
// resolver.
func DefaultSeams() Seams {
	return Seams{
		Now:             time.Now,
		ProbeSystemMail: probeSystemMail(time.Now),
		HTTP:            httptelemetry.New(httptelemetry.WithTimeout(httpTimeout)),
		LookupTXT:       net.DefaultResolver.LookupTXT,
	}
}

// Diagnose is `sphericon doctor`: it loads the configuration of env the way the server reads it,
// runs every check and prints the report to w, as JSON when asJSON. Every byte it prints passes
// through a Redactor that holds the configured secrets. ErrChecksFailed when a check failed.
func Diagnose(ctx context.Context, env string, s Seams, w io.Writer, asJSON bool) error {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()

	cfg, loadErr := config.Load(env)
	w = Redactor(w, config.SecretValues(s.EditionVariables...))
	in := Input{
		Config:           cfg,
		ConfigErr:        loadErr,
		UnknownVariables: config.UnknownVariables(s.EditionVariables...),
		Build:            buildinfo.Current(),
		Now:              s.Now,
		ProbeSystemMail:  s.ProbeSystemMail,
		HTTP:             s.HTTP,
		LookupTXT:        s.LookupTXT,
		License:          s.License,
	}
	if cfg != nil {
		db, err := openProbe(ctx, cfg.DatabaseURL)
		if err != nil {
			in.DBErr = err
		} else {
			defer cleanup.Close(db, "database")
			in.DB, in.Ent = db, scoped.NewUnscoped(entclient.Core.New(db))
		}
	}

	report := Run(ctx, in)
	if asJSON {
		if err := report.WriteJSON(w); err != nil {
			return err
		}
	} else {
		report.WriteText(w)
	}
	if report.Failed() {
		return ErrChecksFailed
	}
	return nil
}

// openProbe opens a short-lived connection and proves it works, so an unreachable database
// is one failed check instead of an error in every query.
func openProbe(ctx context.Context, url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		cleanup.Close(db, "database")
		return nil, err
	}
	return db, nil
}

func probeSystemMail(now func() time.Time) func(ctx context.Context, cfg *config.Config) error {
	return func(ctx context.Context, cfg *config.Config) error {
		sender, err := app.NewSystemSender(ctx, cfg, now)
		if err != nil {
			return err
		}
		return errors.Join(sender.Probe(ctx), sender.Shutdown())
	}
}
