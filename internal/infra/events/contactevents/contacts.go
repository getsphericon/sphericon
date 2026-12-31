package contactevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// ContactCreated is emitted when a contact is created in a workspace.
type ContactCreated struct {
	WorkspaceID int64  `json:"workspaceId"`
	ContactID   int64  `json:"contactId"`
	Email       string `json:"email"`
	CreatedVia  string `json:"createdVia,omitempty"`
}

func (*ContactCreated) EventName() string  { return systemevent.ContactCreated }
func (*ContactCreated) EventVersion() int  { return 1 }
func (e *ContactCreated) Workspace() int64 { return e.WorkspaceID }
func (e *ContactCreated) Project() events.Projection {
	props := map[string]any{}
	events.SetNonZero(props, "createdVia", e.CreatedVia)
	return events.Projection{Subject: e.Email, Action: systemevent.ContactCreated, Email: e.Email, ContactID: e.ContactID, Properties: props}
}

// ContactErased is emitted once per Erasure (ADR 0021): the PII-free accountability
// record, and the signal the customer's webhook uses to erase downstream copies.
// SubjectID is the Contact's own subject_id, or its sphericon id when it had none. It
// exists only in this message (so the webhook payload carries it): Project() leaves
// it, and any Contact reference or address, off the stored Event. The keys below it
// are for the webhook receiver and stay off the stored Event too.
type ContactErased struct {
	WorkspaceID    int64          `json:"workspaceId"`
	SubjectID      string         `json:"subjectId"`
	IdentifierKind IdentifierKind `json:"identifierKind"`
	RequesterKind  RequesterKind  `json:"requesterKind"`
	RequesterID    int64          `json:"requesterId"`

	// The keys Erasure matched on (ADR 0261), for the webhook receiver: the erased
	// Contact's id (the row is gone, so the id points at nothing), the anonymous devices
	// erased with it (each with its namespace), and SHA-256 (hex) of the lowercased address and of the phone, computed
	// before publishing so no address or phone reaches an event job. Empty when there was none.
	ContactID int64 `json:"contactId,omitempty"`
	// Visitors are the anonymous devices erased with the Contact, each with the namespace its id is in
	// (ADR 0236), resolved with the Erasure, so no event job looks it up.
	Visitors  []visitornamespace.Visitor `json:"visitors,omitempty"`
	EmailHash string                     `json:"emailHash,omitempty"`
	PhoneHash string                     `json:"phoneHash,omitempty"`
}

func (*ContactErased) EventName() string  { return systemevent.ContactErased }
func (*ContactErased) EventVersion() int  { return 1 }
func (e *ContactErased) Workspace() int64 { return e.WorkspaceID }
func (e *ContactErased) Project() events.Projection {
	return events.Projection{Action: systemevent.ContactErased, Properties: map[string]any{
		"identifierKind": string(e.IdentifierKind),
		"requesterKind":  string(e.RequesterKind),
		"requesterId":    e.RequesterID,
	}}
}

// EmailConfirmed is emitted when an email address confirms its subscription
// (double opt-in, ADR 0013). It is the immutable source of truth for the
// confirmation — the derived Confirmation row is the read-model — and carries the
// GDPR Art. 7 proof: when, how (provenance), and the confirming IP. Publishing it
// also lets a welcome Automation trigger on email.confirmed. SMS consent has its own
// event, SmsConfirmed. Grandfathered (ADR 0013) and carried (ADR 0274) confirmations use a
// Backfill envelope so they remain history.
type EmailConfirmed struct {
	ObservedAt  time.Time               `json:"observedAt,omitzero"`
	WorkspaceID int64                   `json:"workspaceId"`
	ContactID   int64                   `json:"contactId,omitempty"`
	Email       string                  `json:"email"`
	Provenance  provenance.Confirmation `json:"provenance"`
	IP          string                  `json:"ip,omitempty"` // confirming client IP (double_opt_in only)
	// Via is the change that brought a carried Confirmation (CarriedByAddressChange, ADR 0274).
	Via string `json:"via,omitempty"`
	// Wording, Source and Brand are the evidence of an imported Confirmation (ADR 0077, ADR 0138):
	// the wording the person was shown, where it was collected and the brand.
	Wording string `json:"wording,omitempty"`
	Source  string `json:"source,omitempty"`
	Brand   string `json:"brand,omitempty"`
	// Form is read only by the synchronous report subscriber.
	Form *linktarget.ConfirmationForm `json:"-"`
	// Captured says the link was read in a Captured message (ADR 0058). Published as history.
	Captured bool `json:"captured,omitempty"`
}

func (*EmailConfirmed) EventName() string  { return systemevent.EmailConfirmed }
func (*EmailConfirmed) EventVersion() int  { return 1 }
func (e *EmailConfirmed) Workspace() int64 { return e.WorkspaceID }
func (e *EmailConfirmed) Project() events.Projection {
	props := map[string]any{}
	events.SetNonZero(props, "provenance", e.Provenance)
	events.SetNonZero(props, "ip", e.IP)
	events.SetNonZero(props, events.ViaProperty, e.Via)
	events.SetNonZero(props, "wording", e.Wording)
	events.SetNonZero(props, "source", e.Source)
	events.SetNonZero(props, "brand", e.Brand)
	events.SetNonZero(props, events.CapturedProperty, e.Captured)
	return events.Projection{Subject: e.Email, Action: systemevent.EmailConfirmed, Email: e.Email, OccurredAt: e.ObservedAt, Properties: props, ContactID: e.ContactID, Captured: e.Captured}
}

// EmailVerified is emitted when a Contact's email address becomes a Verified address (ADR 0428),
// and also lets a welcome Automation trigger on email.verified. An address verified already, a
// stronger proof of it included, records nothing, and neither does a click in a Captured message
// (ADR 0058). It says nothing of consent: that is EmailConfirmed.
type EmailVerified struct {
	WorkspaceID int64                `json:"workspaceId"`
	ContactID   int64                `json:"contactId"`
	Email       string               `json:"email"`
	Via         emailverifiedvia.Via `json:"via"`
}

func (*EmailVerified) EventName() string  { return systemevent.EmailVerified }
func (*EmailVerified) EventVersion() int  { return 1 }
func (e *EmailVerified) Workspace() int64 { return e.WorkspaceID }
func (e *EmailVerified) Project() events.Projection {
	props := map[string]any{events.ViaProperty: string(e.Via)}
	return events.Projection{Subject: e.Email, Action: systemevent.EmailVerified, Email: e.Email, ContactID: e.ContactID, Properties: props}
}

// SmsConfirmed is emitted when a phone number's SMS Confirmation is recorded (ADR 0077): consent
// the Workspace collected outside sphericon, relayed with its evidence (imported), or a START the
// person texted (keyword). As email.confirmed is on email, it is the immutable proof the
// Confirmation row is derived from: when, how (provenance), and for an imported one the wording
// the person was shown, its source and the brand.
type SmsConfirmed struct {
	ObservedAt time.Time `json:"observedAt,omitzero"`
	// LiftedRefusal is present when a keyword established the proof.
	LiftedRefusal *bool `json:"liftedRefusal,omitempty"`
	WorkspaceID   int64 `json:"workspaceId"`
	// ContactID is the Contact whose phone the number is, 0 when no Contact has it.
	ContactID int64 `json:"contactId,omitempty"`
	// Phone is the confirmed number in E.164.
	Phone      string                  `json:"phone"`
	Provenance provenance.Confirmation `json:"provenance"`
	// The evidence of an imported Confirmation; empty on a keyword one.
	Wording string `json:"wording,omitempty"`
	Source  string `json:"source,omitempty"`
	Brand   string `json:"brand,omitempty"`
}

func (*SmsConfirmed) EventName() string  { return systemevent.SmsConfirmed }
func (*SmsConfirmed) EventVersion() int  { return 1 }
func (e *SmsConfirmed) Workspace() int64 { return e.WorkspaceID }
func (e *SmsConfirmed) Project() events.Projection {
	props := map[string]any{}
	events.SetNonZero(props, "provenance", e.Provenance)
	events.SetNonZero(props, "wording", e.Wording)
	events.SetNonZero(props, "source", e.Source)
	events.SetNonZero(props, "brand", e.Brand)
	if e.LiftedRefusal != nil {
		props["liftedRefusal"] = *e.LiftedRefusal
	}
	return events.Projection{Action: systemevent.SmsConfirmed, Phone: e.Phone, OccurredAt: e.ObservedAt, Properties: props, ContactID: e.ContactID}
}
