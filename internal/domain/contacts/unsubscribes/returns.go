package unsubscribes

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Returns lifts standing opt-outs and publishes their return in the same transaction.
type Returns struct {
	optOuts *Module
	now     func() time.Time
}

// NewReturns builds the transactional operations for returning to a Sending source, over the bus of
// optOuts.
func NewReturns(optOuts *Module, now func() time.Time) *Returns {
	return &Returns{optOuts: optOuts, now: now}
}

// LiftAPI lifts an API-recorded email opt-out and publishes the return and its audit entry.
func (m *Returns) LiftAPI(ctx context.Context, s *scoped.Scoped, in Key) (bool, error) {
	var lifted bool
	err := m.optOuts.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		at := m.now()
		result, err := m.optOuts.LiftRecorded(ctx, ts, LiftInput{
			Channel: in.Channel, Destination: in.Destination, Source: in.Source, At: consentorder.At(at),
		})
		if err != nil || !result.Lifted {
			return err
		}
		lifted = true
		// The Contact whose address it is, else the one the opt-out named; a Contact gone by now
		// leaves the return with nobody to name.
		holder, err := m.optOuts.locks.Reference(ctx, ts, contact.EmailEQ(emailaddress.Address(result.Destination)))
		contactID := result.ContactID
		switch {
		case err == nil:
			contactID = holder.ID
		case !ent.IsNotFound(err):
			return fmt.Errorf("find the address's contact: %w", err)
		}
		return m.optOuts.PublishEmailReturn(ctx, ts, EmailReturn{
			ContactID: contactID, Email: result.Destination, Source: in.Source, Via: events.ResubscribedViaAPI,
			ObservedAt: at, LiftedID: result.ID, Actor: s.Actor(),
		})
	})
	return lifted, err
}

// AccountReturn is the return of an email address by the User of the Instance who proved it and
// agreed to the operator's mailings again in their account settings at At (ADR 0231).
type AccountReturn struct {
	Email     emailaddress.Address
	ContactID int64
	At        time.Time
}

// LiftAccountIn lifts the opt-out of everything of the address and publishes the return, in the
// bus transaction ts is bound to. No link proves the address here: the caller has checked that the
// User proved it. A return older than the opt-out state, or with none to lift, changes nothing
// (ADR 0154).
func (m *Returns) LiftAccountIn(ctx context.Context, ts *scoped.Scoped, in AccountReturn) error {
	lift, err := m.optOuts.liftEverything(ctx, ts, channels.Email, in.Email.String(), consentorder.At(in.At))
	if err != nil || !lift.Lifted {
		return err
	}
	return m.optOuts.PublishEmailReturn(ctx, ts, EmailReturn{
		ContactID: in.ContactID, Email: in.Email.String(), Source: sendingsource.Everything(),
		Via: events.ResubscribedViaAccount, ObservedAt: in.At,
	})
}

// PreferenceSourceReturn identifies a recipient's requested return and the information
// the Preference page resolves in the return transaction.
type PreferenceSourceReturn struct {
	Target             linktarget.Unsubscribe
	Source             sendingsource.Source
	Offered            func(context.Context, *scoped.Scoped) ([]sendingsource.Source, error)
	ResolveIntegration func(context.Context, *scoped.Scoped) (int64, error)
}

// LiftPreference lifts a single source for the Destination's current holder.
func (m *Returns) LiftPreference(ctx context.Context, s *scoped.Scoped, in PreferenceSourceReturn, proof destinationproof.Proof) error {
	if !SupportsSourceReturn(in.Target.Channel) || in.Source.IsZero() {
		return ErrPreferenceSourceUnavailable
	}
	at := m.now()
	return m.optOuts.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *scoped.Scoped) error {
		if err := workspaces.NewErasures().RequirePreferenceWorkspace(ctx, sc); err != nil {
			return err
		}
		// Keep a concurrent WhatsApp STOP or START on one side of the offered-source
		// check and the lift, in the same Channel-before-source order as LiftStart.
		switch in.Target.Channel {
		case channels.Email, channels.SMS, channels.Telegram:
		case channels.WhatsApp:
			key := consentstamps.Everything(in.Target.Channel, in.Target.Destination)
			if _, err := m.optOuts.stamps.Hold(ctx, sc, key); err != nil {
				return err
			}
			stopped, err := m.optOuts.OptedOutOfEverything(ctx, sc, in.Target.Channel, in.Target.Destination)
			if err != nil {
				return err
			}
			if stopped {
				return ErrPreferenceSourceUnavailable
			}
		}
		holder, err := NewPreferenceHolders().PreferenceContact(ctx, sc, in.Target)
		if err != nil {
			return err
		}
		if holder == 0 {
			return errPreferenceHolderMissing
		}
		offered, err := in.Offered(ctx, sc)
		if err != nil {
			return err
		}
		return m.optOuts.liftFromPreference(ctx, sc, preferenceReturn{
			Key:     Key{Channel: in.Target.Channel, Destination: in.Target.Destination, Source: in.Source},
			Offered: offered, ContactID: holder, At: at, ResolveIntegration: in.ResolveIntegration,
		}, proof)
	})
}
