// Package instancestates owns the Instance's own state (ADR 0032): the one row that no Workspace
// owns (its random Instance id, the Telemetry report setting, the acknowledged notice, the
// Release check's result). A Staff member decides about it in the Staff console (ADR 0063), and changes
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
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/instancestate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// stateID is the id of the one Instance state row.
const stateID int64 = 1

// ErrTelemetryLocked is returned when a Staff member tries to change a setting the environment
// decides.
var ErrTelemetryLocked = validation.Conflict("instance: the telemetry setting is decided by the environment", i18n.ErrorsTelemetryLocked)

// Environment holds the deployment's Telemetry and Release check defaults, its
// SPHERICON_DO_NOT_TRACK setting, its Mode and the running build.
type Environment struct {
	// Mode says whether a Workspace's owner is told the running version: never in saas.
	Mode       config.Mode
	Telemetry  *bool
	DoNotTrack bool
	// ReleaseCheck is whether the Mode enables the Release check by default.
	ReleaseCheck bool
	// Dev is a development or test environment: neither the Telemetry report nor the
	// Release check ever runs there.
	Dev bool
	// SchemaURL is the page that documents the Telemetry report's schema.
	SchemaURL string
	// Build is the build that runs; the Release check compares to its version.
	Build buildinfo.Info
	// LicenseExpiredAt is when the license key expired; zero unless it has lapsed (ADR 0035).
	LicenseExpiredAt time.Time
	// LicenseFeatures are the License features in effect: none without a key or once it has lapsed
	// (ADR 0035).
	LicenseFeatures []LicenseFeature
}

// EnvironmentOf reads the Instance switches from the configuration, with the build that runs,
// when its license key lapsed (zero unless it has) and the License features in effect.
func EnvironmentOf(cfg *config.Config, build buildinfo.Info, licenseExpiredAt time.Time, licenseFeatures []LicenseFeature) Environment {
	return Environment{Mode: cfg.Mode, Telemetry: cfg.Telemetry, DoNotTrack: cfg.DoNotTrack, ReleaseCheck: cfg.ReleaseCheck,
		Dev: cfg.IsDev, SchemaURL: docslinks.TelemetrySchema, Build: build, LicenseExpiredAt: licenseExpiredAt,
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

// LicenseFeature names one feature a License key switches on, as the key names it (an Edition
// reads the key and grants the features, app.EditionGrant); the Staff API's resource maps
// it to the contract's enum.
type LicenseFeature string

const (
	LicenseAudit     LicenseFeature = "audit"
	LicenseRetention LicenseFeature = "retention"
	LicenseStaff     LicenseFeature = "staff"

	LicenseAnalyticsStore LicenseFeature = "analytics_store"
)

// License is what a Staff member sees about the Instance's License key.
type License struct {
	// Features are the License features in effect: none without a key or once it has lapsed
	// (ADR 0035).
	Features []LicenseFeature
	// ExpiredAt is when the license key expired; zero unless it has lapsed.
	ExpiredAt time.Time
}

// Build is what a Staff member sees about the build that runs, as `sphericon version` names it
// (ADR 0034).
type Build struct {
	// Version is the bare version.
	Version string
	// Commit is nil when the build does not know it.
	Commit *string
	// BuiltAt is nil when the build does not know it.
	BuiltAt *time.Time
	// Line is the line `sphericon version` prints.
	Line string
}

func buildOf(info buildinfo.Info) Build {
	return Build{Version: buildinfo.Bare(info.Version), Commit: info.KnownCommit(), BuiltAt: info.BuiltAt(), Line: info.Line()}
}

// State is what a Staff member sees about the Instance.
type State struct {
	Build              Build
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

// Settings reads and changes the Instance settings available to Staff.
type Settings struct {
	ent            *scoped.Unscoped
	env            Environment
	now            func() time.Time
	defaultSendCap *suspension.DefaultSendCap
	signUp         *signupswitch.Module
	audit          *instanceauditentries.Log
}

// NewSettings builds the Instance settings over the Instance clock and audit log.
func NewSettings(unscoped *scoped.Unscoped, env Environment, now func() time.Time, defaultSendCap *suspension.DefaultSendCap,
	signUp *signupswitch.Module, audit *instanceauditentries.Log,
) *Settings {
	if now == nil {
		panic("instancestates: the module needs the Instance clock")
	}
	return &Settings{ent: unscoped, env: env, now: now, defaultSendCap: defaultSendCap, signUp: signUp, audit: audit}
}

// Ensure returns the Instance state row, creating it (with a fresh random Instance id)
// when this is the first start. Safe to call concurrently and repeatedly.
func (m *Settings) Ensure(ctx context.Context) (*ent.InstanceState, error) {
	return ensureRow(ctx, m.ent)
}

func ensureRow(ctx context.Context, unscoped *scoped.Unscoped) (*ent.InstanceState, error) {
	err := unscoped.InstanceState.Create().SetID(stateID).SetTelemetryEnabled(true).OnConflictColumns(instancestate.FieldID).DoNothing().Exec(ctx)
	_, err = db.Inserted(err)
	if err != nil {
		return nil, err
	}
	return unscoped.InstanceState.Get(ctx, stateID)
}

// License is the License in effect, from what the deployment was built with.
func (m *Settings) License() License {
	return License{Features: m.env.LicenseFeatures, ExpiredAt: m.env.LicenseExpiredAt}
}

// State is the Instance state a Staff member sees.
func (m *Settings) State(ctx context.Context) (State, error) {
	row, err := m.Ensure(ctx)
	if err != nil {
		return State{}, err
	}
	signUp, err := m.signUp.State(ctx)
	if err != nil {
		return State{}, err
	}
	s := State{
		Build:              buildOf(m.env.Build),
		SignUp:             signUp,
		Telemetry:          Effective(m.env, row.TelemetryEnabled),
		NoticeAcknowledged: row.NoticeAcknowledgedAt != nil,
		LatestRelease:      lo.EmptyableToPtr(m.env.releasePolicy().Newer(row.LatestRelease)),
		TelemetrySchemaURL: m.env.SchemaURL,
	}
	if !m.defaultSendCap.Available() {
		return s, nil
	}
	perDay, err := m.defaultSendCap.Current(ctx)
	if err != nil {
		return State{}, err
	}
	s.DefaultSendCap = &DefaultSendCap{PerDay: perDay}
	return s, nil
}

// GetDefaultSendCap is the Send cap of new Workspaces as it stands (ADR 0067), PerDay nil when none
// is set; suspension.ErrNoSendCaps on an Instance that has no Send caps.
func (m *Settings) GetDefaultSendCap(ctx context.Context) (DefaultSendCap, error) {
	perDay, err := m.defaultSendCap.Current(ctx)
	if err != nil {
		return DefaultSendCap{}, err
	}
	return DefaultSendCap{PerDay: perDay}, nil
}

// DiffDefaultSendCap is the Diff key of a change of the default Send cap in the Instance audit log.
const DiffDefaultSendCap = "default_send_cap"

// SetDefaultSendCap sets the Send cap of new Workspaces to perDay messages per rolling 24 hours, or
// clears it with nil, as the Staff member by (ADR 0067), through suspension, which owns it
// (ADR 0146). The change is recorded in the Instance audit log with the old and the new value, in
// the same transaction; setting the same value or clearing none is a no-op and records nothing.
// Existing Workspaces keep their Send caps. suspension refuses it on an Instance without Send caps
// (suspension.ErrNoSendCaps) and a Send cap outside the contract's bounds (workspacebounds.MaxPerDay).
func (m *Settings) SetDefaultSendCap(ctx context.Context, by *ent.StaffMember, perDay *int) (DefaultSendCapChange, error) {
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
func (m *Settings) setDefaultSendCapIn(ctx context.Context, tx *ent.Client, by *ent.StaffMember, perDay *int) (bool, error) {
	change, err := m.defaultSendCap.SetIn(ctx, tx, perDay)
	if err != nil || !change.Changed {
		return false, err
	}
	diff := map[string]any{DiffDefaultSendCap: change.Diff}
	return true, m.audit.Record(ctx, tx, instanceauditentries.RecordInput{
		StaffMemberID: by.ID, Action: instanceauditentries.ActionDefaultSendCapChange, Diff: diff,
	})
}

// AuditEntries is a page of the Instance audit log, newest first, by number (see instanceauditentries.Log.Entries).
func (m *Settings) AuditEntries(ctx context.Context, in instanceauditentries.EntriesInput) (pagination.Page[*ent.InstanceAuditEntry], error) {
	return m.audit.Entries(ctx, in)
}

// WriteOptions describes the settings a deployment lets Staff change without reading stored state.
type WriteOptions struct {
	TelemetryEditable       bool
	NoticeAvailable         bool
	DefaultSendCapAvailable bool
}

// WriteOptions reports deployment capabilities for the Instance settings form.
func (m *Settings) WriteOptions() WriteOptions {
	telemetry := Effective(m.env, true)
	return WriteOptions{
		TelemetryEditable:       !telemetry.Locked,
		NoticeAvailable:         telemetry.Enabled,
		DefaultSendCapAvailable: m.defaultSendCap.Available(),
	}
}

// SetTelemetry stores the Staff member's choice; ErrTelemetryLocked when the environment decides.
func (m *Settings) SetTelemetry(ctx context.Context, enabled bool) error {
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
func (m *Settings) AcknowledgeNotice(ctx context.Context) error {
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
