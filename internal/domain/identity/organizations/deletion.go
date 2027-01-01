package organizations

import (
	"context"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organization"
	"github.com/getsphericon/sphericon/ent/organizationdeletionblock"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/holdbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The deletion of an Organization (ADR 0411) and what holds it back.
//
// The Organization's row is the one point its deletion is serialized on with whatever puts
// something into it or counts what is in it. HoldIn takes it shared: the creation and the restore of
// a Workspace, the placing step, and an outside service's writes. ClaimIn takes it alone: the
// deletion, and a Deactivation everywhere, which must see every Workspace there is. It is taken after
// the advisory locks (of Workspaces, of the Owners and then of the home) and before the rows of
// Workspaces, roles, tokens, Memberships and Invitations.

var (
	// ErrNotDeletable refuses the deletion on an Instance that has one Organization (selfhosted).
	ErrNotDeletable = validation.Conflict("organizations: the Organization of this installation is not deleted", i18n.ErrorsOrganizationNotDeletable)
	// ErrLiveWorkspaces refuses the deletion while a Workspace is live, and names them.
	ErrLiveWorkspaces = validation.Conflict("organizations: the Organization has live Workspaces", i18n.ErrorsOrganizationHasLiveWorkspaces)
	// ErrDeletionBlocked refuses the deletion while an outside service holds it back, and says why.
	ErrDeletionBlocked = validation.Conflict("organizations: the deletion of the Organization is blocked", i18n.ErrorsOrganizationDeletionBlocked)
	// ErrBlockActionURL refuses a deletion block's link that is not an absolute https URL.
	ErrBlockActionURL = validation.RefuseField(fieldname.ActionURL, "organizations: a deletion block's link must be an absolute https URL", i18n.ErrorsHoldActionUrlInvalid)
)

var _ = db.Declare(
	db.Fault("organizationdeletionblock_organization_id_key", "a block is read and written with its Organization claimed"),
)

// HoldIn holds the live Organization id against its deletion until the transaction tx ends:
// ErrNotFound for one that is deleted or does not exist.
func (m *Module) HoldIn(ctx context.Context, tx events.InTx, id int64) error {
	return m.lockRowIn(ctx, tx, id, sql.LockShare)
}

// ClaimIn is HoldIn that no other holder shares: it waits for them, and they wait for it.
func (m *Module) ClaimIn(ctx context.Context, tx events.InTx, id int64) error {
	return m.lockRowIn(ctx, tx, id, sql.LockNoKeyUpdate)
}

// lockRowIn locks the row of the live Organization id. The condition is read again after a wait,
// so one deleted meanwhile is not found. Neither strength stands in the way of a new row that
// refers to the Organization.
func (m *Module) lockRowIn(ctx context.Context, tx events.InTx, id int64, strength sql.LockStrength) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	_, err = u.Organization.Query().
		Where(organization.ID(id), organization.DeletedAtIsNil()).
		ForUpdate(func(o *sql.LockOptions) { o.Strength = strength }).
		Only(ctx)
	if ent.IsNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock organization %d: %w", id, err)
	}
	return nil
}

// HoldOfIn is HoldIn of the Organization of the Workspace workspaceID, which has one.
func (m *Module) HoldOfIn(ctx context.Context, tx *ent.Client, workspaceID int64) error {
	ws, err := tx.Workspace.Get(ctx, workspaceID)
	if err != nil {
		return err
	}
	return m.HoldIn(ctx, tx, lo.FromPtr(ws.OrganizationID))
}

// Deletable reports whether an Organization of this Instance can be deleted: a selfhosted one has
// one Organization, which stays.
func (m *Module) Deletable() bool { return m.mode.SaaS() }

// UnerasedIn are the Workspaces of the Organization that are not erased, the oldest first, read on
// the transaction tx.
func (m *Module) UnerasedIn(ctx context.Context, tx events.InTx, organizationID int64) ([]*ent.Workspace, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	return u.Workspace.Query().
		Where(workspace.OrganizationID(organizationID), workspace.ErasedAtIsNil()).
		Order(ent.Asc(workspace.FieldCreatedAt, workspace.FieldID)).
		All(ctx)
}

// DeletionRefusal is why the Organization with the Workspaces and blocks is not deleted now, nil
// when nothing holds it back.
func DeletionRefusal(live []*ent.Workspace, blocks []*ent.OrganizationDeletionBlock) error {
	if len(live) > 0 {
		names := lo.Map(live, func(w *ent.Workspace, _ int) string { return w.Name })
		return ErrLiveWorkspaces.Args(map[string]any{"Names": strings.Join(names, ", ")})
	}
	if len(blocks) > 0 {
		reasons := lo.Map(blocks, func(b *ent.OrganizationDeletionBlock, _ int) string {
			return strings.TrimSpace(b.Message + " " + lo.FromPtr(b.ActionURL))
		})
		return ErrDeletionBlocked.Args(map[string]any{"Reasons": strings.Join(reasons, "; ")})
	}
	return nil
}

// RequireDeletable refuses with ErrNotDeletable where no Organization is deleted (Deletable).
func (m *Module) RequireDeletable() error {
	if !m.Deletable() {
		return ErrNotDeletable
	}
	return nil
}

// DeleteWithInput is what a deletion of an Organization is made with: the moment it is made at, and
// End, which refuses it or ends what else refers to the Organization, in the deletion's transaction.
type DeleteWithInput struct {
	At  time.Time
	End func(events.InTx) error
}

// DeleteWith deletes the caller's Organization, all or nothing. In one transaction it claims the
// Organization (the Owners' lock, then ClaimIn), requires the caller to still be its Owner and runs
// in.End, which refuses the deletion or ends what else refers to the Organization. Then it leaves the
// tombstone: the name is blanked, the roles and deletion blocks go, and the deletion is recorded in
// the Organization audit log.
func (m *Module) DeleteWith(ctx context.Context, c Caller, in DeleteWithInput) error {
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		// An appointment or a handover waits, then the creations and restores of its Workspaces.
		if err := m.LockOwnersIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		if err := m.ClaimIn(ctx, tx, c.OrganizationID); err != nil {
			return err
		}
		if err := m.RequireOwnerIn(ctx, tx, c); err != nil {
			return err
		}
		if err := in.End(tx); err != nil {
			return err
		}
		if _, err := tx.OrganizationRole.Delete().Where(entorganizationrole.OrganizationID(c.OrganizationID)).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.OrganizationDeletionBlock.Delete().Where(organizationdeletionblock.OrganizationID(c.OrganizationID)).Exec(ctx); err != nil {
			return err
		}
		err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
			n, err := tx.Organization.Update().
				Where(organization.ID(c.OrganizationID), organization.DeletedAtIsNil()).
				SetName("").SetDeletedAt(in.At).
				Save(ctx)
			return n == 1, err
		})
		if err != nil {
			return err
		}
		return m.audit.Record(ctx, tx, organizationaudit.RecordInput{
			OrganizationID: c.OrganizationID, Actor: c.Actor, Entry: organizationaudit.Delete(),
		})
	})
}

// DeletionBlockKey names one deletion block: the Organization and the setter's own key.
type DeletionBlockKey struct {
	OrganizationID int64
	Key            string
}

// SetDeletionBlockInput is a deletion block an outside service sets.
type SetDeletionBlockInput struct {
	DeletionBlockKey

	Message string
	// ActionURL is where the block can be resolved; nil for none.
	ActionURL *string
}

func (in SetDeletionBlockInput) check() error {
	if err := validation.MinLength(fieldname.Key, in.Key, 1); err != nil {
		return err
	}
	if err := validation.Length(fieldname.Message, in.Message, holdbounds.MessageMinLength, holdbounds.MessageMaxLength); err != nil {
		return err
	}
	if in.ActionURL == nil {
		return nil
	}
	if err := validation.MaxLength(fieldname.ActionURL, *in.ActionURL, holdbounds.ActionURLMaxLength); err != nil {
		return err
	}
	if !validation.AbsoluteHTTPS(*in.ActionURL) {
		return ErrBlockActionURL
	}
	return nil
}

// SetDeletionBlock sets the block under in.Key on the Organization, or restates it: while it is
// there the Organization is not deleted. ErrNotFound when there is no such Organization. Core
// calls it nowhere: an Edition does, from its own endpoints.
func (m *Module) SetDeletionBlock(ctx context.Context, in SetDeletionBlockInput) error {
	if err := in.check(); err != nil {
		return err
	}
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		if err := m.ClaimIn(ctx, tx, in.OrganizationID); err != nil {
			return err
		}
		update := tx.OrganizationDeletionBlock.Update().
			Where(blockOf(in.DeletionBlockKey)...).
			SetMessage(in.Message)
		optional.Set(in.ActionURL, update.SetActionURL)
		n, err := update.Save(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return tx.OrganizationDeletionBlock.Create().
				SetOrganizationID(in.OrganizationID).SetKey(in.Key).
				SetMessage(in.Message).SetNillableActionURL(in.ActionURL).
				Exec(ctx)
		}
		if in.ActionURL != nil {
			return nil
		}
		return tx.OrganizationDeletionBlock.Update().Where(blockOf(in.DeletionBlockKey)...).ClearActionURL().Exec(ctx)
	})
}

// ClearDeletionBlock removes the block under in.Key. Clearing a missing one succeeds and changes
// nothing.
func (m *Module) ClearDeletionBlock(ctx context.Context, in DeletionBlockKey) error {
	return m.bus.WithinTx(ctx, func(tx *ent.Client) error {
		_, err := tx.OrganizationDeletionBlock.Delete().Where(blockOf(in)...).Exec(ctx)
		return err
	})
}

// DeletionBlocks are the deletion blocks of the Organization, by key.
func (m *Module) DeletionBlocks(ctx context.Context, organizationID int64) ([]*ent.OrganizationDeletionBlock, error) {
	return blocksOf(ctx, m.unscoped, organizationID)
}

// DeletionBlocksIn is DeletionBlocks on the transaction tx.
func (m *Module) DeletionBlocksIn(ctx context.Context, tx events.InTx, organizationID int64) ([]*ent.OrganizationDeletionBlock, error) {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	return blocksOf(ctx, u, organizationID)
}

// blockOf is the one block in names.
func blockOf(in DeletionBlockKey) []predicate.OrganizationDeletionBlock {
	return []predicate.OrganizationDeletionBlock{
		organizationdeletionblock.OrganizationID(in.OrganizationID), organizationdeletionblock.Key(in.Key),
	}
}

func blocksOf(ctx context.Context, u *scoped.Unscoped, organizationID int64) ([]*ent.OrganizationDeletionBlock, error) {
	return u.OrganizationDeletionBlock.Query().
		Where(organizationdeletionblock.OrganizationID(organizationID)).
		Order(organizationdeletionblock.ByKey()).
		All(ctx)
}
