// Package knownhosts owns the Workspace's Known hosts (ADR 0132): the hosts it sent to in a send a
// person confirmed. A Broadcast's Schedule or Send, or an Automation's or a Rule's Publish, by a
// User in their session confirms the hosts its messages and HTTP calls reach, in its own
// transaction; anything a token or an Agent connection did confirms none, so an agent
// cannot make its own host familiar. The review of a send marks every other host new, but the
// Workspace's own hosts, which count as known without a row: its Sending and Tracking domains, the
// hosts its uploaded pictures are served from and the Instance host.
package knownhosts

import (
	"context"
	"fmt"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/knownhost"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

// The unique constraint of the Known hosts: a confirmation inserts ON CONFLICT on it.
var _ = db.Declare(
	db.Fault("knownhost_workspace_id_host",
		"a confirmation inserts ON CONFLICT DO NOTHING on it: a host confirmed again keeps its first row"),
)

// Module is the Known hosts module. It holds no state but the Instance's own hosts.
type Module struct {
	// own is the hosts every Workspace knows, normalized: the Instance host, the link host and the media host.
	own []string
}

// New builds the module over the Instance's own origins, whose hosts every Workspace knows: the
// origins of SPHERICON_APP_URL and SPHERICON_LINK_URL, and that of SPHERICON_MEDIA_URL when it is set.
func New(own ...origin.Origin) *Module {
	return &Module{own: lo.Map(own, func(o origin.Origin, _ int) string { return contenthosts.Normalize(o.Host()) })}
}

// Reviewed is a host a message reaches as its review shows it: New when the Workspace does not know
// it. A URL whose host is decided per recipient is never new: no host of it is known yet.
type Reviewed struct {
	contenthosts.Host

	New bool
}

// Confirm makes the hosts known to the scoped Workspace, in the transaction of the send that
// confirms them, when the scope's actor is a User in their session: their User is recorded with
// each host first confirmed. Any other actor (a Personal token, an Agent connection, the Workspace's API
// token, a job) confirms nothing. A host already known keeps its row, and a URL decided per
// recipient has no host to confirm.
func (m *Module) Confirm(ctx context.Context, s *scoped.Scoped, hosts []contenthosts.Host) error {
	actor := s.Actor()
	if actor.Kind != scoped.ActorUser || actor.Credential.Kind != scoped.CredentialSession {
		return nil
	}
	names := named(hosts)
	if len(names) == 0 {
		return nil
	}
	userID, err := actor.RowID()
	if err != nil {
		return fmt.Errorf("knownhosts: the confirming user: %w", err)
	}
	rows := lo.Map(names, func(h string, _ int) *scoped.KnownHostScopedCreate {
		return s.KnownHost().Create().SetHost(h).SetUserID(userID)
	})
	err = s.KnownHost().CreateBulk(rows...).
		OnConflictColumns(knownhost.FieldWorkspaceID, knownhost.FieldHost).DoNothing().
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("knownhosts: confirm the hosts: %w", err)
	}
	return nil
}

// Review marks each of the hosts new unless the scoped Workspace knows it: a Known host, one of
// its Sending or Tracking domains, or one of the Instance's own hosts. Hosts compare exactly, so a subdomain of a known host is new.
func (m *Module) Review(ctx context.Context, s *scoped.Scoped, hosts []contenthosts.Host) ([]Reviewed, error) {
	names := named(hosts)
	known := map[string]bool{}
	if len(names) > 0 {
		var err error
		if known, err = m.known(ctx, s, names); err != nil {
			return nil, err
		}
	}
	return lo.Map(hosts, func(h contenthosts.Host, _ int) Reviewed {
		return Reviewed{Host: h, New: !h.PerRecipient && !known[h.Host]}
	}), nil
}

// known is the set of names the scoped Workspace knows.
func (m *Module) known(ctx context.Context, s *scoped.Scoped, names []string) (map[string]bool, error) {
	confirmed, err := s.KnownHost().Query().Where(knownhost.HostIn(names...)).Select(knownhost.FieldHost).Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("knownhosts: read the known hosts: %w", err)
	}
	sending, err := s.SendingDomain().Query().Select(sendingdomain.FieldDomain).Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("knownhosts: read the sending domains: %w", err)
	}
	tracking, err := s.TrackingDomain().Query().Select(trackingdomain.FieldHost).Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("knownhosts: read the tracking domains: %w", err)
	}
	registered := lo.Map(append(sending, tracking...), func(h string, _ int) string { return contenthosts.Normalize(h) })
	return lo.SliceToMap(slices.Concat(confirmed, registered, m.own), func(h string) (string, bool) { return h, true }), nil
}

// named is the names of the hosts, without the URLs decided per recipient.
func named(hosts []contenthosts.Host) []string {
	return lo.FilterMap(hosts, func(h contenthosts.Host, _ int) (string, bool) { return h.Host, !h.PerRecipient && h.Host != "" })
}
