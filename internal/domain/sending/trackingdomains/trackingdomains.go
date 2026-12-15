// Package trackingdomains is the module for a Workspace's Tracking domains (ADR 0038, ADR 0071):
// a host of the Workspace's own, a CNAME to the Instance's edge, on which the links of its mail and
// the first-party tracker are served. /site and /api are thin adapters over it.
//
// A Workspace uses one host at a time (the current one), may have a replacement that takes over once
// it serves, and keeps retired hosts serving what was sent and installed on them until their CNAME
// leaves the edge or the Owner forgets them. Set, Remove, Verify and the job's Recheck are the only
// ways in; the rotation state and the serving state each move through a lifecycle table (ADR 0046) whose write is a
// compare-and-swap.
//
// It holds the raw client for the job's side only: Due lists the verified hosts of every Workspace,
// and Recheck takes the scope of the Workspace its job names. Every write goes through the
// Workspace's scope. The resolver, the probe client and the clock are injected, so nothing here reads the
// network or the wall clock by itself.
package trackingdomains

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/qmuntal/stateless"
	"github.com/samber/lo"
	"golang.org/x/net/publicsuffix"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackinghostchanges"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/trackingdomainbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
)

// The refusals of the module, one per meaning.
var (
	// ErrOff means the Instance offers no Tracking domains (no CNAME target is configured).
	ErrOff = validation.NotFound("trackingdomains: the instance offers no tracking domains", i18n.ErrorsTrackingDomainsOff)
	// ErrNotFound means no Tracking domain of that id is in the Workspace.
	ErrNotFound = validation.NotFound("trackingdomains: tracking domain not found", i18n.ErrorsTrackingDomainNotFound)
	// ErrInvalidHost means the host is not a name below a registrable domain.
	ErrInvalidHost = validation.RefuseField(fieldname.Host, "trackingdomains: not a valid host", i18n.ErrorsTrackingDomainInvalid)
	// ErrOwnHost means the host is one of the Instance's own.
	ErrOwnHost = validation.RefuseField(fieldname.Host, "trackingdomains: the host is the instance's own", i18n.ErrorsTrackingDomainOwnHost)
)

// errHostTaken means another Workspace verified the host first: a verified host serves one
// Workspace. It never leaves the module: a check that meets it records ReasonHostTaken on the row
// and keeps its state, which is what a caller sees.
var errHostTaken = errors.New("trackingdomains: another workspace holds the host")

// The unique constraints of the Tracking domains (ADR 0106). A verified host serves one Workspace,
// and another Workspace's check that meets it is refused. The Workspace's own hosts and roles are
// changed only under the Workspace lock (Set, Remove and a check), each after reading the rows it
// changes, so no client can break their constraints.
var constraints = db.Declare(
	db.Refusal("trackingdomain_host", errHostTaken),
	db.Fault("trackingdomain_workspace_id_host", "a host is added under the Workspace lock, after the Workspace's hosts are read"),
	db.Fault("trackingdomain_workspace_id_rotation_state",
		"the current and replacement roles are moved under the Workspace lock, after the Workspace's hosts are read"),
)

// CNAMELookup resolves the canonical name of a host. net.Resolver.LookupCNAME satisfies
// it; a host with no CNAME answers itself or a not-found error.
type CNAMELookup func(ctx context.Context, host string) (string, error)

// Doer is the HTTP client the probe uses: the SSRF-guarded one in production.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Checker proves a host: its CNAME reaches Target, its TXT record OwnershipName(host) carries the
// row's ownership token (ADR 0173), and with HTTP set the HTTPS probe answers ProbeValue(Secret,
// host). Without HTTP no host ever becomes serving.
type Checker struct {
	Lookup CNAMELookup
	TXT    domainname.TXTLookup
	Target string
	HTTP   Doer
	Secret string
}

// Config is what the module needs besides its collaborators. A nil Checker turns the feature off.
type Config struct {
	Checker *Checker
	// OwnHosts are the Instance's own hosts (the app, the tracker), never a Tracking domain.
	OwnHosts []string
	// Now is the Instance clock (app.Clock). Required.
	Now func() time.Time
}

// Module holds the shared collaborators; it is stateless otherwise.
type Module struct {
	client   *ent.Unscoped
	bus      *events.Bus
	check    *Checker
	ownHosts []string
	now      func() time.Time
}

func New(client *ent.Unscoped, bus *events.Bus, cfg Config) *Module {
	now := cfg.Now
	if now == nil {
		panic("trackingdomains: Config.Now is required: the module reads the Instance clock")
	}
	own := make([]string, 0, len(cfg.OwnHosts)+1)
	for _, h := range append(slices.Clone(cfg.OwnHosts), targetOf(cfg.Checker)) {
		if h = normalize(h); h != "" {
			own = append(own, h)
		}
	}
	return &Module{client: client, bus: bus, check: cfg.Checker, ownHosts: own, now: now}
}

func targetOf(c *Checker) string {
	if c == nil {
		return ""
	}
	return c.Target
}

// Target is the edge host a Tracking domain's CNAME points at, empty while the feature is off.
func (m *Module) Target() string { return targetOf(m.check) }

// Record is the CNAME a Tracking domain's host needs: Host points at Target.
type Record struct {
	Host   string
	Target string
}

// record is the CNAME to publish for the Tracking domain.
func (m *Module) record(d *ent.TrackingDomain) Record {
	return Record{Host: d.Host, Target: m.Target()}
}

// OwnershipRecord is the TXT record a Tracking domain's host publishes to show it is this
// Workspace's (ADR 0173): Value at Host.
type OwnershipRecord struct {
	Host  string
	Value string
}

// ownershipRecord is the TXT record to publish for the Tracking domain.
func (m *Module) ownershipRecord(d *ent.TrackingDomain) OwnershipRecord {
	return OwnershipRecord{Host: OwnershipName(d.Host), Value: ownershipValue(d.OwnershipToken)}
}

// View is a Tracking domain as its readers see it: the row and the records its owner publishes
// for it, the CNAME and the ownership TXT.
type View struct {
	Domain          *ent.TrackingDomain
	Record          Record
	OwnershipRecord OwnershipRecord
}

// view is the View of d.
func (m *Module) view(d *ent.TrackingDomain) View {
	return View{Domain: d, Record: m.record(d), OwnershipRecord: m.ownershipRecord(d)}
}

// OwnershipName is the name of the TXT record that names the Workspace a host is: a label of its
// own below the host, so it stands beside the host's CNAME, which no other record may.
func OwnershipName(host string) string { return "_sphericon-tracking." + normalize(host) }

func ownershipValue(token string) string { return "sphericon-tracking=" + token }

// newOwnershipToken is a Tracking domain's ownership token: 20 random bytes, lower-case base32,
// which a DNS provider keeps as it is.
func newOwnershipToken() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b)
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
}

// List returns the Workspace's Tracking domains: the current one, the replacement, then the
// retired ones, each group by id.
func (m *Module) List(ctx context.Context, s *ent.Scoped) ([]View, error) {
	rows, err := s.TrackingDomain().Query().Order(ent.Asc(trackingdomain.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(rows, func(a, b *ent.TrackingDomain) int {
		return rotationRank(a.RotationState) - rotationRank(b.RotationState)
	})
	return lo.Map(rows, func(d *ent.TrackingDomain, _ int) View { return m.view(d) }), nil
}

func rotationRank(r trackingdomain.RotationState) int {
	switch r {
	case trackingdomain.RotationStateCurrent:
		return 0
	case trackingdomain.RotationStateReplacement:
		return 1
	default:
		return 2
	}
}

// Get returns the Workspace's Tracking domain with the id; an unknown id is ErrNotFound.
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (View, error) {
	row, err := m.get(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return m.view(row), nil
}

// get is the row of the Tracking domain with the id.
func (m *Module) get(ctx context.Context, s *ent.Scoped, id int64) (*ent.TrackingDomain, error) {
	row, err := s.TrackingDomain().Get(ctx, id)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// ServingHost is the host the Workspace's new mail and snippet are built on: the current Tracking
// domain while it serves, "" otherwise (the Instance's hosts are used then), and always "" while the
// Instance offers no Tracking domains.
func (m *Module) ServingHost(ctx context.Context, s *ent.Scoped) (string, error) {
	if m.check == nil {
		return "", nil
	}
	row, err := s.TrackingDomain().Query().
		Where(trackingdomain.RotationStateEQ(trackingdomain.RotationStateCurrent), trackingdomain.ServingStateEQ(trackingdomain.ServingStateServing)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.Host, nil
}

// ServingHosts is ServingHost of every Workspace in workspaceIDs at once, by Workspace id, read in one
// query: a list of a User's Workspaces costs what one Workspace costs. A Workspace with no serving
// host is absent, and so is every one while the Instance offers no Tracking domains.
func (m *Module) ServingHosts(ctx context.Context, workspaceIDs []int64) (map[int64]string, error) {
	hosts := map[int64]string{}
	if m.check == nil || len(workspaceIDs) == 0 {
		return hosts, nil
	}
	rows, err := m.client.TrackingDomain.Query().
		Where(
			trackingdomain.WorkspaceIDIn(workspaceIDs...),
			trackingdomain.RotationStateEQ(trackingdomain.RotationStateCurrent), trackingdomain.ServingStateEQ(trackingdomain.ServingStateServing),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		hosts[row.WorkspaceID] = row.Host
	}
	return hosts, nil
}

// HostWorkspace is the id of the Workspace a host is served for (ADR 0038): a Tracking domain whose
// DNS is verified (trackinghostchanges.Serving, in any rotation state: a retired host still serves what was
// sent on it), of a live Workspace. It reads the Instance-wide host index before any scope exists:
// the host gate of the public listener and the edge's on-demand TLS question ask it. It is 0, with
// a nil error, for a host that is served for none; the partial unique index makes a served host one
// row.
func (m *Module) HostWorkspace(ctx context.Context, host string) (int64, error) {
	host = normalize(host)
	if host == "" {
		return 0, nil
	}
	row, err := m.client.TrackingDomain.Query().
		Where(trackingdomain.Host(host), trackinghostchanges.Serving(), trackingdomain.HasWorkspaceWith(workspaces.Live())).
		Only(ctx)
	if ent.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return row.WorkspaceID, nil
}

// CanonicalHost validates raw as a Tracking domain host and returns its canonical form: lower
// case, IDN as punycode, below a registrable domain (never the apex, where a CNAME cannot sit).
func CanonicalHost(raw string) (string, bool) {
	host, ok := domainname.Normalize(raw)
	if !ok {
		return "", false
	}
	apex, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil || apex == host {
		return "", false
	}
	return host, true
}

// Set makes host the Workspace's Tracking domain (ADR 0071). With no current host it becomes the
// current one. While the current host serves it becomes the replacement, discarding a pending one,
// and takes over once it serves. When the current host does not serve, the new one replaces it at
// once (the old one is retired when it ever served, deleted otherwise). A host the Workspace
// already uses is returned as it is; a retired one is brought back in the same way as a new one,
// keeping its state, so a host that still serves takes over at once. It returns the row of host.
// The host is read trimmed: spaces alone are no host.
func (m *Module) Set(ctx context.Context, s *ent.Scoped, raw string) (View, error) {
	row, err := m.set(ctx, s, raw)
	if err != nil {
		return View{}, err
	}
	return m.view(row), nil
}

// set is Set before the row becomes a View.
func (m *Module) set(ctx context.Context, s *ent.Scoped, raw string) (*ent.TrackingDomain, error) {
	if m.check == nil {
		return nil, ErrOff
	}
	raw = strings.TrimSpace(raw)
	if err := validation.MinLength("host", raw, trackingdomainbounds.HostMinLength); err != nil {
		return nil, err
	}
	host, ok := CanonicalHost(raw)
	if !ok {
		return nil, ErrInvalidHost
	}
	if slices.Contains(m.ownHosts, host) {
		return nil, ErrOwnHost
	}
	var row, promoted *ent.TrackingDomain
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := wl.Scope()
		rows, err := ts.TrackingDomain().Query().All(ctx)
		if err != nil {
			return err
		}
		cur, rep := byRotationState(rows, trackingdomain.RotationStateCurrent), byRotationState(rows, trackingdomain.RotationStateReplacement)
		existing := byHost(rows, host)
		if existing != nil && existing.RotationState != trackingdomain.RotationStateRetired {
			row = existing
			return nil
		}
		if rep != nil {
			if err := ts.TrackingDomain().DeleteOneID(rep.ID).Exec(ctx); err != nil {
				return err
			}
		}
		rotation := trackingdomain.RotationStateCurrent
		switch {
		case cur != nil && cur.ServingState == trackingdomain.ServingStateServing:
			rotation = trackingdomain.RotationStateReplacement
		case cur != nil:
			if err := m.stepDown(ctx, ts, cur); err != nil {
				return err
			}
		}
		if existing != nil {
			if err := rotationMachine(ts, existing).FireCtx(ctx, rotation); err != nil {
				return err
			}
		} else if err := ts.TrackingDomain().Create().SetHost(host).SetServingState(trackingdomain.ServingStatePending).SetRotationState(rotation).SetOwnershipToken(newOwnershipToken()).Exec(ctx); err != nil {
			return err
		}
		row, err = ts.TrackingDomain().Query().Where(trackingdomain.Host(host)).Only(ctx)
		if err != nil {
			return err
		}
		if rotation == trackingdomain.RotationStateReplacement && row.ServingState == trackingdomain.ServingStateServing {
			// A retired host brought back that still serves takes over at once.
			promoted, err = m.promote(ctx, ts, pub, row)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if promoted != nil {
		return promoted, nil
	}
	return row, nil
}

// Remove takes the Tracking domain out by its rotation state: the current one stops being used (retired when
// it served, deleted otherwise) and a pending replacement becomes current; a replacement is
// cancelled; a retired host is forgotten, so links sent on it stop working. An unknown id is
// ErrNotFound.
func (m *Module) Remove(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		row, err := m.get(ctx, ts, id)
		if err != nil {
			return err
		}
		if row.RotationState != trackingdomain.RotationStateCurrent {
			return ts.TrackingDomain().DeleteOneID(id).Exec(ctx)
		}
		if err := m.stepDown(ctx, ts, row); err != nil {
			return err
		}
		rep, err := ts.TrackingDomain().Query().Where(trackingdomain.RotationStateEQ(trackingdomain.RotationStateReplacement)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return rotationMachine(ts, rep).FireCtx(ctx, trackingdomain.RotationStateCurrent)
	})
}

// stepDown takes a current host out of use: retired when it served and is still verified, so the
// links sent on it keep working, deleted otherwise.
func (m *Module) stepDown(ctx context.Context, ts *ent.Scoped, row *ent.TrackingDomain) error {
	if row.ServedAt != nil && trackinghostchanges.Serves(row) {
		return rotationMachine(ts, row).FireCtx(ctx, trackingdomain.RotationStateRetired)
	}
	return ts.TrackingDomain().DeleteOneID(row.ID).Exec(ctx)
}

// promote makes a serving replacement the current host, stepping the current one down, and returns
// the new current row. Replacing a current host publishes sendingevents.TrackingDomainReplaced on pub,
// which tells the Owners.
func (m *Module) promote(ctx context.Context, ts *ent.Scoped, pub events.Publisher, rep *ent.TrackingDomain) (*ent.TrackingDomain, error) {
	replaced, err := ts.TrackingDomain().Query().Where(trackingdomain.RotationStateEQ(trackingdomain.RotationStateCurrent)).Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}
	if replaced != nil {
		if err := m.stepDown(ctx, ts, replaced); err != nil {
			return nil, err
		}
	}
	if err := rotationMachine(ts, rep).FireCtx(ctx, trackingdomain.RotationStateCurrent); err != nil {
		return nil, err
	}
	now, err := ts.TrackingDomain().Get(ctx, rep.ID)
	if err != nil || replaced == nil {
		return now, err
	}
	return now, pub.Publish(ctx, &sendingevents.TrackingDomainReplaced{
		WorkspaceID: now.WorkspaceID, TrackingDomainID: now.ID, Host: now.Host, Old: replaced.Host,
	})
}

// Verify checks the Workspace's Tracking domain now, as the recheck job does, and returns it as
// the check left it (a retired host whose CNAME is gone is ErrNotFound afterwards).
func (m *Module) Verify(ctx context.Context, s *ent.Scoped, id int64) (View, error) {
	if m.check == nil {
		return View{}, ErrOff
	}
	row, err := m.get(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	if err := m.checkRow(ctx, s, row); err != nil {
		return View{}, err
	}
	return m.Get(ctx, s, id)
}

// Recheck is the job's check of one Tracking domain by id, read through the scope of the Workspace
// the job names. A row gone meanwhile, or another Workspace's, is no error.
func (m *Module) Recheck(ctx context.Context, s *ent.Scoped, id int64) error {
	if m.check == nil {
		return nil
	}
	row, err := s.TrackingDomain().Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return m.checkRow(ctx, s, row)
}

// Due returns up to limit Tracking domains whose host is verified, retired ones included, so a host
// that stops answering is demoted, and a retired one whose CNAME left is dropped, over successive
// ticks: least-recently-checked first, never-checked ones before the rest (plain ascending order
// would put NULLs last in Postgres). A pending host is checked only when its Owner asks. Each row
// holds only its id and its Workspace (the check job names both).
func (m *Module) Due(ctx context.Context, limit int) ([]*ent.TrackingDomain, error) {
	return m.client.TrackingDomain.Query().Where(trackinghostchanges.Serving()).
		Order(trackingdomain.ByCheckedAt(sql.OrderAsc(), sql.OrderNullsFirst())).
		Limit(limit).
		Select(trackingdomain.FieldID, trackingdomain.FieldWorkspaceID).
		All(ctx)
}

// checkRow re-checks one host and stores the outcome. A retired host is checked by DNS alone:
// gone, it is deleted and the Owners are told. A current or replacement host moves through the
// states (ADR 0038); a replacement that reaches serving takes over. A stale answer (the row moved
// meanwhile) and a host another Workspace holds are not errors: retrying cannot change them.
func (m *Module) checkRow(ctx context.Context, s *ent.Scoped, row *ent.TrackingDomain) error {
	if row.RotationState == trackingdomain.RotationStateRetired {
		return m.checkRetired(ctx, s, row)
	}
	next, err := m.check.next(ctx, row)
	if err != nil {
		return err
	}
	moves, err := lifecycle.Decide(ctx, func(write lifecycle.Write[trackingdomain.ServingState]) *stateless.StateMachine {
		return servingTable(row, lifecycle.Storage[trackingdomain.ServingState]{Write: write})
	}, next)
	if err != nil {
		return err
	}
	now := m.now()
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := wl.Scope()
		if !moves {
			return ts.TrackingDomain().UpdateOneID(row.ID).SetCheckedAt(now).ClearReason().Exec(ctx)
		}
		if err := constraints.Write(ctx, ts, func() error { return servingMachine(ts, row, now).FireCtx(ctx, next) }); err != nil {
			return err
		}
		if err := pub.Publish(ctx, &sendingevents.TrackingDomainChanged{
			WorkspaceID: row.WorkspaceID, TrackingDomainID: row.ID, Host: row.Host,
			From: string(row.ServingState), To: string(next),
			Regressed: row.RotationState == trackingdomain.RotationStateCurrent && servingRank(next) < servingRank(row.ServingState),
		}); err != nil {
			return err
		}
		if row.RotationState != trackingdomain.RotationStateReplacement || next != trackingdomain.ServingStateServing {
			return nil
		}
		_, err := m.promote(ctx, ts, pub, row)
		return err
	})
	switch {
	case errors.Is(err, errHostTaken):
		// Another Workspace verified the host first. Record the check and why, keep the state.
		slog.InfoContext(ctx, "tracking host held by another workspace",
			"tracking_domain_id", row.ID, "workspace_id", row.WorkspaceID, "host", row.Host)
		return s.TrackingDomain().UpdateOneID(row.ID).
			SetCheckedAt(now).SetReason(trackingdomain.ReasonHostTaken).Exec(ctx)
	case errors.Is(err, lifecycle.ErrInvalidTransition), ent.IsNotFound(err):
		// Another check or a person moved the row after this one read it: the answer is stale.
		slog.InfoContext(ctx, "tracking domain changed during the check",
			"tracking_domain_id", row.ID, "workspace_id", row.WorkspaceID, "host", row.Host)
		return nil
	case err != nil:
		return err
	}
	return nil
}

// checkRetired keeps a retired host while its CNAME reaches the edge and its TXT names this
// Workspace, and deletes it once either does not, publishing sendingevents.TrackingDomainRemoved, which
// tells the Owners. A failed probe does not end it: DNS does (ADR 0071, ADR 0173).
func (m *Module) checkRetired(ctx context.Context, s *ent.Scoped, row *ent.TrackingDomain) error {
	ok, err := m.check.held(ctx, row)
	if err != nil {
		return err
	}
	if ok {
		return notFoundIsStale(s.TrackingDomain().UpdateOneID(row.ID).
			Where(trackingdomain.RotationStateEQ(trackingdomain.RotationStateRetired)).SetCheckedAt(m.now()).Exec(ctx))
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		gone, err := ts.TrackingDomain().Delete().
			Where(trackingdomain.ID(row.ID), trackingdomain.RotationStateEQ(trackingdomain.RotationStateRetired)).Exec(ctx)
		if err != nil || gone == 0 {
			return err
		}
		return pub.Publish(ctx, &sendingevents.TrackingDomainRemoved{WorkspaceID: row.WorkspaceID, TrackingDomainID: row.ID, Host: row.Host})
	})
}

// notFoundIsStale drops ent's not-found of a conditional write: the row moved meanwhile.
func notFoundIsStale(err error) error {
	if ent.IsNotFound(err) {
		return nil
	}
	return err
}

// next is the state live DNS and the probe give a host: pending without the CNAME at Target or
// without the row's ownership TXT, dns_verified with both, serving once the probe passes. Without an
// HTTP client nothing is promoted past what the row has. A resolver failure other than not-found is
// returned, so the row keeps its state.
func (c *Checker) next(ctx context.Context, row *ent.TrackingDomain) (trackingdomain.ServingState, error) {
	ok, err := c.held(ctx, row)
	if err != nil {
		return "", err
	}
	switch {
	case !ok:
		return trackingdomain.ServingStatePending, nil
	case c.HTTP == nil:
		if row.ServingState != trackingdomain.ServingStatePending {
			return row.ServingState, nil
		}
		return trackingdomain.ServingStateDNSVerified, nil
	case c.probe(ctx, row.Host):
		return trackingdomain.ServingStateServing, nil
	default:
		return trackingdomain.ServingStateDNSVerified, nil
	}
}

// probe reports whether https://host/ProbePath answers 200 with the host's ProbeValue.
// Any failure, an error, another status or another body, is a failed probe.
func (c *Checker) probe(ctx context.Context, host string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+host+ProbePath, http.NoBody)
	if err != nil {
		return false
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(body)) == ProbeValue(c.Secret, host)
}

// held reports whether the row's host is this Workspace's at the edge: its CNAME reaches Target and
// its TXT record OwnershipName(host) carries the row's token (ADR 0173). The CNAME alone shows only
// that the host points at the Instance, which every Workspace's claim of it would share.
func (c *Checker) held(ctx context.Context, row *ent.TrackingDomain) (bool, error) {
	ok, err := c.pointsAtTarget(ctx, row.Host)
	if err != nil || !ok {
		return false, err
	}
	return c.owns(ctx, row)
}

// owns reports whether the host's ownership TXT carries the row's token. A missing record is false
// with a nil error; another resolver failure is returned.
func (c *Checker) owns(ctx context.Context, row *ent.TrackingDomain) (bool, error) {
	values, err := c.TXT(ctx, OwnershipName(row.Host))
	if domainname.NotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	want := ownershipValue(row.OwnershipToken)
	return slices.ContainsFunc(values, func(v string) bool { return strings.TrimSpace(v) == want }), nil
}

// pointsAtTarget reports whether host's CNAME resolves to Target. A missing record is
// false with a nil error; so is an answer of the host itself (no CNAME).
func (c *Checker) pointsAtTarget(ctx context.Context, host string) (bool, error) {
	cname, err := c.Lookup(ctx, host)
	if domainname.NotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return normalize(cname) == normalize(c.Target) && normalize(cname) != normalize(host), nil
}

func normalize(host string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
}

// ProbePath is the well-known path a Tracking host serves for the serving check
// (ADR 0038): GET https://<host>/.well-known/sphericon-tracking answers 200 with
// ProbeValue(secret, host) as the plain-text body. The probe succeeds only when the
// body equals the value for the host it asked, so an answer from another host, a
// parked page or a proxy that is not ours does not pass.
const ProbePath = "/.well-known/sphericon-tracking"

// ProbeValue is the body ProbePath answers for host: a hex HMAC-SHA256 of the lowercase
// host under secret (the Instance JWT secret), so it is tied to the host and cannot
// be guessed or copied from another host. Both sides compute it; nothing is stored.
func ProbeValue(secret, host string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("tracking-probe:" + normalize(host)))
	return hex.EncodeToString(mac.Sum(nil))
}

func byRotationState(rows []*ent.TrackingDomain, rotation trackingdomain.RotationState) *ent.TrackingDomain {
	for _, r := range rows {
		if r.RotationState == rotation {
			return r
		}
	}
	return nil
}

func byHost(rows []*ent.TrackingDomain, host string) *ent.TrackingDomain {
	for _, r := range rows {
		if r.Host == host {
			return r
		}
	}
	return nil
}

// servingRank orders the serving states from least to most verified.
func servingRank(s trackingdomain.ServingState) int {
	switch s {
	case trackingdomain.ServingStateServing:
		return 2
	case trackingdomain.ServingStateDNSVerified:
		return 1
	default:
		return 0
	}
}

// servingTable is the serving state's lifecycle (ADR 0046) of row as read, over the write of storage (its
// Read is not called): every state can move to each of the others, and a check that finds the state
// the row has moves nothing. A trigger is the state it moves to. Fire it once.
func servingTable(row *ent.TrackingDomain, storage lifecycle.Storage[trackingdomain.ServingState]) *stateless.StateMachine {
	m, _ := lifecycle.Loaded(row.ServingState, storage.Write)
	states := []trackingdomain.ServingState{trackingdomain.ServingStatePending, trackingdomain.ServingStateDNSVerified, trackingdomain.ServingStateServing}
	for _, from := range states {
		cfg := m.Configure(from)
		for _, to := range states {
			if to == from {
				cfg.Ignore(to)
			} else {
				cfg.Permit(to, to)
			}
		}
	}
	return m
}

// servingMachine is servingTable written through ts: a compare-and-swap from the state the check read,
// which stamps served_at the first time the host serves.
func servingMachine(ts *ent.Scoped, row *ent.TrackingDomain, now time.Time) *stateless.StateMachine {
	return servingTable(row, lifecycle.Storage[trackingdomain.ServingState]{
		Write: func(ctx context.Context, from, to trackingdomain.ServingState) (bool, error) {
			upd := ts.TrackingDomain().Update().
				Where(trackingdomain.ID(row.ID), trackingdomain.ServingStateEQ(from), trackingdomain.RotationStateEQ(row.RotationState)).
				SetCheckedAt(now).ClearReason().SetServingState(to).SetServingStateChangedAt(now)
			if to == trackingdomain.ServingStateServing && row.ServedAt == nil {
				upd.SetServedAt(now)
			}
			n, err := upd.Save(ctx)
			return n == 1, err
		},
	})
}

// rotationMachine is the rotation state's lifecycle (ADR 0046, ADR 0071). A trigger is the rotation state it moves to: a
// current host is retired, a replacement becomes current, and a retired host is brought back as
// current or replacement. Deleting a row is not a move.
func rotationMachine(ts *ent.Scoped, row *ent.TrackingDomain) *stateless.StateMachine {
	m := lifecycle.New(lifecycle.Storage[trackingdomain.RotationState]{
		Read: func(context.Context) (trackingdomain.RotationState, error) { return row.RotationState, nil },
		Write: func(ctx context.Context, from, to trackingdomain.RotationState) (bool, error) {
			n, err := ts.TrackingDomain().Update().
				Where(trackingdomain.ID(row.ID), trackingdomain.RotationStateEQ(from)).
				SetRotationState(to).Save(ctx)
			return n == 1, err
		},
	})
	m.Configure(trackingdomain.RotationStateCurrent).Permit(trackingdomain.RotationStateRetired, trackingdomain.RotationStateRetired)
	m.Configure(trackingdomain.RotationStateReplacement).Permit(trackingdomain.RotationStateCurrent, trackingdomain.RotationStateCurrent)
	m.Configure(trackingdomain.RotationStateRetired).
		Permit(trackingdomain.RotationStateCurrent, trackingdomain.RotationStateCurrent).
		Permit(trackingdomain.RotationStateReplacement, trackingdomain.RotationStateReplacement)
	return m
}
