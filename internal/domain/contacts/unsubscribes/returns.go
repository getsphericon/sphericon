package unsubscribes

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Returns lifts standing opt-outs and publishes their return in the same transaction.
type Returns struct {
	bus     *events.Bus
	optOuts *Module
	now     func() time.Time
}

// NewReturns builds the transactional operations for returning to a Sending source.
func NewReturns(bus *events.Bus, optOuts *Module, now func() time.Time) *Returns {
	return &Returns{bus: bus, optOuts: optOuts, now: now}
}

// LiftAPI lifts an API-recorded email opt-out and publishes the return and its audit entry.
func (m *Returns) LiftAPI(ctx context.Context, s *ent.Scoped, in Key) (bool, error) {
	var lifted bool
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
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
		holder, err := contactlock.New().Reference(ctx, ts, contact.EmailEQ(emailaddress.Address(result.Destination)))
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

// PreferenceSourceReturn identifies a recipient's requested return and the information
// the Preference page resolves in the return transaction.
type PreferenceSourceReturn struct {
	Target             linktarget.Unsubscribe
	Source             sendingsource.Source
	Offered            func(context.Context, *ent.Scoped) ([]sendingsource.Source, error)
	ResolveIntegration func(context.Context, *ent.Scoped) (int64, error)
}

// LiftPreference lifts a single source for the Destination's current holder.
func (m *Returns) LiftPreference(ctx context.Context, s *ent.Scoped, in PreferenceSourceReturn, proof destinationproof.Proof) error {
	if !SupportsSourceReturn(in.Target.Channel) || in.Source.IsZero() {
		return ErrPreferenceSourceUnavailable
	}
	at := m.now()
	return m.bus.WithinScopedTx(ctx, events.Ingest(s), func(sc *ent.Scoped, _ events.Publisher) error {
		if err := workspaces.NewErasures().RequirePreferenceWorkspace(ctx, sc); err != nil {
			return err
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
