// Package organizationdeletion is the deletion of an Organization (ADR 0411). It spans what refers
// to one, which no module does alone: its Workspaces, its Invitations, its tokens, its Staff holds
// and the Organization itself.
package organizationdeletion

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/infra/events"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// Standing is what a deletion of an Organization would meet now: the live Workspaces and the
// deletion blocks, which refuse it, and the deleted Workspaces not yet erased, which it takes past
// their window.
type Standing struct {
	Live    []*ent.Workspace
	Deleted []*ent.Workspace
	Blocks  []*ent.OrganizationDeletionBlock
}

// Modules are the modules the deletion ends an Organization through.
type Modules struct {
	Organizations *organizations.Module
	Invitations   *invitations.Module
	Holds         *holds.Holds
	Tokens        *organizationtokens.Module
}

// UseCase is the deletion of an Organization over the event bus.
type UseCase struct {
	bus         *events.Bus
	orgs        *organizations.Module
	invitations *invitations.Module
	holds       *holds.Holds
	tokens      *organizationtokens.Module
	unchecked   *workspacesunchecked.Module
	now         func() time.Time
}

// New returns the use case. now is the Instance clock the deletion window is measured on.
func New(bus *events.Bus, m Modules, now func() time.Time) *UseCase {
	return &UseCase{bus: bus, orgs: m.Organizations, invitations: m.Invitations, holds: m.Holds, tokens: m.Tokens, unchecked: workspacesunchecked.New(bus, now), now: now}
}

// Preview is what Delete would meet now, for an Organization Owner of an Instance whose
// Organizations can be deleted. It changes nothing.
func (u *UseCase) Preview(ctx context.Context, c organizations.Caller) (Standing, error) {
	if err := u.require(c); err != nil {
		return Standing{}, err
	}
	var out Standing
	err := u.bus.WithinWorkspaceLocksTx(ctx, nil, func(tx events.InTx) error {
		var err error
		out, err = u.standingIn(ctx, tx, c.OrganizationID)
		return err
	})
	return out, err
}

// Delete deletes the caller's Organization, all or nothing: refused with
// organizations.ErrNotDeletable on a selfhosted Instance, with ErrLiveWorkspaces while a Workspace
// of it is live and with ErrDeletionBlocked while an outside service holds the deletion back. Its
// deleted Workspaces go to erasure at once, its roles, pending Invitations, tokens, holds and
// deletion blocks end, and a tombstone with a blank name stays.
func (u *UseCase) Delete(ctx context.Context, c organizations.Caller) error {
	if err := u.require(c); err != nil {
		return err
	}
	return u.orgs.DeleteWith(ctx, c, organizations.DeleteWithInput{At: u.now(), End: func(tx events.InTx) error {
		standing, err := u.standingIn(ctx, tx, c.OrganizationID)
		if err != nil {
			return err
		}
		if err := organizations.DeletionRefusal(standing.Live, standing.Blocks); err != nil {
			return err
		}
		if err := u.unchecked.EndWindowsIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		// Before the roles: an acceptance in flight is waited for, so the role it gives goes too.
		if err := u.invitations.EndOfOrganizationIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		if err := u.tokens.EndOfOrganizationIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		return u.holds.EndOfOrganizationIn(ctx, tx, c.OrganizationID)
	}})
}

func (u *UseCase) require(c organizations.Caller) error {
	if err := c.Require(orgrole.Owner); err != nil {
		return err
	}
	return u.orgs.RequireDeletable()
}

func (u *UseCase) standingIn(ctx context.Context, tx events.InTx, organizationID int64) (Standing, error) {
	found, err := u.orgs.UnerasedIn(ctx, tx, organizationID)
	if err != nil {
		return Standing{}, err
	}
	blocks, err := u.orgs.DeletionBlocksIn(ctx, tx, organizationID)
	if err != nil {
		return Standing{}, err
	}
	live, deleted := lo.FilterReject(found, func(w *ent.Workspace, _ int) bool { return w.DiscardedAt == nil })
	return Standing{Live: live, Deleted: deleted, Blocks: blocks}, nil
}
