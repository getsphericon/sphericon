package holds

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entorganizationhold "github.com/getsphericon/sphericon/ent/organizationhold"
	"github.com/getsphericon/sphericon/ent/predicate"
	entworkspace "github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// organizationTarget is what an Audit entry of an Organization's hold is about: its ids are not
// those of the Workspaces' holds.
const organizationTarget = "organization_hold"

// The verbs of the Audit actions of a hold, as the audited Hold entity records them.
const (
	actionCreate = "hold.create"
	actionUpdate = "hold.update"
	actionDelete = "hold.delete"
)

// SetOnOrganizationInput is a hold a setter sets on an Organization: which one, who acts, as the
// Audit log of each of its Workspaces names them, and the hold.
type SetOnOrganizationInput struct {
	OrganizationID int64
	Actor          events.Actor
	Hold           SetInput
}

// ClearOnOrganizationInput identifies a hold of an Organization and who clears it.
type ClearOnOrganizationInput struct {
	OrganizationID int64
	Actor          events.Actor
	Hold           ClearInput
}

// OrganizationChange is the outcome of setting or clearing a hold of an Organization, as Change is
// of a Workspace's.
type OrganizationChange struct {
	Hold    *ent.OrganizationHold
	Changed bool
}

// SetOnOrganization sets the hold under in.Hold.Key on the Organization, or renews it, as Set does
// for a Workspace and under the same rules. It holds every Workspace of the Organization, one
// created later too. A change is recorded, in the same transaction, in the Audit log of every live
// Workspace of the Organization. organizations.ErrNotFound when there is no such Organization.
func (h *Holds) SetOnOrganization(ctx context.Context, in SetOnOrganizationInput) (OrganizationChange, error) {
	now := h.now()
	hold := in.Hold.Hold
	if err := hold.check(now); err != nil {
		return OrganizationChange{}, err
	}
	if _, err := h.organizations.Get(ctx, in.OrganizationID); err != nil {
		return OrganizationChange{}, err
	}
	start := now.UTC().Truncate(time.Microsecond)
	var change OrganizationChange
	err := h.bus.WithinUnscopedTx(ctx, func(u *ent.Unscoped) error {
		// A deletion in flight is waited for: no hold is left on a tombstone.
		if err := h.organizations.HoldIn(ctx, u, in.OrganizationID); err != nil {
			return err
		}
		// A concurrent first set of the same key inserts nothing; the retry then finds the row
		// and renews it.
		for range 2 {
			existing, err := u.OrganizationHold.Query().
				Where(entorganizationhold.OrganizationID(in.OrganizationID), entorganizationhold.Key(in.Hold.Key), organizationOwnedBy(in.Hold.StaffMemberID)).
				ForUpdate().Only(ctx)
			switch {
			case ent.IsNotFound(err):
				id, err := u.OrganizationHold.Create().
					SetOrganizationID(in.OrganizationID).
					SetCreatedAt(start).SetKey(in.Hold.Key).SetReasonCode(hold.ReasonCode).SetMessage(hold.Message).SetNillableActionURL(hold.ActionURL).
					SetExpiresAt(hold.ExpiresAt).SetSetBy(in.Hold.SetBy).SetNillableStaffMemberID(in.Hold.StaffMemberID).
					OnConflictColumns(entorganizationhold.FieldOrganizationID, entorganizationhold.FieldKey, entorganizationhold.FieldStaffMemberID).DoNothing().
					ID(ctx)
				inserted, err := db.Inserted(err)
				if err != nil {
					return err
				}
				if !inserted {
					continue
				}
				created, err := u.OrganizationHold.Get(ctx, id)
				if err != nil {
					return err
				}
				change = OrganizationChange{Hold: created, Changed: true}
				return h.recordInWorkspaces(ctx, u, organizationAudit{actor: in.Actor, action: actionCreate, after: created})
			case err != nil:
				return err
			}
			if same(Input{ReasonCode: existing.ReasonCode, Message: existing.Message, ActionURL: existing.ActionURL, ExpiresAt: existing.ExpiresAt}, hold) {
				change = OrganizationChange{Hold: existing}
				return nil
			}
			update := u.OrganizationHold.UpdateOneID(existing.ID).
				SetReasonCode(hold.ReasonCode).SetMessage(hold.Message).
				SetExpiresAt(hold.ExpiresAt).SetSetBy(in.Hold.SetBy)
			if !existing.ExpiresAt.After(now) {
				update.SetReactivatedAt(start)
			}
			if hold.ActionURL != nil {
				update.SetActionURL(*hold.ActionURL)
			} else {
				update.ClearActionURL()
			}
			updated, err := update.Save(ctx)
			if err != nil {
				return err
			}
			change = OrganizationChange{Hold: updated, Changed: true}
			return h.recordInWorkspaces(ctx, u, organizationAudit{actor: in.Actor, action: actionUpdate, before: existing, after: updated})
		}
		return errors.New("holds: could not set the organization's hold: it kept changing under us")
	})
	if err != nil {
		return OrganizationChange{}, err
	}
	return change, nil
}

// ClearOnOrganization removes a hold of the Organization that the setter owns, and records it as
// SetOnOrganization does. Clearing a missing hold succeeds and changes nothing. The holds of its
// Workspaces stay.
func (h *Holds) ClearOnOrganization(ctx context.Context, in ClearOnOrganizationInput) (OrganizationChange, error) {
	var change OrganizationChange
	err := h.bus.WithinUnscopedTx(ctx, func(u *ent.Unscoped) error {
		existing, err := u.OrganizationHold.Query().
			Where(entorganizationhold.OrganizationID(in.OrganizationID), entorganizationhold.Key(in.Hold.Key), organizationOwnedBy(in.Hold.StaffMemberID)).
			ForUpdate().Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := u.OrganizationHold.DeleteOneID(existing.ID).Exec(ctx); err != nil {
			return err
		}
		change = OrganizationChange{Hold: existing, Changed: true}
		return h.recordInWorkspaces(ctx, u, organizationAudit{actor: in.Actor, action: actionDelete, before: existing})
	})
	if err != nil {
		return OrganizationChange{}, err
	}
	return change, nil
}

// EndOfOrganizationIn removes, on tx, every hold of the Organization, for its deletion. Nothing is
// recorded: it has no live Workspace whose Audit log would hold an entry.
func (h *Holds) EndOfOrganizationIn(ctx context.Context, tx events.InTx, organizationID int64) error {
	u, err := h.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	_, err = u.OrganizationHold.Delete().Where(entorganizationhold.OrganizationID(organizationID)).Exec(ctx)
	return err
}

// OfOrganization are the active holds of the Organization by key: none without the `staff`
// license.
func (h *Holds) OfOrganization(ctx context.Context, organizationID int64) ([]*ent.OrganizationHold, error) {
	if !h.honoured() {
		return nil, nil
	}
	return h.client.OrganizationHold.Query().
		Where(entorganizationhold.OrganizationID(organizationID), organizationActiveAt(h.now())).
		Order(entorganizationhold.ByKey()).
		All(ctx)
}

// organizationAudit is one change of an Organization's hold to record: before is nil for a set of a
// new one, after for a clear.
type organizationAudit struct {
	actor         events.Actor
	action        string
	before, after *ent.OrganizationHold
}

// recordInWorkspaces writes the Audit entry of a change of an Organization's hold in every live
// Workspace of it, as a hold on the Workspace is recorded.
func (h *Holds) recordInWorkspaces(ctx context.Context, u *ent.Unscoped, change organizationAudit) error {
	before, after := change.before, change.after
	target := lo.CoalesceOrEmpty(after, before)
	workspaces, err := u.Workspace.Query().
		Where(entworkspace.OrganizationID(target.OrganizationID), entworkspace.DiscardedAtIsNil()).
		Order(ent.Asc(entworkspace.FieldID)).
		IDs(ctx)
	if err != nil {
		return err
	}
	var was, is map[string]any
	if before != nil {
		was = auditFields(before)
	}
	if after != nil {
		is = auditFields(after)
	}
	diff := ent.AuditDiff(was, is, map[string]bool{entorganizationhold.FieldStaffMemberID: true})
	for _, id := range workspaces {
		if err := h.bus.RecordAuditIn(ctx, u, &events.AuditEntry{
			WorkspaceID: id,
			Actor:       change.actor,
			Action:      change.action,
			TargetType:  organizationTarget,
			TargetID:    strconv.FormatInt(target.ID, 10),
			TargetName:  target.Key,
			Diff:        diff,
		}); err != nil {
			return err
		}
	}
	return nil
}

// auditFields are the fields of the hold that a Workspace's hold is audited by.
func auditFields(h *ent.OrganizationHold) map[string]any {
	return map[string]any{
		entorganizationhold.FieldKey:           h.Key,
		entorganizationhold.FieldReasonCode:    h.ReasonCode,
		entorganizationhold.FieldMessage:       h.Message,
		entorganizationhold.FieldActionURL:     orNil(h.ActionURL),
		entorganizationhold.FieldReactivatedAt: orNil(h.ReactivatedAt),
		entorganizationhold.FieldExpiresAt:     h.ExpiresAt,
		entorganizationhold.FieldStaffMemberID: orNil(h.StaffMemberID),
		entorganizationhold.FieldSetBy:         h.SetBy,
	}
}

// orNil is the value p points at, nil for none, as the Audit log's diff holds an unset field.
func orNil[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

func organizationOwnedBy(staffMemberID *int64) predicate.OrganizationHold {
	if staffMemberID == nil {
		return entorganizationhold.StaffMemberIDIsNil()
	}
	return entorganizationhold.StaffMemberIDEQ(*staffMemberID)
}
