// Package suspension owns what it means for a Workspace to be suspended, and the notice its Owners
// get, and the platform's other levers over a Workspace's sending that Staff set on its row: the
// abuse exemption (ADR 0026) and the Send cap (ADR 0067). Each change is audited in the
// Workspace's own Audit log. It owns the default Send cap too, the Send cap a new Workspace starts
// with (DefaultSendCap, ADR 0146), whose change the Instance audit log records.
package suspension

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/suspensionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/suspensionactor"
)

// ErrReasonRequired refuses a suspension with no reason, whoever asks for it: the owners are told
// why their sending stopped.
var ErrReasonRequired = validation.RefuseField(fieldname.Reason, "suspension: a suspension needs a reason", i18n.ErrorsSuspensionReasonRequired)

// Actor is who suspends or lifts a suspension (ADR 0026): the automated abuse detector
// (System), the staff member command (CLI) or a platform Staff member, whose real id is kept on
// the internal record while the customer sees only "Sphericon staff".
type Actor struct {
	Kind suspensionactor.Kind
	ID   string // a Staff member's id; empty for System and CLI
}

var (
	System = Actor{Kind: suspensionactor.System}
	CLI    = Actor{Kind: suspensionactor.CLI}
)

// StaffMember is the platform Staff member with this id.
func StaffMember(id int64) Actor {
	return Actor{Kind: suspensionactor.Staff, ID: strconv.FormatInt(id, 10)}
}

func (a Actor) validate() error {
	if err := workspace.SuspendedByKindValidator(a.Kind); err != nil {
		return fmt.Errorf("an actor is required: %w", err)
	}
	if (a.Kind == suspensionactor.Staff) != (a.ID != "") {
		return ErrActorInvalid
	}
	return nil
}

// ErrActorInvalid is an actor that is a Staff member without an id, or another kind with one.
var ErrActorInvalid = validation.Refuse("suspension: only a Staff member actor has an id, and it must have one",
	i18n.ErrorsSuspensionActorInvalid)

// auditActor is the actor of the Audit entry. System is the system actor; the CLI is
// platform staff acting from the server (events.CLIStaff). Customers see both staff member
// kinds only as "Sphericon staff" (ADR 0022).
func (a Actor) auditActor() events.Actor {
	switch a.Kind {
	case suspensionactor.System:
		return events.Actor{Kind: events.ActorSystem}
	case suspensionactor.CLI:
		return events.CLIStaff()
	default:
		return events.Actor{Kind: events.ActorStaff, ID: a.ID}
	}
}

// SuspendInput is who suspends a Workspace and why: the owners are told the reason.
type SuspendInput struct {
	By     Actor
	Reason string
}

// suspend is Suspender.Suspend; an unknown Workspace is an ent NotFound error.
func (s *Suspender) suspend(ctx context.Context, workspaceID int64, in SuspendInput) (bool, error) {
	by := in.By
	reason := strings.TrimSpace(in.Reason)
	if err := by.validate(); err != nil {
		return false, err
	}
	if utf8.RuneCountInString(reason) < suspensionbounds.ReasonMinLength {
		return false, ErrReasonRequired
	}
	changed := false
	err := s.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		ws, err := s.workspaces.ByIDIn(ctx, tx, workspaceID)
		if err != nil {
			return err
		}
		moved, err := s.workspaces.SuspendIn(ctx, tx, workspaceID, workspaces.SuspendInput{Kind: by.Kind, ByID: lo.EmptyableToPtr(by.ID), Reason: reason})
		if err != nil || !moved {
			return err
		}
		changed = true
		if err := recordWorkspaceAudit(ctx, pub, ws, by, events.ActionWorkspaceSuspend,
			map[string]any{diffSuspended: events.Change(false, true), workspace.FieldSuspensionReason: events.Became(reason)}); err != nil {
			return err
		}
		return pub.Publish(ctx, &identityevents.WorkspaceSuspended{WorkspaceID: workspaceID})
	})
	return changed, err
}

// unsuspend is Suspender.Unsuspend; an unknown Workspace is an ent NotFound error.
func (s *Suspender) unsuspend(ctx context.Context, workspaceID int64, by Actor) (bool, error) {
	if err := by.validate(); err != nil {
		return false, err
	}
	changed := false
	err := s.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		ws, err := s.workspaces.ByIDIn(ctx, tx, workspaceID)
		if err != nil {
			return err
		}
		moved, err := s.workspaces.UnsuspendIn(ctx, tx, workspaceID)
		if err != nil || !moved {
			return err
		}
		changed = true
		return recordWorkspaceAudit(ctx, pub, ws, by, events.ActionWorkspaceUnsuspend,
			map[string]any{diffSuspended: events.Change(true, false)})
	})
	return changed, err
}

// SetAbuseExemptInput is who changes a Workspace's abuse exemption, and whether it is exempt.
type SetAbuseExemptInput struct {
	By     Actor
	Exempt bool
}

// SetAbuseExempt exempts a Workspace from the abuse detector, or polices it again
// (ADR 0026), recorded in its Audit log for the actor in.By. It reports whether the flag
// changed. Exemption never blocks a manual suspension.
func (s *Suspender) SetAbuseExempt(ctx context.Context, workspaceID int64, in SetAbuseExemptInput) (bool, error) {
	by, exempt := in.By, in.Exempt
	if err := by.validate(); err != nil {
		return false, fmt.Errorf("set abuse exemption: %w", err)
	}
	action := events.ActionWorkspaceAbuseUnexempt
	if exempt {
		action = events.ActionWorkspaceAbuseExempt
	}
	changed := false
	err := s.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		n, err := s.workspaces.SetAbuseExemptIn(ctx, tx, workspaceID, exempt)
		if err != nil || n == 0 {
			return err
		}
		changed = true
		ws, err := tx.Workspace.Get(ctx, workspaceID)
		if err != nil {
			return err
		}
		return recordWorkspaceAudit(ctx, pub, ws, by, action,
			map[string]any{workspace.FieldAbuseExempt: events.Change(!exempt, exempt)})
	})
	if err != nil {
		return false, fmt.Errorf("set abuse exemption of workspace %d: %w", workspaceID, err)
	}
	return changed, nil
}

// SetSendCapInput is who changes a Workspace's Send cap, and the new one: SendCap messages per
// rolling 24 hours, nil for none.
type SetSendCapInput struct {
	By      Actor
	SendCap *int
}

// SetSendCap sets the Workspace's Send cap to in.SendCap messages per rolling 24 hours, or clears
// it with nil (ADR 0067), recorded as `workspace.send_cap_change` in its Audit log for the actor
// in.By with the old and the new value. It reports whether the value changed: setting the same value or
// clearing a Workspace with none is a no-op. The Send cap is a lever short of a suspension: a spent
// one slows sending (a Deferral), it does not stop it. Whether the Instance has Send caps at all is
// the caller's to check; the Workspace's write refuses a Send cap outside the contract's bounds
// (workspaces.CheckSendCap).
func (s *Suspender) SetSendCap(ctx context.Context, workspaceID int64, in SetSendCapInput) (bool, error) {
	by, sendCap := in.By, in.SendCap
	if err := by.validate(); err != nil {
		return false, fmt.Errorf("set send cap: %w", err)
	}

	changed := false
	err := s.bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		w, err := tx.Workspace.Query().Where(workspace.ID(workspaceID)).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		diff, differs := events.ChangeOf(w.SendCap, sendCap)
		if !differs {
			return nil
		}
		if err := s.workspaces.SetSendCapIn(ctx, tx, workspaceID, sendCap); err != nil {
			return err
		}
		changed = true
		return recordWorkspaceAudit(ctx, pub, w, by, events.ActionWorkspaceSendCapChange,
			map[string]any{workspace.FieldSendCap: diff})
	})
	if err != nil {
		return false, fmt.Errorf("set send cap of workspace %d: %w", workspaceID, err)
	}
	return changed, nil
}

// diffSuspended is the Diff key of a suspension and its lift in the Audit log: whether the Workspace
// is suspended, which no one column holds (its suspension is three).
const diffSuspended = "suspended"

// recordWorkspaceAudit publishes the Audit entry of a change to the sending standing of ws, the
// Workspace as the change read it (its name is what the entry shows).
func recordWorkspaceAudit(ctx context.Context, pub events.Publisher, ws *ent.Workspace, by Actor, action string, diff map[string]any) error {
	return events.RecordAudit(ctx, pub, &events.AuditEntry{
		WorkspaceID: ws.ID,
		Actor:       by.auditActor(),
		Action:      action,
		TargetType:  workspace.Label,
		TargetID:    strconv.FormatInt(ws.ID, 10),
		TargetName:  ws.Name,
		Diff:        diff,
	})
}
