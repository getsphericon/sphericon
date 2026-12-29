package app

import (
	"errors"
	"io/fs"
	"slices"
	"time"

	"github.com/samber/do/v2"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/server"
	"github.com/getsphericon/sphericon/internal/usecase/marketingarmingupgrade"
)

// Edition is what a program built from the core adds to it: it registers services of its own in the
// container and overrides EditionGrant and EditionParts, whose defaults add nothing. The core names
// no Edition; the program passes one with WithEdition.
type Edition func(do.Injector)

// WithEdition builds the App with what edition adds to the core; nil adds nothing.
func WithEdition(edition Edition) Option {
	return func(o *options) { o.edition = edition }
}

// WithEditionVariables names the variables of the environment the Edition reads, which Serve then does
// not report as read by nothing.
func WithEditionVariables(names ...string) Option {
	return func(o *options) { o.variables = names }
}

// EditionGrant is what the Edition switches on in this Instance. It is read before any module is
// built, since the ent client carries its hooks and the event bus its consumers, so its provider
// takes only the configuration and the clock.
type EditionGrant struct {
	// Licensed reports a License key in effect, even one whose every feature is newer than this build.
	Licensed bool
	// Features are the License features in effect.
	Features []instancestates.LicenseFeature
	// LapsedAt is when the License key expired (ADR 0035), zero unless it has.
	LapsedAt time.Time
	// Hooks are the ent hooks every client of the Instance carries beside the core's (ADR 0107).
	Hooks []ent.Hook
	// Consumers are the consumers of the domain events registered beside the core's (ADR 0101).
	Consumers []events.Consumer
}

// Has reports whether the feature is in effect.
func (g EditionGrant) Has(f instancestates.LicenseFeature) bool {
	return slices.Contains(g.Features, f)
}

// EditionAudit is the Audit log an Edition stores and reads (ADR 0022).
type EditionAudit interface {
	auditlog.Reader
	marketingarmingupgrade.BroadcastHistory
}

// EditionParts are the parts of the program the Edition fills, built over the core's modules. A nil
// one is a part the Instance does without.
type EditionParts struct {
	Audit EditionAudit
	// EventSets answers the Event tests of a Condition (ADR 0347); nil leaves them to Postgres.
	EventSets condition.EventSets
	// StaffSections are served behind the core's part of the Staff console's API (ADR 0063).
	StaffSections server.StaffSections
	// Service is served on the internal listener (ADR 0026).
	Service server.ServiceSurface
	// Jobs are worked beside the core's (ADR 0111).
	Jobs []jobextension.Registration
	// Frontend is the built SPA with the Edition's own screens, served in place of the one the core
	// embeds; nil leaves that.
	Frontend fs.FS
}

// editionPackage provides the Edition of the core alone, which adds nothing.
var editionPackage = do.Package(
	do.Lazy(func(i do.Injector) (EditionGrant, error) { return coreGrant(do.MustInvoke[*config.Config](i)) }),
	do.Lazy(func(do.Injector) (EditionParts, error) { return EditionParts{}, nil }),
)

// coreGrant is what the core alone switches on: nothing, except in a developer's own build in the saas
// Mode, which has the `staff` feature that Mode needs, so that the dev stack runs it (ADR 0060).
func coreGrant(cfg *config.Config) (EditionGrant, error) {
	if cfg.Mode.SaaS() && cfg.IsDevBuild() {
		return EditionGrant{Features: []instancestates.LicenseFeature{instancestates.LicenseStaff}}, nil
	}
	return EditionGrant{}, RequireStaffForSaaS(cfg.Mode, false)
}

// RequireStaffForSaaS refuses a saas Instance without the `staff` feature (ADR 0060): the Mode
// unlocks nothing, so without the feature the Instance would run with no Staff surface at all. The
// provider of each EditionGrant asks it.
func RequireStaffForSaaS(mode config.Mode, staff bool) error {
	if mode.SaaS() && !staff {
		return errors.New("SPHERICON_MODE=saas needs an Edition that grants the `staff` feature")
	}
	return nil
}

// EditionService is a service the program's Edition registered in the container of a, for the
// Edition's wiring to hand its own commands; easement lets nothing else ask for one.
func EditionService[T any](a *App) (T, error) { return do.Invoke[T](a.injector) }
