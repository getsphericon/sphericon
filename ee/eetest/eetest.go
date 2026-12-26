// Package eetest is the test harness of the Enterprise Edition: the core's (internal/testhelper)
// over an Instance built with the Edition, and the clients of the surfaces only it serves.
//
// Governed by ee/LICENSE.
package eetest

import (
	"crypto/ed25519"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee"
	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	eejobs "github.com/getsphericon/sphericon/ee/jobs"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ee/usecase/auditlogretention"
	"github.com/getsphericon/sphericon/ee/wiring"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Setup is testhelper.Setup with the Enterprise Edition, licensed for every feature.
func Setup(t *testing.T, opts ...testhelper.Option) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, append([]testhelper.Option{WithEdition()}, opts...)...)
}

// WithEdition builds the Instance with the Enterprise Edition, licensed for every feature, for a
// builder of the core's harness other than Setup.
func WithEdition() testhelper.Option {
	return withLicense(func(time.Time) (*licensekey.License, error) { return testLicense() })
}

// WithoutLicense builds the Instance with the Edition and no License key, which leaves the core.
func WithoutLicense() testhelper.Option {
	return withLicense(func(now time.Time) (*licensekey.License, error) {
		return licensekey.Parse("", licensekey.ProductionKey, now)
	})
}

// WithLicenseKey builds the Instance as the Edition's wiring does for SPHERICON_LICENSE_KEY: the
// key is loaded through licensekey.Load against pub, so a lapsed key boots as the core and a forged
// one fails the test's setup (ADR 0035).
func WithLicenseKey(pub ed25519.PublicKey, key string) testhelper.Option {
	return withLicense(func(now time.Time) (*licensekey.License, error) {
		return licensekey.Load(key, pub, now, slog.Default())
	})
}

// withLicense is the Edition with the License load gives at the Instance's time.
func withLicense(load func(now time.Time) (*licensekey.License, error)) testhelper.Option {
	return testhelper.WithEdition(func(injector do.Injector) {
		wiring.Edition(injector)
		do.Override(injector, func(i do.Injector) (*licensekey.License, error) { return load(do.MustInvoke[app.Clock](i)()) })
	}, workers)
}

// WithSettings changes the Edition's settings, read from the process environment as a server does. A
// Setup takes one, WithStaffVolumeFloor included: the last replaces the others.
func WithSettings(change func(*wiring.Settings)) testhelper.Option {
	return testhelper.WithEditionOverride(func(injector do.Injector) {
		do.Override(injector, func(do.Injector) (*wiring.Settings, error) {
			settings, err := wiring.LoadSettings()
			if err != nil {
				return nil, err
			}
			change(settings)
			return settings, nil
		})
	})
}

// WithStaffVolumeFloor sets the fewest sends in the Staff console's window for a rate to be defined, so a
// test crosses the floor with a handful of fixture Events.
func WithStaffVolumeFloor(n int) testhelper.Option {
	return WithSettings(func(s *wiring.Settings) { s.Abuse.VolumeFloor = n })
}

// workers are the workers of the Edition's jobs: the consumer of the Audit log, and the ticks over
// every Workspace with the job each fans out into (ADR 0144).
func workers(i do.Injector, w testhelper.Workers) {
	edition := do.MustInvoke[*ee.Edition](i)
	retention := do.MustInvoke[*auditlogretention.UseCase](i)
	detector := do.MustInvoke[*abusedetector.Detector](i)
	testhelper.AddWorker(w, eejobs.NewEntryEventWorker(edition.Audit))
	testhelper.AddWorker(w, eejobs.NewRetentionPruneWorker(retention))
	testhelper.AddWorker(w, eejobs.NewWorkspaceRetentionPruneWorker(retention))
	testhelper.AddWorker(w, eejobs.NewUsageRefreshWorker(edition.Usage))
	testhelper.AddWorker(w, eejobs.NewWorkspaceUsageRefreshWorker(edition.Usage))
	testhelper.AddWorker(w, eejobs.NewAbuseDetectionWorker(detector))
	testhelper.AddWorker(w, eejobs.NewWorkspaceAbuseDetectionWorker(detector))
}

// EditionJobs are the jobs of the Edition's consumers of the domain events, the Audit log's, for
// PerformEnqueuedJobs.
var EditionJobs = []river.JobArgs{eejobs.EntryEventArgs{}}

// License mints a License with exactly features (none: the core's), signed by a throwaway key pair
// and verified through the same Parse the wiring uses. A test of a module that reads the License
// hands it the one its case needs.
func License(tb testing.TB, features ...licensekey.Feature) *licensekey.License {
	tb.Helper()
	lic, err := mintLicense(features...)
	require.NoError(tb, err, "mint test license")
	return lic
}

// testLicense is the License of Setup's Instance, minted once per process: every feature.
var testLicense = sync.OnceValues(func() (*licensekey.License, error) {
	return mintLicense(licensekey.All()...)
})

func mintLicense(features ...licensekey.Feature) (*licensekey.License, error) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, err
	}
	key, err := licensekey.Issue(priv, nil, features...)
	if err != nil {
		return nil, err
	}
	return licensekey.Parse(key, pub, time.Now())
}
