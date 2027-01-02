// Package workspacesunchecked holds the workspaces module's unchecked operations (ADR 0110), the
// methods of its Module, which each importer builds in its own constructor: the
// restore and the erase of the deletion cycle, which need a Membership that holds the delete
// Permission and every owner's rows removed, and the edit of the name and the postal address,
// whose clearing needs no marketing email armed (ADR 0156), and the confirmation email, whose From
// must belong to a verified Sending domain. Their checks are the use cases'
// (internal/usecase/workspaceview, which restores and edits one, and
// internal/usecase/workspacedeletion); only
// a use case may import this package. The workspaces module does not import it; it declares the
// cycle's table (workspaces.DeletionCycle), whose restore and erase moves are written here.
package workspacesunchecked

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
)

// Module is the workspaces module's unchecked operations, which date their moves by the clock it
// is built with and record their Audit entries in the transaction of the bus they are given.
type Module struct {
	bus *events.Bus
	now func() time.Time
}

// New builds the unchecked operations over the bus, whose transaction a move that records an Audit
// entry joins (events.Bus.RecordAuditIn), on the Instance clock now.
func New(bus *events.Bus, now func() time.Time) *Module { return &Module{bus: bus, now: now} }

// Edit is the rename of the Workspace of a locked scope and, when it carries one, the change of its
// postal address, opened on the row and written by ApplyEdit once the use case's check holds:
// clearing a stored address is refused while marketing email is armed (ADR 0156), which the Removal
// check above identity finds, so the use case asks ClearsPostalAddress first.
type Edit struct {
	revision      *int64
	name          string
	postalAddress patch.Field[postaladdress.Address]
	clears        bool
	// timezone is the zone the edit sets; empty keeps the stored one.
	timezone string
}

// EditInput is the edit made on Revision (ADR 0119): the Name, the PostalAddress, which is kept,
// set or cleared, and the Timezone, an IANA zone name that is kept while empty (ADR 0057).
type EditInput struct {
	Revision      *int64
	Name          string
	PostalAddress patch.Field[postaladdress.Address]
	Timezone      string
}

// EditIn opens the edit under the Workspace lock l: in.Name is held to the name rule
// (validation.Name), and a supplied address is checked against its country. An address equal to
// the one stored is the form's read sent back (ADR 0206): it is kept as it is and not checked
// again, so a rename saves an address a newer layout of its country would refuse.
func (m *Module) EditIn(ctx context.Context, l *scoped.WorkspaceLocked, in EditInput) (*Edit, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	stored, err := l.Scope().Workspace(ctx)
	if err != nil {
		return nil, err
	}
	e := &Edit{revision: in.Revision, name: name, postalAddress: in.PostalAddress}
	if in.Timezone != "" {
		// A zone equal to the stored one is the form's read sent back: it changes nothing.
		if err := workspaces.CheckZone(in.Timezone); err != nil {
			return nil, err
		}
		if in.Timezone != timezone.Name(stored.Timezone) {
			e.timezone = in.Timezone
		}
	}
	if a, ok := in.PostalAddress.Get(); ok {
		if current := workspaces.PostalAddress(stored); current != nil && *current == a {
			e.postalAddress = patch.Keep[postaladdress.Address]()
		} else {
			normalized, err := postaladdress.Normalize(a)
			if err != nil {
				return nil, err
			}
			e.postalAddress = patch.Set(normalized)
		}
	}
	if in.PostalAddress.IsClear() {
		e.clears = workspaces.HasPostalAddress(stored)
	}
	return e, nil
}

// ClearsPostalAddress reports whether the edit takes away the address the Workspace has. Saving an
// empty one over none clears nothing.
func (e *Edit) ClearsPostalAddress() bool { return e.clears }

// ChangesTimezone reports whether the edit sets a zone other than the stored one, which takes the
// Permission workspace:timezone beside the one of the edit.
func (e *Edit) ChangesTimezone() bool { return e.timezone != "" }

// ApplyEdit writes the edit e, opened under the Workspace lock l, through the scope's tenant edit
// and returns the Workspace as it now reads: workspaces.ErrRevisionChanged when the Workspace has
// moved past the revision, nothing written for an edit that changes nothing, and a change recorded
// as a `workspace.update` Audit entry of the scope's actor (ADR 0022).
func (m *Module) ApplyEdit(ctx context.Context, l *scoped.WorkspaceLocked, e *Edit) (*ent.Workspace, error) {
	upd := l.Scope().EditWorkspaceAt(e.revision).Refusing(workspaces.ErrNotFound, workspaces.ErrRevisionChanged).SetName(e.name)
	if e.timezone != "" {
		upd.SetTimezone(e.timezone)
	}
	if e.postalAddress.Changes() {
		address, _ := e.postalAddress.Get()
		setOrClear(&address.Country, upd.SetPostalCountry, upd.ClearPostalCountry)
		setOrClear(&address.Line1, upd.SetPostalLine1, upd.ClearPostalLine1)
		setOrClear(&address.Line2, upd.SetPostalLine2, upd.ClearPostalLine2)
		setOrClear(&address.Line3, upd.SetPostalLine3, upd.ClearPostalLine3)
		setOrClear(&address.Sublocality, upd.SetPostalSublocality, upd.ClearPostalSublocality)
		setOrClear(&address.Locality, upd.SetPostalLocality, upd.ClearPostalLocality)
		setOrClear(&address.Region, upd.SetPostalRegion, upd.ClearPostalRegion)
		setOrClear(&address.PostalCode, upd.SetPostalPostalCode, upd.ClearPostalPostalCode)
	}
	return upd.Save(ctx)
}

// Deletion is an opened deletion of a Workspace. The transaction holds its row against a
// concurrent selection of that Workspace as the Instance activity destination.
type Deletion struct {
	workspace *ent.Workspace
}

// DeletionIn opens a deletion. The typed name is the frontend's confirmation, never the server's
// (ADR 0330). Non-key updates such as discard remain compatible with foreign-key checks for Event
// writes.
func (*Module) DeletionIn(ctx context.Context, tx *ent.Client, id int64) (*Deletion, error) {
	ws, err := tx.Workspace.Query().Where(workspace.ID(id)).
		ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).Only(ctx)
	if err != nil {
		return nil, err
	}
	return &Deletion{workspace: ws}, nil
}

// ApplyDeletion moves the Workspace into pending deletion and records its Audit entry. A repeated
// deletion leaves its original discard time intact.
func (m *Module) ApplyDeletion(ctx context.Context, tx *ent.Client, d *Deletion, actor events.Actor) (*ent.Workspace, error) {
	ws := d.workspace
	now := m.now()
	if err := workspaces.DeletionCycle(ws, now, cycleStorage(tx.Workspace, ws.ID, now)).FireCtx(ctx, workspaces.TriggerDelete); err != nil {
		return nil, err
	}
	if workspaces.DeletionStateOf(ws) != workspaces.StateActive {
		return ws, nil
	}
	deleted, err := tx.Workspace.Get(ctx, ws.ID)
	if err != nil {
		return nil, err
	}
	diff := map[string]any{workspaces.DiffDeleted: events.Change(false, true)}
	if err := m.bus.RecordAuditIn(ctx, tx, events.WorkspaceAudit(ws, actor, auditaction.WorkspaceDelete, diff)); err != nil {
		return nil, err
	}
	return deleted, nil
}

// RestoreIn moves the Workspace id from pending deletion back to active inside tx, a transaction
// of the bus, only while it is inside its deletion window now, records it as the `workspace.restore`
// Audit entry of actor, the restoring User, and returns the Workspace as it now reads. One past
// it or already erased is workspaces.ErrNotRestorable, which the cycle names (ADR 0208); one no
// longer deleted, which a concurrent restore leaves, is a bare lifecycle.ErrInvalidTransition.
// Nothing changes then. The row is read under a lock, so an erase that runs meanwhile waits for
// the restore or is read as erased, and its refusal is named rather than lost as a race.
func (m *Module) RestoreIn(ctx context.Context, tx *ent.Client, id int64, actor events.Actor) (*ent.Workspace, error) {
	before, err := tx.Workspace.Query().Where(workspace.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, err
	}
	now := m.now()
	if err := workspaces.DeletionCycle(before, now, cycleStorage(tx.Workspace, id, now)).FireCtx(ctx, workspaces.TriggerRestore); err != nil {
		return nil, err
	}
	ws, err := tx.Workspace.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	diff := map[string]any{workspaces.DiffDeleted: events.Change(true, false)}
	if err := m.bus.RecordAuditIn(ctx, tx, events.WorkspaceAudit(ws, actor, auditaction.WorkspaceRestore, diff)); err != nil {
		return nil, err
	}
	return ws, nil
}

// EndWindowsIn ends, inside tx, the deletion window of every Workspace of the Organization that is
// still in it now: each is due for erasure at once and can no longer be restored (ADR 0411). It is
// for the deletion of the Organization, which has claimed it, so that none is restored meanwhile.
// The moment the window is counted from moves back with it: the Audit log keeps when the Workspace
// was deleted.
func (m *Module) EndWindowsIn(ctx context.Context, tx events.InTx, organizationID int64) error {
	u, err := m.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	now := m.now()
	inside, err := u.Workspace.Query().
		Where(workspace.OrganizationID(organizationID), workspaces.InsideDeletionWindow(now)).
		Order(ent.Asc(workspace.FieldID)).
		All(ctx)
	if err != nil {
		return err
	}
	for _, ws := range inside {
		if err := workspaces.DeletionCycle(ws, now, cycleStorage(u.Workspace, ws.ID, now)).FireCtx(ctx, workspaces.TriggerEndWindow); err != nil {
			return err
		}
	}
	return nil
}

// TombstoneIn moves the Workspace id from pending deletion to erased inside tx, only once it is
// past its deletion window now: it writes the tombstone and erased_at in one conditional
// update, and reports whether it did. One still inside its window is refused
// (lifecycle.ErrInvalidTransition) and nothing changes. One not pending deletion (never deleted,
// restored, or erased already) is its no-op: it reports false with no error (ADR 0145). The
// caller has removed what the Workspace owned.
func (m *Module) TombstoneIn(ctx context.Context, tx *ent.Client, id int64) (bool, error) {
	before, err := tx.Workspace.Get(ctx, id)
	if err != nil {
		return false, err
	}
	now := m.now()
	err = workspaces.DeletionCycle(before, now, cycleStorage(tx.Workspace, id, now)).FireCtx(ctx, workspaces.TriggerErase)
	if !errors.Is(err, lifecycle.ErrInvalidTransition) {
		return err == nil, err
	}
	// The move was not permitted or lost its compare-and-swap, so the state is read again: a
	// Workspace another writer moved meanwhile, as a restore that wrote first, is no longer
	// pending, and one still pending was kept by the window.
	after, err := tx.Workspace.Get(ctx, id)
	switch {
	case err != nil:
		return false, err
	case workspaces.DeletionStateOf(after) == workspaces.StatePendingDeletion:
		return false, fmt.Errorf("%w: workspace %d is inside its deletion window", lifecycle.ErrInvalidTransition, id)
	default:
		return false, nil
	}
}

// cycleStorage is the cycle's storage over c for Workspace id at now:
// one conditional UPDATE whose WHERE is the state read and the window, which fences a race between
// the restore and the erase job.
func cycleStorage(c *ent.WorkspaceClient, id int64, now time.Time) lifecycle.Storage[workspaces.DeletionState] {
	return lifecycle.Storage[workspaces.DeletionState]{
		Write: func(ctx context.Context, was, to workspaces.DeletionState) (bool, error) {
			u := c.Update().Where(workspace.ID(id), workspaces.InDeletionState(was))
			switch {
			case was == workspaces.StatePendingDeletion && to == workspaces.StatePendingDeletion:
				u.Where(workspaces.InsideDeletionWindow(now)).SetDiscardedAt(workspaces.EndedWindow(now))
			case was == workspaces.StateActive && to == workspaces.StatePendingDeletion:
				u.SetDiscardedAt(now)
			case was == workspaces.StatePendingDeletion && to == workspaces.StateActive:
				u.Where(workspaces.InsideDeletionWindow(now)).ClearDiscardedAt()
			case was == workspaces.StatePendingDeletion && to == workspaces.StateErased:
				u.Where(workspaces.PastDeletionWindow(now)).SetErasedAt(now)
				forgetCustomer(u)
			default:
				return false, fmt.Errorf("workspaces: no move from %s to %s", was, to)
			}
			n, err := u.Save(ctx)
			return n == 1, err
		},
	}
}

// forgetCustomer makes u's row the tombstone of an erased Workspace: nothing that identifies the
// Workspace stays, so every column that holds a customer's text or setting is cleared, or set back to
// what a new Workspace starts with, and the collect key is a fresh one that opens nothing. The moments
// of what happened to the Workspace and what Staff set on it stay; the reason of a suspension is text
// that can name the customer and goes. TestTheTombstoneClassifiesEveryColumn names each column as
// kept or cleared, so a new one is classified.
func forgetCustomer(u *ent.WorkspaceUpdate) {
	u.SetName("").
		SetCollectKey(credentials.GenerateCollectKey()).
		SetRequireVerifiedAddress(workspaces.NewRequireVerifiedAddress).ClearVerifiedAddressRuleHeldBackAt().
		ClearConsentStatedBy().
		ClearConfirmationFromEmail().ClearConfirmationFromName().ClearConfirmationSubject().ClearConfirmationIntro().
		ClearConfirmationButtonLabel().ClearConfirmationClosing().
		ClearPostalCountry().ClearPostalLine1().ClearPostalLine2().ClearPostalLine3().
		ClearPostalSublocality().ClearPostalLocality().ClearPostalRegion().ClearPostalPostalCode().
		ClearRetentionDays().
		ClearTimezone().
		SetEngagementTrackingDefault(trackingdecision.Track).
		ClearAuthoritativeOrderFeeds().
		ClearReportingCurrency().
		SetAttributionWindowDays(workspaces.NewAttributionWindowDays).
		ClearAdWindowDays().
		ClearVisitorRetention().
		SetDomainJoinEnabled(false).ClearDomainJoinOpenerID().SetDomainJoinNotify(false).
		SetRequireTrackerConsent(false).
		SetLinkIdentityEnabled(false).SetLinkIdentityHosts([]string{}).
		SetExcludedReferrers([]string{}).
		ClearSecondFactorRequiredAt().
		ClearSuspensionReason()
}

// SetVerifiedAddressRule sets whether marketing email goes only to a Verified address (ADR 0428), an edit
// made on revision as every edit of its settings is (ADR 0119). It verifies no address. The use case checks
// first, under the Workspace lock, that no live On-site form needs a confirmation email that is not set up.
// Whichever way it is set, the person has decided, so the mark of the upgrade that left it off goes.
func (m *Module) SetVerifiedAddressRule(ctx context.Context, l *scoped.WorkspaceLocked, revision *int64, required bool) (*ent.Workspace, error) {
	return l.Scope().EditWorkspaceAt(revision).Refusing(workspaces.ErrNotFound, workspaces.ErrRevisionChanged).
		SetRequireVerifiedAddress(required).ClearVerifiedAddressRuleHeldBackAt().Save(ctx)
}

// ConfirmationEmail is a save of the confirmation email's settings, opened on its input with the
// From held to the rule of an address (validation.ParseEmail: in its Email case, a single bare
// address). The use case checks that From against the Workspace's verified Sending domains, which
// sending says and identity cannot ask, then SetConfirmationEmail writes it.
type ConfirmationEmail struct {
	in   workspaces.SetConfirmationEmailInput
	from emailaddress.Address
}

// OpenConfirmationEmail opens the save of in: a From that is blank or no address is refused on
// fromEmail.
func OpenConfirmationEmail(in workspaces.SetConfirmationEmailInput) (*ConfirmationEmail, error) {
	from, err := validation.ParseEmail(fieldname.FromEmail, in.FromEmail)
	if err != nil {
		return nil, err
	}
	return &ConfirmationEmail{in: in, from: from}, nil
}

// From is the From address the save writes, as the address rule reads it.
func (e *ConfirmationEmail) From() emailaddress.Address { return e.from }

// SetConfirmationEmail writes the save e once the use case has verified its From: any other text
// that is nil or blank goes back to the default.
func (m *Module) SetConfirmationEmail(ctx context.Context, s *scoped.Scoped, e *ConfirmationEmail) (*ent.Workspace, error) {
	in := e.in
	upd := s.EditWorkspaceAt(in.Revision).Refusing(workspaces.ErrNotFound, workspaces.ErrRevisionChanged).SetConfirmationFromEmail(e.from)
	setOrClear(in.FromName, upd.SetConfirmationFromName, upd.ClearConfirmationFromName)
	setOrClear(in.Subject, upd.SetConfirmationSubject, upd.ClearConfirmationSubject)
	setOrClear(in.Intro, upd.SetConfirmationIntro, upd.ClearConfirmationIntro)
	setOrClear(in.ButtonLabel, upd.SetConfirmationButtonLabel, upd.ClearConfirmationButtonLabel)
	setOrClear(in.Closing, upd.SetConfirmationClosing, upd.ClearConfirmationClosing)
	return upd.Save(ctx)
}

// setOrClear sets a text setting to v trimmed, or clears it to its default when v is nil or blank.
func setOrClear(v *string, set func(string) *scoped.WorkspaceScopedUpdateOne, reset func() *scoped.WorkspaceScopedUpdateOne) {
	if v != nil && strings.TrimSpace(*v) != "" {
		set(strings.TrimSpace(*v))
		return
	}
	reset()
}
