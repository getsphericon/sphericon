package channelstop

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// EmailStop is an opt-out of an email address from a sending source, with the ids of the link it
// was made by for email.unsubscribed to carry: the Contact, the Broadcast, the Automation and the
// Outbound message the link names. An opt-out made by hand or brought by an import names the
// Contact whose address it is, if any, and nothing else.
type EmailStop struct {
	// Destination is the address in its Email case (emailcase.Of).
	Destination, Source string
	// Via is how the person opted out: one of events.UnsubscribedBy*.
	Via string
	// At is when the person opted out (ADR 0154).
	At                                                      time.Time
	ContactID, BroadcastID, AutomationID, OutboundMessageID int64
}

// StopEmail records an email opt-out with its contacts effects: the opt-out; on `everything` the
// address's Confirmation withdrawn, so stale consent never reactivates (ADR 0013), while the
// marketing.confirmed Event stays as proof and a narrower opt-out touches no Confirmation; and
// email.unsubscribed with how and when it was made. It reports whether it wrote a new opt-out. An
// address opted out of the source already changes nothing, so a repeated click records nothing
// twice. An opt-out older than the address's opt-out state (a later return stands, ADR 0154)
// changes nothing and is recorded as contact.consent_superseded for the Contact st names. Run it
// inside the bus transaction s is bound to.
func (m *Module) StopEmail(ctx context.Context, s *ent.Scoped, st EmailStop) (bool, error) {
	change, err := m.unsubs.Add(ctx, s, unsubscribes.OptOut{
		Channel: channels.Email, Destination: st.Destination, Source: st.Source, ContactID: st.ContactID,
		At: consentstamps.At(st.At),
	})
	if err != nil {
		return false, err
	}
	if change.Superseded {
		if st.ContactID == 0 {
			return false, nil
		}
		return false, m.publishSuperseded(ctx, s, []int64{st.ContactID}, &events.ConsentSuperseded{
			Channel: string(channels.Email), Observation: events.ObservationStop, Via: st.Via, ObservedAt: st.At,
		})
	}
	if change.ID == 0 {
		return false, nil
	}
	if st.Source == eligibility.SourceEverything {
		withdrawal := confirmations.WithdrawInput{Channel: channels.Email, Destination: st.Destination, At: consentstamps.At(st.At)}
		if err := m.confirmations.Withdraw(ctx, s, withdrawal); err != nil {
			return false, err
		}
	}
	return true, m.bus.PublishIn(ctx, s, &events.EmailEngagement{
		Action: systemevent.EmailUnsubscribed, WorkspaceID: s.WorkspaceID(), ContactID: st.ContactID,
		Email: st.Destination, BroadcastID: st.BroadcastID, AutomationID: st.AutomationID,
		OutboundMessageID: st.OutboundMessageID, Via: st.Via, ObservedAt: st.At,
	})
}

// EmailUnsubscribe records an email opt-out that reached the Workspace by another route than a
// link in a message (HandStop), with the effects of the link's (StopEmail), in a transaction of its
// own and as the ingest actor, never audited, as the link's are: an opt-out of `everything` or
// `broadcasts`, attributed to the Contact whose address it is. An Automation's source is the
// unsubscribe use case's, which exits its Enrollment. A Workspace being erased records nothing. It
// returns the opt-out, not found when none stands: one older than the address's return changes
// nothing (ADR 0154). Idempotent.
func (m *Module) EmailUnsubscribe(ctx context.Context, s *ent.Scoped, in HandStop) (*ent.Unsubscribe, error) {
	dest, err := unsubscribes.Destination(channels.Email, in.Destination)
	if err != nil {
		return nil, err
	}
	if in.Source != eligibility.SourceEverything && in.Source != eligibility.SourceBroadcasts {
		return nil, fmt.Errorf("channelstop: an email opt-out by another route is of everything or broadcasts, not %q", in.Source)
	}
	st := EmailStop{Destination: dest, Source: in.Source, Via: in.Via, At: in.At}
	if st.At.IsZero() {
		st.At = m.now()
	}
	err = m.bus.WithinScopedTx(ctx, events.Ingest(s), func(ts *ent.Scoped, _ events.Publisher) error {
		ws, err := ts.Workspace(ctx)
		if err != nil || workspaces.DeletionStateOf(ws) == workspaces.StateErased {
			return err
		}
		id, err := ts.Contact().Query().Where(contact.EmailEQ(dest)).FirstID(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fmt.Errorf("find the address's contact: %w", err)
		}
		st.ContactID = id
		_, err = m.StopEmail(ctx, ts, st)
		return err
	})
	if err != nil {
		return nil, err
	}
	return m.unsubs.Get(ctx, s, unsubscribes.Key{Channel: channels.Email, Destination: dest, Source: in.Source})
}
