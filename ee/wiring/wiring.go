// Package wiring plugs the Enterprise Edition into the core's container (app.Edition): it loads the
// License key, builds the Edition over the core's modules and hands its parts to the seams the core
// names. Only the Edition's command line (ee/commandline) and its test harness (ee/eetest) import it.
//
// Governed by ee/LICENSE.
package wiring

import (
	"fmt"
	"log/slog"

	"github.com/samber/do/v2"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee"
	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ee/domain/insights/analyticsclient"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	eejobs "github.com/getsphericon/sphericon/ee/jobs"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ee/usecase/auditlogretention"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Edition is the Enterprise Edition for app.WithEdition.
func Edition(injector do.Injector) {
	services(injector)
	do.Override(injector, grant)
	do.Override(injector, parts)
}

// services are the License, the Edition it switches on (ADR 0014) and the Edition's operations
// that its jobs and commands run, each of which does nothing or refuses unlicensed.
var services = do.Package(
	do.Lazy(func(do.Injector) (*Settings, error) { return LoadSettings() }),
	// The runtime license key (ADR 0014). An empty or expired key is the plain core
	// (ADR 0035); a malformed or forged one fails boot.
	do.Lazy(func(i do.Injector) (*licensekey.License, error) {
		cfg := do.MustInvoke[*config.Config](i)
		settings, err := do.Invoke[*Settings](i)
		if err != nil {
			return nil, err
		}
		lic, err := licensekey.Load(settings.LicenseKey, licensekey.VerifyingKey(cfg.IsDevBuild()), do.MustInvoke[app.Clock](i)(), slog.Default())
		if err != nil {
			return nil, err
		}
		if err := app.RequireStaffForSaaS(cfg.Mode, lic.Has(licensekey.FeatureStaff)); err != nil {
			return nil, fmt.Errorf("%w: set SPHERICON_LICENSE_KEY to a license key that has it", err)
		}
		return lic, nil
	}),
	do.Lazy(func(i do.Injector) (*ee.Edition, error) {
		settings := do.MustInvoke[*Settings](i)
		return ee.New(ee.Deps{
			Client:         do.MustInvoke[*ent.Client](i),
			Unscoped:       do.MustInvoke[*ent.Unscoped](i),
			Bus:            do.MustInvoke[*events.Bus](i),
			License:        do.MustInvoke[*licensekey.License](i),
			StaffSessions:  do.MustInvoke[*staffmembers.Module](i).Sessions(),
			Suspender:      do.MustInvoke[*suspension.Suspender](i),
			Workspaces:     do.MustInvoke[*workspaces.Module](i),
			Reputation:     do.MustInvoke[*reputation.Module](i),
			Memberships:    do.MustInvoke[*memberships.Module](i),
			ConsentRecords: do.MustInvoke[*consentrecords.Module](i),
			Holds:          do.MustInvoke[*holds.Holds](i),
			ProviderLimits: do.MustInvoke[*providerlimit.Module](i),
			AnalyticsStore: analyticsclient.Config{URL: settings.AnalyticsStoreURL, Token: settings.AnalyticsStoreToken, Lag: settings.AnalyticsStoreLag, Timeout: settings.AnalyticsStoreTimeout},
		}, workspaceoversight.Config{
			Abuse:    settings.Abuse,
			Clock:    do.MustInvoke[app.Clock](i),
			SendCaps: do.MustInvoke[providerlimit.SendCaps](i),
		})
	}),
	// The service endpoints' Service credentials (ADR 0026).
	do.Lazy(func(i do.Injector) (*servicecredentials.Module, error) {
		return do.MustInvoke[*ee.Edition](i).ServiceCredentials, nil
	}),
	// The abuse detector's hourly pass (ADR 0026).
	do.Lazy(func(i do.Injector) (*abusedetector.Detector, error) {
		return do.MustInvoke[*ee.Edition](i).Abuse(), nil
	}),
	// The advanced-retention prune (ADR 0014).
	do.Lazy(func(i do.Injector) (*auditlogretention.UseCase, error) {
		return auditlogretention.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*ee.Edition](i).Audit, do.MustInvoke[*licensekey.License](i), do.MustInvoke[app.Clock](i)), nil
	}),
)

// grant is what the License switches on.
func grant(i do.Injector) (app.EditionGrant, error) {
	lic, err := do.Invoke[*licensekey.License](i)
	if err != nil {
		return app.EditionGrant{}, err
	}
	lapsedAt, _ := lic.LapsedAt()
	return app.EditionGrant{
		Licensed:  lic.Active(),
		Features:  lo.Map(lic.Features(), func(f licensekey.Feature, _ int) instancestates.LicenseFeature { return featureOf(f) }),
		LapsedAt:  lapsedAt,
		Hooks:     ee.Hooks(lic, do.MustInvoke[app.Clock](i)),
		Consumers: eejobs.EventConsumers(),
	}, nil
}

// parts are the Edition's parts of the program.
func parts(i do.Injector) (app.EditionParts, error) {
	edition, err := do.Invoke[*ee.Edition](i)
	if err != nil {
		return app.EditionParts{}, err
	}
	out := app.EditionParts{
		Audit:         edition.Audit,
		EventSets:     edition.EventSets(),
		StaffSections: edition.StaffSections(),
		Jobs: eejobs.Extension(eejobs.Deps{
			Retention: do.MustInvoke[*auditlogretention.UseCase](i),
			Detector:  do.MustInvoke[*abusedetector.Detector](i),
			Audit:     edition.Audit,
			Usage:     edition.Usage,
		}),
	}
	// Keep the interface nil when the Edition has no service endpoints.
	if service := edition.Service(); service != nil {
		out.Service = service
	}
	return out, nil
}

// ServiceCredentials is the Service credentials module of an App built with this Edition, for the
// `service-credential` commands.
func ServiceCredentials(a *app.App) (*servicecredentials.Module, error) {
	return app.EditionService[*servicecredentials.Module](a)
}

// featureOf is the core's name for a License key's Feature.
func featureOf(f licensekey.Feature) instancestates.LicenseFeature {
	switch f {
	case licensekey.FeatureAudit:
		return instancestates.LicenseAudit
	case licensekey.FeatureRetention:
		return instancestates.LicenseRetention
	case licensekey.FeatureStaff:
		return instancestates.LicenseStaff
	case licensekey.FeatureAnalyticsStore:
		return instancestates.LicenseAnalyticsStore
	}
	panic("ee: unknown License feature " + string(f))
}
