// Package contactmerge coordinates one deliberate, previewed Contact merge (ADR 0128).
package contactmerge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts/contactsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking/engagementtrackingunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reachbackunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Choice takes the other Contact's key only where selected or missing on the survivor.
type Choice struct {
	OtherID                             int64
	TakeEmail, TakePhone, TakeSubjectID bool
}

// Confirmation binds a Member's choices to the preview they saw.
type Confirmation struct {
	Choice Choice
	Token  string
	UserID int64
}

// Preview lists the effects that require the Member's confirmation.
type Preview struct {
	Token                                 string
	DroppedKeys                           []string
	Refusals                              []Refusal
	EndingEnrollments                     []int64
	Events, Orders, Messages, Enrollments int
}

// Owners are the modules whose operations a merge needs.
type Owners struct {
	Orders      *orders.Module
	Results     *workspaceresults.Module
	Contacts    *contacts.Module
	Users       *users.Module
	Sources     *contactsources.Module
	OptOuts     *unsubscribes.Module
	Tracking    *engagementtracking.Module
	Automations *automations.Module
	Deliveries  *businesseventdeliveries.Module
	Messages    *outboundmessages.Module
	Analytics   *analyticsstore.Module
}

// UseCase locks, previews and applies a merge in one transaction.
type UseCase struct {
	stamps    *consentstamps.Module
	evidence  *engagementtrackingunchecked.Module
	reachBack *reachbackunchecked.Module
	bus       *events.Bus
	locks     *contactlock.Module
	contacts  *contactsunchecked.Module
	owners    Owners
	history   []move
	now       func() time.Time
}

// New builds the steps that run under the Contact locks.
func New(bus *events.Bus, owners Owners, now func() time.Time) *UseCase {
	return &UseCase{
		stamps: consentstamps.New(), evidence: engagementtrackingunchecked.New(),
		bus: bus, locks: contactlock.New(), contacts: contactsunchecked.New(owners.Contacts),
		owners: owners, history: history(bus, owners, now), now: now,
		reachBack: reachbackunchecked.New(bus.Registry(), reachbackunchecked.Owners{
			OutboundMessages: owners.Messages, Automations: owners.Automations, Orders: owners.Orders, Results: owners.Results, Sources: owners.Sources,
		}, now),
	}
}

var (
	ErrContactNotFound = validation.NotFound("merge: contact not found", i18n.ErrorsContactNotFound)
	ErrInvalidPair     = validation.Refuse("merge: choose different contacts", i18n.ErrorsContactMergePair)
	ErrTwoUsers        = validation.Refuse("merge: the contacts stand for two users", i18n.ErrorsContactMergeUsers)
	ErrChanged         = validation.Conflict("merge: preview is out of date", i18n.ErrorsContactMergeChanged)
)

type plan struct {
	dropped map[channels.Channel]string
	preview Preview
	pair    contactsunchecked.Merge
	runs    *automations.EnrollmentMerge
	copies  []copyRefusal
}

// Preview does no writes. Confirmation rebuilds this same plan under the locks.
func (u *UseCase) Preview(ctx context.Context, s *scoped.Scoped, id int64, in Choice) (Preview, error) {
	var out Preview
	err := u.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		p, err := u.plan(ctx, ts, id, in)
		if err == nil {
			out = p.preview
		}
		return err
	})
	return out, err
}

// Merge refuses a changed preview and otherwise records just one System event. It takes the Workspace lock
// before those of the Contacts, as an import does: a job that reads Contacts and writes them under that lock
// (connectionsubscribers.Settle) would pass over one that the merge moves between the two.
func (u *UseCase) Merge(ctx context.Context, s *scoped.Scoped, id int64, in Confirmation) error {
	return u.bus.WithinWorkspaceLockTx(ctx, s, func(lock *scoped.WorkspaceLocked) error {
		ts := lock.Scope()
		p, err := u.lockedPlan(ctx, ts, id, in.Choice)
		if err != nil {
			return err
		}
		if in.Token != p.preview.Token {
			return ErrChanged
		}
		if err := u.copyRefusals(ctx, ts, p); err != nil {
			return err
		}
		if err := u.evidence.MergeIn(ctx, ts, engagementtrackingunchecked.MergeInput{From: in.Choice.OtherID, To: id, Dropped: p.dropped}); err != nil {
			return err
		}
		if err := u.owners.Automations.MergeIn(ctx, ts, p.runs); err != nil {
			return err
		}
		for _, step := range u.history {
			if err := step(ctx, ts, in.Choice.OtherID, id); err != nil {
				return err
			}
		}
		if err := u.contacts.MergeIn(ctx, ts, p.pair); err != nil {
			return err
		}
		if err := u.owners.Analytics.RecordMergedContact(ctx, ts, in.Choice.OtherID); err != nil {
			return err
		}
		return u.bus.PublishIn(ctx, ts, &contactevents.ContactMerged{WorkspaceID: ts.WorkspaceID(), ContactID: id, MergedContactID: in.Choice.OtherID, UserID: in.UserID, DroppedKeys: p.preview.DroppedKeys})
	})
}

func (u *UseCase) plan(ctx context.Context, s *scoped.Scoped, id int64, in Choice) (*plan, error) {
	if id == in.OtherID {
		return nil, ErrInvalidPair
	}
	// FOR UPDATE waits for referencing rows too, so no new history can be lost on delete.
	a, err := u.locks.LockForErasure(ctx, s, min(id, in.OtherID))
	if ent.IsNotFound(err) {
		return nil, ErrContactNotFound
	}
	if err != nil {
		return nil, err
	}
	b, err := u.locks.LockForErasure(ctx, s, max(id, in.OtherID))
	if ent.IsNotFound(err) {
		return nil, ErrContactNotFound
	}
	if err != nil {
		return nil, err
	}
	if a.Contact().ID != id {
		a, b = b, a
	}
	// A Contact refers to one User (ADR 0231), and a Workspace holds one Contact of each.
	if a.Contact().UserID != nil && b.Contact().UserID != nil {
		return nil, ErrTwoUsers
	}
	p := &plan{pair: contactsunchecked.Merge{Survivor: a.Contact(), Other: b.Contact(), TakeEmail: in.TakeEmail, TakePhone: in.TakePhone, TakeSubjectID: in.TakeSubjectID}}
	p.runs, err = u.owners.Automations.PlanMerge(ctx, s, b, a)
	if err != nil {
		return nil, err
	}
	v := &p.preview
	v.EndingEnrollments = p.runs.Ending
	v.Enrollments = p.runs.Count
	v.DroppedKeys = []string{}
	v.Refusals = []Refusal{}
	if v.Events, err = s.Event().Query().Where(event.ContactID(in.OtherID)).Count(ctx); err != nil {
		return nil, err
	}
	if v.Orders, err = s.Order().Query().Where(order.ContactID(in.OtherID)).Count(ctx); err != nil {
		return nil, err
	}
	if v.Messages, err = s.OutboundMessage().Query().Where(outboundmessage.ContactID(in.OtherID)).Count(ctx); err != nil {
		return nil, err
	}
	if err := u.destinations(ctx, s, p); err != nil {
		return nil, err
	}
	// A token is valid only for this pair, these choices, both revisions and the displayed effects.
	data, err := json.Marshal([]any{id, in, a.Contact().Revision, b.Contact().Revision, v})
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	v.Token = hex.EncodeToString(sum[:])
	return p, nil
}
