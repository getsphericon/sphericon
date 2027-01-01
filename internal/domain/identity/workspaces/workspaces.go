// Package workspaces owns the Workspace (ADR 0043, ADR 0102): the tenant every other row belongs
// to, its settings, whether it is live, its deletion and the
// deletion window with the erase date. It sits at the bottom of identity, so every module can read
// a Workspace's settings and its window.
//
// The Workspace is the tenant root, not a tenant-owned entity, so the scoped client has no
// wrapper for it: the module edits its settings through the scope's own tenant edit
// (Scoped.EditWorkspaceAt, audited as any entity), writes its lifecycle, and its standing beside it
// (ADR 0168), with the raw client, always the row of the Workspace a scope names, and resolves a
// Workspace id for the command line.
package workspaces

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/workspacebounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
)

// Module reads and writes the Workspace row over the raw client.
type Module struct {
	client *ent.Client
	bus    *events.Bus
	now    func() time.Time
}

// New builds the module over the ent client; the bus opens the transactions that write a
// setting with its Audit entry, and now is the Instance clock a deletion is dated by.
func New(client *ent.Client, bus *events.Bus, now func() time.Time) *Module {
	return &Module{client: client, bus: bus, now: now}
}

// deletionWindow is how long a deleted Workspace stays restorable before its data is erased
// (ADR 0043). A constant, not configuration: other packages read it as the erase date (EraseDate)
// and the Workspaces inside and past it (InsideDeletionWindow, PastDeletionWindow).
const deletionWindow = 30 * 24 * time.Hour

// EraseDate is when the data of a Workspace deleted at discardedAt is erased.
func EraseDate(discardedAt time.Time) time.Time { return discardedAt.Add(deletionWindow) }

// ErrNotFound is the refusal of a Workspace that does not exist, is not live, or that
// the User is not a member of. The cases are one refusal, so the answer does not tell a caller
// which Workspace ids exist. Every surface answers it alike (review rule 15).
var ErrNotFound = errors.New("workspaces: workspace not found")

// OldestLiveID is the key of the oldest live Workspace, the one the bootstrap token mints the
// Instance's first token into (apitokens.Bootstrap): no caller token exists yet to say which
// Workspace is meant. It reads on client, the transaction that mints.
func (m *Module) OldestLiveID(ctx context.Context, client *ent.Client) (int64, error) {
	return client.Workspace.Query().Where(Live()).Order(ent.Asc(workspace.FieldID)).FirstID(ctx)
}

// LinkScope is the scoped client of the Workspace a sealed unsubscribe or confirmation link
// names: the Workspace comes from the token (no membership or API token stands behind it), so its writes
// are the ingest actor's, never audited.
func (m *Module) LinkScope(workspaceID int64) *scoped.Scoped {
	return events.Ingest(scoped.New(m.client, workspaceID))
}

// ErrInvalidCollectKey is the refusal of a collect key that is empty, unknown, of a Workspace that
// is not live, or presented on another Workspace's Tracking host: an unauthenticated request.
var ErrInvalidCollectKey = validation.Unauthorized("workspaces: invalid collect key", i18n.ErrorsTokenInvalid)

// CollectKeyScope is what a collect key opens: the Workspace it belongs to, the scope confined to
// it, and the Workspace's tracker consent setting and sites, which the public On-site form config reports.
type CollectKeyScope struct {
	WorkspaceID           int64
	Scoped                *scoped.Scoped
	RequireTrackerConsent bool
	// Sites are the hostnames of the Workspace's own sites, which a Visitor is handed over between (ADR 0431).
	Sites []string
}

// ResolveCollectKey accepts the presented collect key (ADR 0017): it must be the key of a live
// Workspace and, on a Workspace's own Tracking host (host, ADR 0038, ADR 0059; 0 on the Instance's
// own host), that Workspace's own, so the host is no ingestion path for another key. Any other key
// is ErrInvalidCollectKey; a failure to read it is returned as it is, never as that refusal, so a
// database outage is no answer about the key.
func (m *Module) ResolveCollectKey(ctx context.Context, key string, host int64) (CollectKeyScope, error) {
	if key == "" {
		return CollectKeyScope{}, ErrInvalidCollectKey
	}
	ws, err := m.client.Workspace.Query().Where(workspace.CollectKey(key), Live()).
		Select(workspace.FieldRequireTrackerConsent, workspace.FieldLinkIdentityHosts).Only(ctx)
	if ent.IsNotFound(err) {
		return CollectKeyScope{}, ErrInvalidCollectKey
	}
	if err != nil {
		return CollectKeyScope{}, err
	}
	if host != 0 && host != ws.ID {
		return CollectKeyScope{}, ErrInvalidCollectKey
	}
	return CollectKeyScope{
		WorkspaceID: ws.ID, Scoped: scoped.New(m.client, ws.ID),
		RequireTrackerConsent: ws.RequireTrackerConsent, Sites: ws.LinkIdentityHosts,
	}, nil
}

// HasPostalAddress checks presence alone, so updated format data never disarms a Workspace.
func HasPostalAddress(ws *ent.Workspace) bool {
	return lo.FromPtr(ws.PostalCountry) != "" && lo.FromPtr(ws.PostalLine1) != ""
}

// PostalAddress reads the stored address, or nil for a Workspace with none.
func PostalAddress(ws *ent.Workspace) *postaladdress.Address {
	if !HasPostalAddress(ws) {
		return nil
	}
	return &postaladdress.Address{
		Country:     lo.FromPtr(ws.PostalCountry),
		Line1:       lo.FromPtr(ws.PostalLine1),
		Line2:       lo.FromPtr(ws.PostalLine2),
		Line3:       lo.FromPtr(ws.PostalLine3),
		Sublocality: lo.FromPtr(ws.PostalSublocality),
		Locality:    lo.FromPtr(ws.PostalLocality),
		Region:      lo.FromPtr(ws.PostalRegion),
		PostalCode:  lo.FromPtr(ws.PostalPostalCode),
	}
}

// SetAuditRetention sets (or, with nil, clears) the number of days the Audit log is
// kept (the EE advanced-retention window, ADR 0014). A number of days outside the contract's
// bounds (workspacebounds.RetentionDays) is refused. It is an edit made on revision, as every edit of its settings is (ADR 0119).
func (m *Module) SetAuditRetention(ctx context.Context, s *scoped.Scoped, revision *int64, days *int) (*ent.Workspace, error) {
	if days != nil {
		if err := validation.Range(fieldname.RetentionDays, *days, workspacebounds.RetentionDaysMin, workspacebounds.RetentionDaysMax); err != nil {
			return nil, err
		}
	}
	upd := edit(s, revision)
	if days == nil {
		upd.ClearRetentionDays()
	} else {
		upd.SetRetentionDays(*days)
	}
	return upd.Save(ctx)
}

// SetTimezone sets the Workspace time zone (ADR 0057). A name the zone database does not know is
// refused with ErrUnknownZone. It is an edit made on revision, as
// every edit of its settings is (ADR 0119).
func (m *Module) SetTimezone(ctx context.Context, s *scoped.Scoped, revision *int64, name string) (*ent.Workspace, error) {
	if err := CheckZone(name); err != nil {
		return nil, err
	}
	return edit(s, revision).SetTimezone(name).Save(ctx)
}

// SetEngagementTrackingDefault sets the Workspace's Engagement tracking default (ADR 0120): whether a
// Destination with no Engagement tracking consent recorded is tracked. A value outside the two is
// refused with ErrEngagementTrackingDefault. It is an edit made on revision, as every edit of its
// settings is (ADR 0119); setting the value it has writes nothing.
func (m *Module) SetEngagementTrackingDefault(ctx context.Context, s *scoped.Scoped, revision *int64, d trackingdecision.Decision) (*ent.Workspace, error) {
	if workspace.EngagementTrackingDefaultValidator(d) != nil {
		return nil, ErrEngagementTrackingDefault
	}
	return edit(s, revision).SetEngagementTrackingDefault(d).Save(ctx)
}

// SetTrackerConsent sets whether the browser tracker requires an explicit grant (ADR 0296).
func (m *Module) SetTrackerConsent(ctx context.Context, s *scoped.Scoped, revision *int64, required bool) (*ent.Workspace, error) {
	return edit(s, revision).SetRequireTrackerConsent(required).Save(ctx)
}

// SetLinkIdentityInput is the Workspace's Link identity token settings (ADR 0160): the switch and
// the hostnames of its own sites, which replace the ones stored.
type SetLinkIdentityInput struct {
	Enabled bool
	Hosts   []string
}

// SetLinkIdentity sets the Workspace's Link identity token settings (ADR 0160). Each host is
// normalized as a Sending domain is (domainname.Normalize) and kept once, in the order given; a host
// that is not a domain name is refused with ErrLinkIdentityHost, and the switch on with no host with
// ErrLinkIdentityHostRequired. It is an edit made on revision, as every edit of its settings is (ADR
// 0119).
func (m *Module) SetLinkIdentity(ctx context.Context, s *scoped.Scoped, revision *int64, in SetLinkIdentityInput) (*ent.Workspace, error) {
	hosts, err := hostnames(in.Hosts, hostList{Field: fieldname.LinkIdentityHosts, Max: workspacebounds.LinkIdentityHostsMaxItems, Refusal: ErrLinkIdentityHost})
	if err != nil {
		return nil, err
	}
	if in.Enabled && len(hosts) == 0 {
		return nil, ErrLinkIdentityHostRequired
	}
	return edit(s, revision).SetLinkIdentityEnabled(in.Enabled).SetLinkIdentityHosts(hosts).Save(ctx)
}

// SetExcludedReferrers sets the hosts of payment and sign-in pages, and of other sites of the Workspace,
// that are never a Source of a Contact (ADR 0425), beside the built-in ones. Each is normalized as a Sending domain is
// (domainname.Normalize) and kept once, in the order given; one that is not a domain name is refused
// with ErrExcludedReferrer. It is an edit made on revision, as every edit of its settings is (ADR 0119).
func (m *Module) SetExcludedReferrers(ctx context.Context, s *scoped.Scoped, revision *int64, raw []string) (*ent.Workspace, error) {
	hosts, err := hostnames(raw, hostList{Field: fieldname.ExcludedReferrers, Max: workspacebounds.ExcludedReferrersMaxItems, Refusal: ErrExcludedReferrer})
	if err != nil {
		return nil, err
	}
	return edit(s, revision).SetExcludedReferrers(hosts).Save(ctx)
}

// hostList is a setting that lists hostnames: its field, the most it holds and the refusal of a host
// that is not a domain name.
type hostList struct {
	Field   string
	Max     int
	Refusal *validation.RefusalError
}

// hostnames is raw normalized, each host once, or the refusal of the list or of a host.
func hostnames(raw []string, list hostList) ([]string, error) {
	if err := validation.Items(list.Field, len(raw), 0, list.Max); err != nil {
		return nil, err
	}
	hosts := make([]string, 0, len(raw))
	for _, r := range raw {
		if err := validation.Length(list.Field, r, workspacebounds.HostnameMinLength, workspacebounds.HostnameMaxLength); err != nil {
			return nil, err
		}
		host, ok := domainname.Normalize(r)
		if !ok {
			return nil, list.Refusal.Args(map[string]any{"Host": r})
		}
		if !slices.Contains(hosts, host) {
			hosts = append(hosts, host)
		}
	}
	return hosts, nil
}

var (
	// ErrLinkIdentityHost refuses a Link identity host that is not a domain name.
	ErrLinkIdentityHost = validation.RefuseField(fieldname.LinkIdentityHosts, "workspaces: a link identity host is not a domain name", i18n.ErrorsLinkIdentityHostInvalid)
	// ErrExcludedReferrer refuses an excluded referrer that is not a domain name.
	ErrExcludedReferrer = validation.RefuseField(fieldname.ExcludedReferrers, "workspaces: an excluded referrer is not a domain name", i18n.ErrorsExcludedReferrerInvalid)
	// ErrLinkIdentityHostRequired refuses Link identity tokens turned on with no site listed.
	ErrLinkIdentityHostRequired = validation.RefuseField(fieldname.LinkIdentityHosts, "workspaces: link identity tokens need a host", i18n.ErrorsLinkIdentityHostRequired)
)

// ErrEngagementTrackingDefault refuses an Engagement tracking default other than track and dont_track.
var ErrEngagementTrackingDefault = validation.RefuseField(fieldname.EngagementTrackingDefault,
	"workspaces: unknown engagement tracking default", i18n.ErrorsEngagementTrackingDefaultUnknown)

// ErrVisitorRetention refuses a period to keep a Visitor nobody identified that is none of the contract's.
var ErrVisitorRetention = validation.RefuseField(fieldname.VisitorRetention,
	"workspaces: unknown visitor retention", i18n.ErrorsVisitorRetentionUnknown)

// ErrUnknownCurrency refuses a Reporting currency code that is not in ISO 4217.
var ErrUnknownCurrency = validation.RefuseField(fieldname.ReportingCurrency, "workspaces: unknown currency code", i18n.ErrorsCurrencyUnknown)

// ErrUnknownZone refuses a Workspace or a User time zone the zone database does not know. It
// wraps timezone.ErrUnknown.
var ErrUnknownZone = validation.RefuseField(fieldname.Timezone, "workspaces: unknown time zone", i18n.ErrorsTimezoneUnknown)

// CheckZone refuses with ErrUnknownZone an IANA name the zone database does not know.
func CheckZone(name string) error {
	if _, err := timezone.Load(name); err != nil {
		if errors.Is(err, timezone.ErrUnknown) {
			return fmt.Errorf("%w: %w", ErrUnknownZone, err)
		}
		return err
	}
	return nil
}

// AdWindowDays is the Workspace's Ad window (ADR 0427) in days: the one it set, or that of a Workspace that
// has set none.
func AdWindowDays(ws *ent.Workspace) int {
	if ws.AdWindowDays == nil {
		return workspacebounds.NewAdWindowDaysDefault
	}
	return *ws.AdWindowDays
}

// defaultVisitorRetention is the period of a Workspace that has set none: the year in which the Visitor can
// still become a Contact, and a month more.
const defaultVisitorRetention = visitorretention.ThirteenMonths

// VisitorRetention is how long the Workspace keeps a Visitor nobody identified (ADR 0215): the period it set,
// or the default.
func VisitorRetention(ws *ent.Workspace) visitorretention.Period {
	if ws.VisitorRetention == nil {
		return defaultVisitorRetention
	}
	return *ws.VisitorRetention
}

// CheckVisitorRetention refuses with ErrVisitorRetention a period that is none of the contract's.
func CheckVisitorRetention(p visitorretention.Period) error {
	if workspace.VisitorRetentionValidator(p) != nil {
		return ErrVisitorRetention
	}
	return nil
}

// SetVisitorRetention sets how long the Workspace keeps a Visitor nobody identified (ADR 0215). The next
// daily run reads it (internal/usecase/visitorretention). It is an edit made on revision, as every edit of its
// settings is (ADR 0119).
func (m *Module) SetVisitorRetention(ctx context.Context, s *scoped.Scoped, revision *int64, p visitorretention.Period) (*ent.Workspace, error) {
	if err := CheckVisitorRetention(p); err != nil {
		return nil, err
	}
	return edit(s, revision).SetVisitorRetention(p).Save(ctx)
}

// VisitorsDeletedUpTo is the moment up to which the Visitors nobody identified of the scoped Workspace were
// deleted (ADR 0215), nil while none was: before it a count of Events may miss theirs.
func (m *Module) VisitorsDeletedUpTo(ctx context.Context, s *scoped.Scoped) (*time.Time, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	standing, err := ws.QueryStanding().Only(ctx)
	if err != nil {
		return nil, err
	}
	return standing.VisitorsDeletedUpTo, nil
}

// VisitorsDeletedIn records that the Visitors nobody identified of the scoped Workspace were deleted up to a
// moment, in the transaction that deletes them. The moment only moves forward: what a shorter period deleted
// is still missing after a longer one is set.
func (*Module) VisitorsDeletedIn(ctx context.Context, s *scoped.Scoped, upTo time.Time) error {
	_, err := s.UpdateWorkspaceStanding().
		Where(workspacestanding.Or(workspacestanding.VisitorsDeletedUpToIsNil(), workspacestanding.VisitorsDeletedUpToLT(upTo))).
		SetVisitorsDeletedUpTo(upTo).
		Save(ctx)
	return err
}

// SetRevenueSettingsInput is the change of the Reporting currency, the Attribution window and the Ad window made
// on Revision (ADR 0119): a nil field stays as it is.
type SetRevenueSettingsInput struct {
	Revision                *int64
	ReportingCurrency       *string
	AttributionWindowDays   *int
	AdWindowDays            *int
	AuthoritativeOrderFeeds []orderorigin.Rule
}

// SetRevenueSettings changes the Reporting currency, the Attribution window and the Ad window (a nil field
// stays as it is, ADRs 0064 and 0427). A code not in the contract's form (workspacebounds.CurrencyCode) is refused, one
// outside ISO 4217 with ErrUnknownCurrency, and a window outside the contract's bounds
// (workspacebounds.AttributionWindowDays, workspacebounds.AdWindowDays) too.
// It is an edit made on in.Revision, as every edit of its settings is (ADR 0119): one that names neither writes nothing.
func (m *Module) SetRevenueSettings(ctx context.Context, s *scoped.Scoped, in SetRevenueSettingsInput) (*ent.Workspace, error) {
	code, windowDays := in.ReportingCurrency, in.AttributionWindowDays
	if windowDays != nil {
		if err := validation.Range(fieldname.AttributionWindowDays, *windowDays,
			workspacebounds.AttributionWindowDaysMin, workspacebounds.AttributionWindowDaysMax); err != nil {
			return nil, err
		}
	}
	if in.AdWindowDays != nil {
		if err := validation.Range(fieldname.AdWindowDays, *in.AdWindowDays, workspacebounds.AdWindowDaysMin, workspacebounds.AdWindowDaysMax); err != nil {
			return nil, err
		}
	}
	if code != nil {
		if err := validation.Pattern(fieldname.ReportingCurrency, *code, workspacebounds.CurrencyCodePattern); err != nil {
			return nil, err
		}
		if !money.Known(*code) {
			return nil, ErrUnknownCurrency
		}
	}
	update := edit(s, in.Revision)
	optional.Set(code, update.SetReportingCurrency)
	optional.Set(windowDays, update.SetAttributionWindowDays)
	optional.Set(in.AdWindowDays, update.SetAdWindowDays)
	if in.AuthoritativeOrderFeeds != nil {
		if err := orderorigin.ValidateRules(in.AuthoritativeOrderFeeds); err != nil {
			return nil, validation.RefuseField(fieldname.AuthoritativeOrderFeeds, "workspaces: invalid authoritative order feeds", i18n.ErrorsOrderEventInvalid).With(validation.TextOf(err))
		}
		update.SetAuthoritativeOrderFeeds(in.AuthoritativeOrderFeeds)
	}
	return update.Save(ctx)
}

// AdoptReportingCurrency makes code the Reporting currency of the scoped Workspace when it has
// none yet (ADR 0064): the currency of the first Order Completed the Workspace sends. It changes
// nothing once one is set, by an Owner or Admin or by an earlier Order. The change is the
// Workspace's `workspace.update` Audit entry by the system, in a transaction of its own (the orders
// subscriber calls it before it opens the Event's), and the write, conditioned on no currency, makes
// the first of two Orders read at once win. code is a currency the order Event check has accepted.
func (m *Module) AdoptReportingCurrency(ctx context.Context, s *scoped.Scoped, code string) error {
	system := m.bus.Act(s, events.Actor{Kind: events.ActorSystem})
	_, err := system.UpdateWorkspace().Where(workspace.ReportingCurrencyIsNil()).SetReportingCurrency(code).Save(ctx)
	if ent.IsNotFound(err) {
		return nil // a currency is set already
	}
	return err
}

// SetupCompletedAt is when the scoped Workspace completed setup, nil until then (ADR 0298).
func (m *Module) SetupCompletedAt(ctx context.Context, s *scoped.Scoped) (*time.Time, error) {
	standing, err := standingIn(ctx, m.client, s.WorkspaceID())
	if err != nil {
		return nil, err
	}
	return standing.SetupCompletedAt, nil
}

// MarkSetupCompleteIn latches the Workspace's completion, in the transaction of the fact that
// completes it (ADR 0298). Which fact that is belongs to the Setup checklist.
func (*Module) MarkSetupCompleteIn(ctx context.Context, s *scoped.Scoped, at time.Time) error {
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.UpdateWorkspaceStanding().
			Where(workspacestanding.SetupCompletedAtIsNil()).
			SetSetupCompletedAt(at).
			Save(ctx)
		return n > 0, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil // the Workspace already completed setup
	}
	return err
}

// SetSecondFactorRequirementInput is the switch of the Two-factor requirement: Required on or off,
// made on Revision (ADR 0119), which lifting it, or a frontend's switch (ADR 0205), may leave nil.
type SetSecondFactorRequirementInput struct {
	Revision *int64
	Required bool
}

// SetSecondFactorRequirement switches the scoped Workspace's Two-factor requirement
// (ADR 0020) on, starting now, or off. Switching it on while it is on keeps the
// original start, so no member's grace restarts. A change is recorded as a
// `workspace.update` Audit entry of the scope's actor, and switching it on publishes
// identityevents.SecondFactorRequired in the same transaction, which tells the members without a Second
// factor (ADR 0105). Switching it on is an edit made on in.Revision,
// as every edit of its settings is (ADR 0119); lifting it names none (nil): it is the one operation a member withheld by the
// requirement may still perform, and it takes away a demand rather than writing over anything an
// editor shows. A frontend's switch may name none too, and the last write wins (ADR 0205).
func (m *Module) SetSecondFactorRequirement(ctx context.Context, s *scoped.Scoped, in SetSecondFactorRequirementInput) (*ent.Workspace, error) {
	now := m.now()
	var updated *ent.Workspace
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		before, err := ts.Workspace(ctx)
		if err != nil {
			return err
		}
		if !in.Required && before.MarketingEmailArmedAt != nil {
			return ErrSecondFactorRequirementLocked
		}
		upd := edit(ts, in.Revision)
		switch {
		case !in.Required:
			upd.ClearSecondFactorRequiredAt()
		case before.SecondFactorRequiredAt == nil:
			// One already on keeps its start: the edit sets nothing and only checks the revision.
			upd.SetSecondFactorRequiredAt(now)
		}
		updated, err = upd.Save(ctx)
		if err != nil || !in.Required || before.SecondFactorRequiredAt != nil {
			return err
		}
		return m.bus.PublishIn(ctx, ts, &identityevents.SecondFactorRequired{WorkspaceID: ts.WorkspaceID()})
	})
	return updated, err
}

// ErrRevisionChanged means a settings edit was made on a revision the Workspace has moved past (ADR
// 0119): someone changed its settings since the client read them. Its standing (the service feed's
// position, the notices of the abuse detector, the Setup checklist's completion) lives beside it
// (ADR 0168) and does not move it. Nothing is written.
var ErrRevisionChanged = validation.Conflict("workspaces: workspace changed since it was read", i18n.ErrorsWorkspaceRevisionChanged).Coded(validation.CodeRevisionChanged)

// edit is the edit of the Workspace of s made on revision (ADR 0119), through the scope's tenant
// edit: it writes nothing when nothing changes, and is refused with ErrRevisionChanged when the
// Workspace has moved past revision. A nil revision names none, and the last write wins (a
// frontend's write, ADR 0205).
func edit(s *scoped.Scoped, revision *int64) *scoped.WorkspaceScopedUpdateOne {
	return s.EditWorkspaceAt(revision).Refusing(ErrNotFound, ErrRevisionChanged)
}

// EditSettingsIn is the edit of the scoped Workspace's settings that other modules' rows stand for
// (the sending rules, the Control group), made on revision on ts, the transaction of the change: a
// form read before the change is refused as for any other of its settings (ErrRevisionChanged,
// ErrNotFound). It moves the Workspace's revision by touching it, and answers the Workspace row,
// for the Audit entry the caller records.
func (m *Module) EditSettingsIn(ctx context.Context, ts *scoped.Scoped, revision *int64) (*ent.Workspace, error) {
	return edit(ts, revision).SetUpdatedAt(m.now()).Save(ctx)
}

// CheckSettingsRevisionIn is EditSettingsIn for a change that changes nothing: the revision is only
// checked, and not moved.
func (m *Module) CheckSettingsRevisionIn(ctx context.Context, ts *scoped.Scoped, revision *int64) error {
	_, err := edit(ts, revision).Save(ctx)
	return err
}

// Get is the scoped Workspace's own row.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped) (*ent.Workspace, error) {
	return s.Workspace(ctx)
}

// ByIDIn loads the Workspace with this id, live or deleted, through c (the raw client or the
// caller's transaction): an operator addresses a Workspace by its id (a suspension from the command
// line, the Staff console). An unknown id is an ent NotFound error.
func (m *Module) ByIDIn(ctx context.Context, c *ent.Client, id int64) (*ent.Workspace, error) {
	w, err := c.Workspace.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("workspace %d: %w", id, err)
	}
	return w, nil
}

// Exists is nil for an id that names a Workspace, whatever its deletion state: the event history
// of a Workspace is read while it awaits deletion. An unknown one is ErrNotFound.
func (m *Module) Exists(ctx context.Context, id int64) error {
	_, err := m.ByIDIn(ctx, m.client, id)
	if ent.IsNotFound(err) {
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	return err
}

// Journal reads the publication metadata of the Workspace id's event journal, whatever its
// deletion state. An unknown id, 0 included, is ErrNotFound: it is never read as the Instance.
func (m *Module) Journal(ctx context.Context, id int64, q events.JournalQuery) (events.JournalPage, error) {
	if err := m.Exists(ctx, id); err != nil {
		return events.JournalPage{}, err
	}
	return m.bus.WorkspaceJournal(ctx, id, q)
}

// ReplayEvents queues one report consumer's jobs again for the events the Workspace id recorded in
// the request's interval (events.Bus.Replay). A Workspace that is unknown, deleted or erased is
// events.ErrReplayWorkspaceUnavailable, naming the id; the bus checks the last two again under the
// Workspace's lock in its own transaction.
func (m *Module) ReplayEvents(ctx context.Context, id int64, req events.ReplayRequest) (events.ReplayResult, error) {
	err := m.Exists(ctx, id)
	if errors.Is(err, ErrNotFound) {
		err = events.ErrReplayWorkspaceUnavailable
	}
	if err != nil {
		return events.ReplayResult{}, fmt.Errorf("workspace %d: %w", id, err)
	}
	result, err := m.bus.Replay(ctx, id, req)
	if errors.Is(err, events.ErrReplayWorkspaceUnavailable) {
		return events.ReplayResult{}, fmt.Errorf("workspace %d: %w", id, err)
	}
	return result, err
}

// Live is a Workspace that is not deleted (ADR 0043): every lookup that must not reach a
// deleted Workspace (its Members' scope, the lists, the Instance-wide readers) uses it, so
// "live" is stated once.
func Live() predicate.Workspace { return workspace.DiscardedAtIsNil() }

// NameOrID matches a name substring without regard to case or an exact numeric Workspace ID.
func NameOrID(search string) predicate.Workspace {
	name := workspace.NameContainsFold(search)
	id, err := strconv.ParseInt(search, 10, 64)
	if err != nil {
		return name
	}
	return workspace.Or(name, workspace.ID(id))
}

// LiveIDs is the id of every Workspace that is Live, for a job that queues one for each.
func (m *Module) LiveIDs(ctx context.Context) ([]int64, error) {
	return m.client.Workspace.Query().Where(Live()).Order(ent.Asc(workspace.FieldID)).IDs(ctx)
}

// LiveIn loads, on the transaction tx, the Workspaces among ids that are Live, in ascending id
// order.
func (m *Module) LiveIn(ctx context.Context, tx *ent.Client, ids ...int64) ([]*ent.Workspace, error) {
	return tx.Workspace.Query().Where(workspace.IDIn(ids...), Live()).Order(ent.Asc(workspace.FieldID)).All(ctx)
}

// Deleted is a Workspace in its deletion window or erased (ADR 0043): the complement of Live.
func Deleted() predicate.Workspace { return workspace.DiscardedAtNotNil() }

// SetDomainJoinInput is the switch of domain join: Enabled, the Membership Opener that turns it on
// and its answer NotifyMe to "Tell me when someone joins". Opener and NotifyMe are read only when it
// is switched on.
type SetDomainJoinInput struct {
	Enabled  bool
	Opener   int64
	NotifyMe bool
}

// SetDomainJoin switches the scoped Workspace's domain join on or off (ADR 0051). Switching
// it on adds nobody: only an address proven afterwards joins. It
// is an edit made on revision, as every edit of its settings is (ADR 0119). Switching it on from off
// records who did (the Membership Opener) and their answer to "Tell me when someone joins"
// (NotifyMe), which Notice delivery reads when a person joins (ADR 0317). A save while it is on, and
// switching it off, keep both: the member told stops the notices by turning it off and on again
// (ADR 0317). The Workspace lock the transaction takes makes the read of the switch current.
func (m *Module) SetDomainJoin(ctx context.Context, s *scoped.Scoped, revision *int64, in SetDomainJoinInput) (*ent.Workspace, error) {
	var saved *ent.Workspace
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		current, err := ts.Workspace(ctx)
		if err != nil {
			return err
		}
		up := edit(ts, revision).SetDomainJoinEnabled(in.Enabled)
		if in.Enabled && !current.DomainJoinEnabled {
			up.SetDomainJoinOpenerID(in.Opener).SetDomainJoinNotify(in.NotifyMe)
		}
		saved, err = up.Save(ctx)
		return err
	})
	return saved, err
}
