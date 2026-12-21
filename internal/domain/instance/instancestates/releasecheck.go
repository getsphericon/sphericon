package instancestates

import (
	"context"
	"log/slog"
	"time"

	"github.com/samber/lo"
	"golang.org/x/mod/semver"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
)

// releaseLookupTimeout bounds one ask: the source's own client waits much longer.
const releaseLookupTimeout = 30 * time.Second

// ReleaseSource answers "what is the newest stable release", as a bare version: the one
// lookup `sphericon upgrade` builds, so there is no second way to ask (ADR 0032). It is the
// Release check's outside party: production asks the release host, a test a source of its own.
type ReleaseSource interface {
	LatestRelease(ctx context.Context) (string, error)
}

// Release is what a Workspace's owner sees of the Instance: the Release check's result.
type Release struct {
	// LatestRelease is the bare version of a newer stable release, nil when there is none.
	LatestRelease *string
}

// ReleaseFor is the banner of a newer release for the User userID: a User who holds the
// Permission release:read (an owner, ADR 0061) in a live Workspace is told, everyone else gets
// that Permission's refusal (403 permission_required). The Instance's settings are not a
// Workspace's business: they are the Staff console's (ADR 0063).
func (m *Releases) ReleaseFor(ctx context.Context, userID int64) (Release, error) {
	held, err := m.holdsReleaseRead(ctx, userID)
	if err != nil {
		return Release{}, err
	}
	if !held {
		return Release{}, memberships.Refusal(memberships.PermReleaseRead)
	}
	latest, err := m.LatestRelease(ctx)
	if err != nil {
		return Release{}, err
	}
	return Release{LatestRelease: lo.EmptyableToPtr(latest)}, nil
}

// CheckRelease is the Release check (GLOSSARY): it asks the source for the newest release and
// stores it with the check time only when it is strictly newer than the running version and not
// a prerelease, and logs a newer one it had not stored. A source that cannot be reached leaves the
// previous result and fails nothing. A build that is not a release, an Instance in the saas Mode,
// or a module built without a source asks nobody.
func (m *Releases) CheckRelease(ctx context.Context) error {
	if m.releases == nil || !checksReleases(m.env) {
		return nil
	}
	ask, stop := context.WithTimeout(ctx, releaseLookupTimeout)
	defer stop()
	latest, err := m.releases.LatestRelease(ask)
	if err != nil {
		m.log.DebugContext(ctx, "release check: source unreachable, keeping the previous result", "err", err)
		return nil
	}
	changed, err := m.recordRelease(ctx, latest)
	if err != nil {
		return err
	}
	if changed {
		m.announce(ctx, latest)
	}
	return nil
}

// AnnounceRelease logs the cached newer release, if any: called at start, so a Self-hoster's
// logs show it before the next daily check.
func (m *Releases) AnnounceRelease(ctx context.Context) error {
	latest, err := m.LatestRelease(ctx)
	if err != nil || latest == "" {
		return err
	}
	m.announce(ctx, latest)
	return nil
}

func (m *Releases) announce(ctx context.Context, latest string) {
	m.log.InfoContext(ctx, "a newer release is available; run `sphericon upgrade --check` for details",
		"latest", latest, "running", buildinfo.Bare(m.env.Version))
}

// Releases checks for newer releases and exposes the cached answer.
type Releases struct {
	ent      *ent.Unscoped
	env      Environment
	now      func() time.Time
	releases ReleaseSource
	log      *slog.Logger
}

// NewReleases builds the Release check. A nil source skips external checks.
func NewReleases(unscoped *ent.Unscoped, env Environment, now func() time.Time, source ReleaseSource, log *slog.Logger) *Releases {
	if now == nil {
		panic("instancestates: the module needs the Instance clock")
	}
	if log == nil {
		panic("instancestates: the module needs a logger")
	}
	return &Releases{ent: unscoped, env: env, now: now, releases: source, log: log}
}

// holdsReleaseRead is whether the User userID holds the Permission release:read (an owner, ADR
// 0061) in a live Workspace: who is told of a newer release. It reads the Memberships of every
// Workspace.
func (m *Releases) holdsReleaseRead(ctx context.Context, userID int64) (bool, error) {
	return m.ent.Membership.Query().
		Where(membership.UserID(userID), memberships.HoldersOf(memberships.PermReleaseRead), membership.HasWorkspaceWith(workspaces.Live())).
		Exist(ctx)
}

// checksReleases is whether the Mode permits the Release check, SPHERICON_DO_NOT_TRACK is off and the
// Instance runs a release build in production.
func checksReleases(env Environment) bool {
	return env.ReleaseCheck && !env.DoNotTrack && !env.Dev && buildinfo.IsRelease(env.Version)
}

// isNewer is whether latest is a stable release strictly newer than the running version.
func isNewer(env Environment, latest string) bool {
	return buildinfo.IsRelease(latest) && semver.Compare(buildinfo.Semver(latest), buildinfo.Semver(env.Version)) > 0
}

// newer is the stored release when it is still newer than the running version (an Instance
// upgraded since the check stops announcing it) and the check is on; empty otherwise.
func newer(env Environment, stored *string) string {
	if stored == nil || !checksReleases(env) || !isNewer(env, *stored) {
		return ""
	}
	return *stored
}

// LatestRelease is the cached result of the Release check: a stable release newer than the
// running version, or empty (as before the first start made the row). It asks nobody and only
// reads, so the metrics scrape that calls it writes nothing.
func (m *Releases) LatestRelease(ctx context.Context) (string, error) {
	row, err := m.ent.InstanceState.Get(ctx, stateID)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return newer(m.env, row.LatestRelease), nil
}

// recordRelease stores the newest release the Release check found, with the check time, only
// when the check runs and latest is a stable release strictly newer than the running version, and
// reports whether it stored one that differs from the one stored before.
func (m *Releases) recordRelease(ctx context.Context, latest string) (bool, error) {
	if !checksReleases(m.env) || !isNewer(m.env, latest) {
		return false, nil
	}
	row, err := ensureRow(ctx, m.ent)
	if err != nil {
		return false, err
	}
	err = m.ent.InstanceState.UpdateOneID(stateID).SetLatestRelease(latest).SetLatestReleaseCheckedAt(m.now()).Exec(ctx)
	return row.LatestRelease == nil || *row.LatestRelease != latest, err
}
