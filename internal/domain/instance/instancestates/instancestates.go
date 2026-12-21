// Package instancestates owns the Instance's own state (ADR 0032): the one row that no Workspace
// owns (its random Instance id, the Telemetry report setting, the acknowledged notice, the
// Release check's result). A Staff member decides about it in the console (ADR 0063), and changes
// there the default Send cap of new Workspaces too, which suspension owns (ADR 0146): the module
// asks suspension to change it and records the change in the Instance audit log (ADR 0070). The row belongs to no Workspace, and the Instance-wide reads behind the
// Telemetry report and the banner of a newer release span every Workspace, so it holds the raw ent
// client. The Release check (releasecheck.go) and the Telemetry report (telemetryreport.go) are
// the module's operations too (ADR 0112): each reads and writes the one row and asks one outside
// party, the release source and the receiver of the Telemetry contract, which the wiring hands in.
package instancestates

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/samber/lo"
	"golang.org/x/mod/semver"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/instancestate"
	"github.com/getsphericon/sphericon/ent/membership"
	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// stateID is the id of the one Instance state row.
const stateID int64 = 1

// ErrTelemetryLocked is returned when a Staff member tries to change a setting the environment
// decides.
var ErrTelemetryLocked = validation.Conflict("instance: the telemetry setting is decided by the environment", i18n.ErrorsTelemetryLocked)

// Environment holds the deployment's Telemetry and Release check defaults, its
// SPHERICON_DO_NOT_TRACK setting and the running version.
type Environment struct {
	Telemetry  *bool
	DoNotTrack bool
	// ReleaseCheck is whether the Mode enables the Release check by default.
	ReleaseCheck bool
	// Dev is a development or test environment: neither the Telemetry report nor the
	// Release check ever runs there.
	Dev bool
	// SchemaURL is the page that documents the Telemetry report's schema.
	SchemaURL string
	// Version is the version that runs, the one the Release check compares to.
	Version string
	// LicenseExpiredAt is when the license key expired; zero unless it has lapsed (ADR 0035).
	LicenseExpiredAt time.Time
	// LicenseFeatures are the License features in effect: none without a key or once it has lapsed
	// (ADR 0035).
	LicenseFeatures []LicenseFeature
}

// EnvironmentOf reads the Instance switches from the configuration, with the version that runs,
// when its license key lapsed (zero unless it has) and the License features in effect.
func EnvironmentOf(cfg *config.Config, version string, licenseExpiredAt time.Time, licenseFeatures []LicenseFeature) Environment {
	return Environment{Telemetry: cfg.Telemetry, DoNotTrack: cfg.DoNotTrack, ReleaseCheck: cfg.ReleaseCheck,
		Dev: cfg.IsDev, SchemaURL: docslinks.TelemetrySchema, Version: version, LicenseExpiredAt: licenseExpiredAt,
		LicenseFeatures: licenseFeatures}
}

// Lock names what decides a setting the Staff member cannot change.
type Lock string

const (
	// LockNone means the Staff member decides.
	LockNone Lock = ""
	// LockEnvironment means the deployment (the saas Mode) decides.
	LockEnvironment Lock = "environment"
	// LockDoNotTrack means SPHERICON_DO_NOT_TRACK=1 decides (always off).
	LockDoNotTrack Lock = "do_not_track"
)

// Setting is the Telemetry report setting as it applies: whether reports are sent and
// whether the environment (not the Staff member) decides.
type Setting struct {
	Enabled  bool
	Locked   bool
	LockedBy Lock
}

// Effective applies ADR 0032. The Mode and SPHERICON_DO_NOT_TRACK can lock the report off.
// The Mode can also lock it on. Otherwise the stored setting decides. SendTelemetryReport
// uses the same decision.
func Effective(env Environment, stored bool) Setting {
	switch {
	case env.Telemetry != nil && !*env.Telemetry:
		return Setting{Locked: true, LockedBy: LockEnvironment}
	case env.DoNotTrack:
		return Setting{Locked: true, LockedBy: LockDoNotTrack}
	case env.Telemetry != nil:
		return Setting{Enabled: true, Locked: true, LockedBy: LockEnvironment}
	}
	return Setting{Enabled: stored}
}

// LicenseFeature names one feature a License key switches on, as the key names it (the Enterprise
// edition's ee/licensekey Feature, which the core does not import); the Staff API's resource maps
// it to the contract's enum.
type LicenseFeature string

const (
	LicenseAudit     LicenseFeature = "audit"
	LicenseRetention LicenseFeature = "retention"
	LicenseStaff     LicenseFeature = "staff"
)

// License is what a Staff member sees about the Instance's License key.
type License struct {
	// Features are the License features in effect: none without a key or once it has lapsed
	// (ADR 0035).
	Features []LicenseFeature
	// ExpiredAt is when the license key expired; zero unless it has lapsed.
	ExpiredAt time.Time
}

// State is what a Staff member sees about the Instance.
type State struct {
	Telemetry          Setting
	NoticeAcknowledged bool
	// LatestRelease is the bare version of a newer stable release, nil when there is none.
	LatestRelease *string
	// TelemetrySchemaURL is the page that documents the Telemetry report's schema.
	TelemetrySchemaURL string
	// DefaultSendCap is the Send cap of new Workspaces; nil on an Instance that has no Send caps.
	DefaultSendCap *DefaultSendCap
	// SignUp is the sign-up switch (ADR 0237).
	SignUp SignUp
}

// DefaultSendCap is the Send cap every new Workspace starts with (ADR 0067), suspension's
// (ADR 0146).
type DefaultSendCap struct {
	// PerDay is the messages per rolling 24 hours; nil when new Workspaces get no Send cap.
	PerDay *int
}

// DefaultSendCapChange is the outcome of setting or clearing the default Send cap: the default as
// it now stands, and whether it changed.
type DefaultSendCapChange struct {
	Changed        bool
	DefaultSendCap DefaultSendCap
}

// Module is the Instance state and the rules around it.
type Module struct {
	ent *ent.Unscoped
	env Environment
	now func() time.Time
	// defaultSendCap is suspension's default Send cap, which a Staff member sets here (ADR 0146);
	// it knows whether the Instance has Send caps (ADR 0067), and so a default.
	defaultSendCap *suspension.DefaultSendCap
	// signUp is the sign-up switch, signupswitch's, which a Staff member sets here (ADR 0237).
	signUp *signupswitch.Module
	// releases is the Release check's source of the newest release; nil asks nobody.
	releases ReleaseSource
	// host is what the Telemetry report says about the running binary.
	host TelemetryHost
	// receiver is the client of the Telemetry report's receiver; nil sends nothing.
	receiver *telemetryapi.Client
	// log takes the Release check's and the Telemetry report's lines.
	log *slog.Logger
	// audit is the Instance audit log, which records a Staff member's change.
	audit *instanceauditentries.Log
}

// New builds the module on the Instance clock now. A Staff member sees and sets the default Send
// cap through defaultSendCap, suspension's (ADR 0067, ADR 0146; nil, as in a test that does not
// exercise it, shows none) and the sign-up switch through signUp, signupswitch's (ADR 0237), and reads the Instance audit log that records the change, audit (nil
// in a test that exercises neither). The Release check asks releases
// for the newest release (nil asks nobody). The Telemetry report says host about the running binary
// (read by the wiring) and is sent through receiver, the client of the Telemetry contract's
// receiver (built by the wiring from config.TelemetryReceiverURL; nil builds the report for the
// preview and never sends it). log takes the lines of both. now and log are required.
func New(unscoped *ent.Unscoped, env Environment, now func() time.Time, defaultSendCap *suspension.DefaultSendCap, signUp *signupswitch.Module,
	audit *instanceauditentries.Log, releases ReleaseSource, host TelemetryHost, receiver *telemetryapi.Client, log *slog.Logger,
) *Module {
	if now == nil {
		panic("instancestates: the module needs the Instance clock")
	}
	if log == nil {
		panic("instancestates: the module needs a logger")
	}
	return &Module{
		ent: unscoped, env: env, now: now, defaultSendCap: defaultSendCap, signUp: signUp,
		releases: releases, host: host, receiver: receiver, log: log, audit: audit,
	}
}

// Ensure returns the Instance state row, creating it (with a fresh random Instance id)
// when this is the first start. Safe to call concurrently and repeatedly.
func (m *Module) Ensure(ctx context.Context) (*ent.InstanceState, error) {
	return ensureRow(ctx, m.ent)
}

func ensureRow(ctx context.Context, unscoped *ent.Unscoped) (*ent.InstanceState, error) {
	err := unscoped.InstanceState.Create().SetID(stateID).SetTelemetryEnabled(true).OnConflictColumns(instancestate.FieldID).DoNothing().Exec(ctx)
	_, err = db.Inserted(err)
	if err != nil {
		return nil, err
	}
	return unscoped.InstanceState.Get(ctx, stateID)
}

// Environment is what the deployment says about the Instance, as the module was built with it.
func (m *Module) Environment() Environment { return m.env }

// License is the License in effect, from what the deployment was built with.
func (m *Module) License() License {
	return License{Features: m.env.LicenseFeatures, ExpiredAt: m.env.LicenseExpiredAt}
}

// holdsReleaseRead is whether the User userID holds the Permission release:read (an owner, ADR
// 0061) in a live Workspace: who is told of a newer release. It reads the Memberships of every
// Workspace.
func (m *Module) holdsReleaseRead(ctx context.Context, userID int64) (bool, error) {
	return m.ent.Membership.Query().
		Where(membership.UserID(userID), memberships.HoldersOf(memberships.PermReleaseRead), membership.HasWorkspaceWith(workspaces.Live())).
		Exist(ctx)
}

// Setting is the effective Telemetry report setting right now.
func (m *Module) Setting(ctx context.Context) (Setting, error) {
	row, err := m.Ensure(ctx)
	if err != nil {
		return Setting{}, err
	}
	return Effective(m.env, row.TelemetryEnabled), nil
}

// State is the Instance state a Staff member sees.
func (m *Module) State(ctx context.Context) (State, error) {
	row, err := m.Ensure(ctx)
	if err != nil {
		return State{}, err
	}
	signUp, err := m.signUp.State(ctx)
	if err != nil {
		return State{}, err
	}
	s := State{
		SignUp:             signUp,
		Telemetry:          Effective(m.env, row.TelemetryEnabled),
		NoticeAcknowledged: row.NoticeAcknowledgedAt != nil,
		LatestRelease:      lo.EmptyableToPtr(m.newer(row.LatestRelease)),
		TelemetrySchemaURL: m.env.SchemaURL,
	}
	if m.defaultSendCap == nil {
		return s, nil
	}
	setting, err := m.defaultSendCap.Get(ctx)
	if err != nil {
		return State{}, err
	}
	if setting.SendCaps {
		s.DefaultSendCap = &DefaultSendCap{PerDay: setting.PerDay}
	}
	return s, nil
}

// GetDefaultSendCap is the Send cap of new Workspaces as it stands (ADR 0067), PerDay nil when none
// is set; suspension.ErrNoSendCaps on an Instance that has no Send caps.
func (m *Module) GetDefaultSendCap(ctx context.Context) (DefaultSendCap, error) {
	if m.defaultSendCap == nil {
		return DefaultSendCap{}, suspension.ErrNoSendCaps
	}
	setting, err := m.defaultSendCap.Get(ctx)
	if err != nil {
		return DefaultSendCap{}, err
	}
	if !setting.SendCaps {
		return DefaultSendCap{}, suspension.ErrNoSendCaps
	}
	return DefaultSendCap{PerDay: setting.PerDay}, nil
}

// diffDefaultSendCap is the Diff key of a change of the default Send cap in the Instance audit log.
const diffDefaultSendCap = "default_send_cap"

// SetDefaultSendCap sets the Send cap of new Workspaces to perDay messages per rolling 24 hours, or
// clears it with nil, as the Staff member by (ADR 0067), through suspension, which owns it
// (ADR 0146). The change is recorded in the Instance audit log with the old and the new value, in
// the same transaction; setting the same value or clearing none is a no-op and records nothing.
// Existing Workspaces keep their Send caps. suspension refuses it on an Instance without Send caps
// (suspension.ErrNoSendCaps) and a Send cap outside the contract's bounds (workspacebounds.MaxPerDay).
func (m *Module) SetDefaultSendCap(ctx context.Context, by *ent.StaffMember, perDay *int) (DefaultSendCapChange, error) {
	tx, err := m.ent.Tx(ctx)
	if err != nil {
		return DefaultSendCapChange{}, fmt.Errorf("set the default send cap: %w", err)
	}
	changed, err := m.setDefaultSendCapIn(ctx, tx.Client(), by, perDay)
	if err != nil {
		return DefaultSendCapChange{}, errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return DefaultSendCapChange{}, fmt.Errorf("set the default send cap: %w", err)
	}
	return DefaultSendCapChange{Changed: changed, DefaultSendCap: DefaultSendCap{PerDay: perDay}}, nil
}

// setDefaultSendCapIn changes the default on tx and records the change, unless it is the same; it
// reports whether it changed.
func (m *Module) setDefaultSendCapIn(ctx context.Context, tx *ent.Client, by *ent.StaffMember, perDay *int) (bool, error) {
	change, err := m.defaultSendCap.SetIn(ctx, tx, perDay)
	if err != nil || !change.Changed {
		return false, err
	}
	diff := map[string]any{diffDefaultSendCap: change.Diff}
	return true, m.audit.Record(ctx, tx, instanceauditentries.RecordInput{
		StaffMemberID: by.ID, Action: instanceauditentries.ActionDefaultSendCapChange, Diff: diff,
	})
}

// AuditEntries is a page of the Instance audit log, newest first, from the cursor a previous page
// handed out (see instanceauditentries.Log.Entries).
func (m *Module) AuditEntries(ctx context.Context, in instanceauditentries.EntriesInput) (instanceauditentries.Page, error) {
	return m.audit.Entries(ctx, in)
}

// WriteOptions describes the settings a deployment lets Staff change without reading stored state.
type WriteOptions struct {
	TelemetryEditable       bool
	NoticeAvailable         bool
	DefaultSendCapAvailable bool
}

// WriteOptions reports deployment capabilities for the Instance settings form.
func (m *Module) WriteOptions() WriteOptions {
	telemetry := Effective(m.env, true)
	return WriteOptions{
		TelemetryEditable:       !telemetry.Locked,
		NoticeAvailable:         telemetry.Enabled,
		DefaultSendCapAvailable: m.defaultSendCap.Available(),
	}
}

// SetTelemetry stores the Staff member's choice; ErrTelemetryLocked when the environment decides.
func (m *Module) SetTelemetry(ctx context.Context, enabled bool) error {
	if !m.WriteOptions().TelemetryEditable {
		return ErrTelemetryLocked
	}
	if _, err := m.Ensure(ctx); err != nil {
		return err
	}
	return m.ent.InstanceState.UpdateOneID(stateID).SetTelemetryEnabled(enabled).Exec(ctx)
}

// AcknowledgeNotice records that a Staff member saw the one-time notice; the first time stands.
// No report is sent before it.
func (m *Module) AcknowledgeNotice(ctx context.Context) error {
	if _, err := m.Ensure(ctx); err != nil {
		return err
	}
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := m.ent.InstanceState.Update().
			Where(instancestate.ID(stateID), instancestate.NoticeAcknowledgedAtIsNil()).
			SetNoticeAcknowledgedAt(m.now()).
			Save(ctx)
		return n > 0, err
	})
	// Acknowledged before: the first moment stands.
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	return err
}

// markReportSent stores when the last Telemetry report went out.
func (m *Module) markReportSent(ctx context.Context, at time.Time) error {
	if _, err := m.Ensure(ctx); err != nil {
		return err
	}
	return m.ent.InstanceState.UpdateOneID(stateID).SetLastReportSentAt(at).Exec(ctx)
}

// ChecksReleases is whether the Mode permits the Release check, SPHERICON_DO_NOT_TRACK is off and the
// Instance runs a release build in production.
func (m *Module) ChecksReleases() bool {
	return m.env.ReleaseCheck && !m.env.DoNotTrack && !m.env.Dev && buildinfo.IsRelease(m.env.Version)
}

// isNewer is whether latest is a stable release strictly newer than the running version.
func (m *Module) isNewer(latest string) bool {
	return buildinfo.IsRelease(latest) && semver.Compare(buildinfo.Semver(latest), buildinfo.Semver(m.env.Version)) > 0
}

// newer is the stored release when it is still newer than the running version (an Instance
// upgraded since the check stops announcing it) and the check is on; empty otherwise.
func (m *Module) newer(stored *string) string {
	if stored == nil || !m.ChecksReleases() || !m.isNewer(*stored) {
		return ""
	}
	return *stored
}

// LatestRelease is the cached result of the Release check: a stable release newer than the
// running version, or empty (as before the first start made the row). It asks nobody and only
// reads, so the metrics scrape that calls it writes nothing.
func (m *Module) LatestRelease(ctx context.Context) (string, error) {
	row, err := m.ent.InstanceState.Get(ctx, stateID)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return m.newer(row.LatestRelease), nil
}

// recordRelease stores the newest release the Release check found, with the check time, only
// when the check runs and latest is a stable release strictly newer than the running version, and
// reports whether it stored one that differs from the one stored before.
func (m *Module) recordRelease(ctx context.Context, latest string) (bool, error) {
	if !m.ChecksReleases() || !m.isNewer(latest) {
		return false, nil
	}
	row, err := m.Ensure(ctx)
	if err != nil {
		return false, err
	}
	err = m.ent.InstanceState.UpdateOneID(stateID).SetLatestRelease(latest).SetLatestReleaseCheckedAt(m.now()).Exec(ctx)
	return row.LatestRelease == nil || *row.LatestRelease != latest, err
}
