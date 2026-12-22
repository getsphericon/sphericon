// Package ee assembles the Enterprise Edition (ADR 0014): everything under ee/ that
// the single binary plugs into core, gated by the runtime license key. The composition
// root (and the test harness) build one Edition and hand its parts to core seams, so
// there is exactly one place that decides what a license switches on.
//
// Governed by ee/LICENSE.
package ee

import (
	"errors"
	"net/http"
	"time"

	entgo "entgo.io/ent"

	"github.com/getsphericon/sphericon/ee/api/service"
	staffhandlers "github.com/getsphericon/sphericon/ee/api/staff"
	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ee/domain/insights/analyticsclient"
	"github.com/getsphericon/sphericon/ee/domain/insights/auditentries"
	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
)

// Edition is the Enterprise surface of one running instance.
type Edition struct {
	lic    *licensekey.License
	client *ent.Client

	// Audit is the Audit log: its consumer, which the Enterprise jobs run, and its read side
	// (auditlog.Reader), which auditlog.Log serves the surfaces over; unlicensed, it reports so and
	// the Log refuses as unlicensed (402).
	Audit *auditentries.Log
	// Usage is the Usage of every Workspace (ADR 0009), which the Enterprise jobs refresh and the
	// Staff module reads; unlicensed, the refresh does nothing.
	Usage *usages.Module
	// Staff is the module of the console's Enterprise sections and of the service endpoints
	// (ADR 0026); every call refuses without the `staff` license.
	Staff *workspaceoversight.Module
	// ServiceCredentials issues and checks the Service credentials of the service endpoints
	// (ADR 0026); every call refuses without the `staff` license.
	ServiceCredentials *servicecredentials.Module

	eventSets condition.EventSets

	staffSessions *staffmembers.Sessions
	bus           *events.Bus
	suspend       *suspension.Suspender
	workspaces    *workspaces.Module
	holds         *holds.Holds
	now           func() time.Time
}

// Deps are the core services the Edition is built over, each the one the composition root
// built for the rest of the instance.
type Deps struct {
	// Client is the raw ent client, for the entities of no Workspace and a bus transaction.
	Client *ent.Client
	// Unscoped reaches the Workspace-owned entities across Workspaces (the Audit log's consumer).
	Unscoped *ent.Unscoped
	// Bus is the domain-event bus every write of the Edition goes through. It is built
	// before the Edition, over clients that carry the Edition's ent hooks (Hooks).
	Bus *events.Bus
	// License is the runtime license key; nil is the plain core.
	License *licensekey.License
	// StaffSessions are the core Staff member's sessions, nil while its sign-in is off.
	StaffSessions *staffmembers.Sessions
	// Suspender suspends a Workspace (ADR 0007).
	Suspender *suspension.Suspender
	// Workspaces reads a Workspace by its id and writes the abuse detector's markers on its
	// standing (ADR 0168).
	Workspaces *workspaces.Module
	// Reputation computes a Workspace's rates, which the console shows and the abuse detector
	// judges.
	Reputation *reputation.Module
	// Memberships names the Owners of the Workspaces of the service feed.
	Memberships *memberships.Module
	// ConsentRecords is the Users' consent to the operator's mailings in the service feed.
	ConsentRecords *consentrecords.Module
	// ProviderLimits reads a Workspace's 24-hour sends, which the console shows against its Send
	// cap.
	ProviderLimits *providerlimit.Module
	// AnalyticsStore is how the app reaches the Analytics store (ADR 0347); no URL is none.
	AnalyticsStore analyticsclient.Config
}

// New builds the Edition over deps. The Enterprise sections of the Staff console take the core
// Staff member's sessions, so the `staff` feature refuses to start without them.
func New(deps Deps, staffCfg workspaceoversight.Config) (*Edition, error) {
	lic, staffSessions, now := deps.License, deps.StaffSessions, staffCfg.Clock
	if now == nil {
		return nil, errors.New("ee: workspaceoversight.Config.Clock is required: the Edition reads the Instance clock")
	}
	auditLog := auditentries.NewLog(deps.Unscoped, lic, deps.Bus)
	usage := usages.New(deps.Client, lic, now)
	e := &Edition{
		lic:        lic,
		client:     deps.Client,
		bus:        deps.Bus,
		suspend:    deps.Suspender,
		workspaces: deps.Workspaces,
		now:        now,
		Audit:      auditLog,
		Usage:      usage,

		ServiceCredentials: servicecredentials.New(deps.Client, lic, now),
	}
	e.eventSets = condition.CoreSets
	if lic.Has(licensekey.FeatureAnalyticsStore) && deps.AnalyticsStore.URL != "" {
		e.eventSets = analyticsclient.New(deps.AnalyticsStore, now, httptelemetry.New())
	}
	// One Holds for the send path and the console's Enterprise sections: Staff holds count under
	// the `staff` license, which the console checks before every call.
	e.holds = holds.New(deps.Unscoped, e.HoldsHonoured, staffCfg.HoldMaxExpiry, now)
	e.Staff = workspaceoversight.New(deps.Client, deps.Unscoped, deps.Bus, lic, workspaceoversight.OversightServices{
		AuditLog:       auditLog,
		Usage:          usage,
		Suspender:      deps.Suspender,
		Workspaces:     deps.Workspaces,
		Reputation:     deps.Reputation,
		Memberships:    deps.Memberships,
		ConsentRecords: deps.ConsentRecords,
		Holds:          e.holds,
		ProviderLimits: deps.ProviderLimits,
	}, staffCfg)
	if lic.Has(licensekey.FeatureStaff) {
		if staffSessions == nil {
			return nil, errors.New("SPHERICON_STAFF_JWT_SECRET is required with the staff license: the console's Enterprise sections need the Staff member's sign-in")
		}
		e.staffSessions = staffSessions
	}
	return e, nil
}

// Hooks are the Edition's ent hooks for a license and a clock, which internal/app/entclient
// installs with the core's (entclient.WithEdition). The one hook keeps the contacts peak of Usage
// as Contacts change (ADR 0009), and refuses such a change outside a transaction. It is a no-op
// without the `staff` license.
func Hooks(lic *licensekey.License, now func() time.Time) []entgo.Hook {
	return []entgo.Hook{usages.Hook(lic, now)}
}

// StaffSections is the Enterprise part of the /staff API (ADR 0026, ADR 0063) for the
// composition root to mount behind the core one, or nil without the `staff` license, in
// which case its routes answer 404.
func (e *Edition) StaffSections() interface {
	Server(opts ...staffeeapi.ServerOption) (http.Handler, error)
} {
	if e.staffSessions == nil {
		return nil
	}
	return staffhandlers.NewSurface(e.Staff, e.staffSessions)
}

// Service is the service endpoints of the Staff surface (ADR 0026) for the
// composition root to mount on the internal listener, or nil without the `staff`
// license, in which case no listener is bound and nothing is served.
func (e *Edition) Service() *service.ServiceSurface {
	if e.staffSessions == nil {
		return nil
	}
	return service.NewServiceSurface(e.Staff, e.ServiceCredentials)
}

// Holds is the read side of a Workspace's freezes on the send chokepoint (ADR 0009, 0015).
// It honours Staff holds only with the `staff` license, so an unlicensed instance never
// freezes on a row it could not have written; deletion and suspension always count.
func (e *Edition) Holds() *holds.Holds { return e.holds }

// HoldsHonoured reports whether Staff holds are honoured at all (the `staff`
// license): the send path and every read of a hold shown to a Workspace
// agree on it.
func (e *Edition) HoldsHonoured() bool { return e.lic.Has(licensekey.FeatureStaff) }

// EventSets is the Condition compiler's Event set port (ADR 0347): the Analytics store's client when
// `analytics_store` is licensed and the store's address is configured, else the core's, which answers
// none and leaves every read on Postgres. Whether the store answers a given call is the client's to
// decide, falling back to Postgres with its reason logged.
func (e *Edition) EventSets() condition.EventSets { return e.eventSets }

// StaffLicensed reports whether the `staff` license is held: what the Sign-up survey needs,
// since only the Staff console reads its answers.
func (e *Edition) StaffLicensed() bool { return e.lic.Has(licensekey.FeatureStaff) }

// LicenseLapsedAt is when the license key expired, false unless it has lapsed (ADR 0035).
func (e *Edition) LicenseLapsedAt() (time.Time, bool) { return e.lic.LapsedAt() }

// Abuse is the abuse detector (ADR 0026): the pass the hourly job runs, and the read of
// a Workspace's standing. It suspends through the core Suspender and tells owners through
// the system (platform) sender. Unlicensed it does nothing.
func (e *Edition) Abuse() *abusedetector.Detector {
	return abusedetector.NewDetector(e.client, e.Staff.Watch(), e.suspend, e.workspaces)
}

// Webhooks gates the webhook dispatcher by license: `audit.entry` is forwarded to
// Webhook endpoints only when the Audit feature is licensed.
func (e *Edition) Webhooks(next events.WebhookDispatcher) events.WebhookDispatcher {
	return auditentries.Forwarder(next, e.lic)
}
