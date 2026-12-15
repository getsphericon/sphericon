// Package events is the internal domain-event system: a domain event is published
// once, inside the same transaction that commits the state change, which stores its
// Event row and inserts one River job for every consumer that wants it (ADR 0101). See
// docs/design/domain-events.md.
//
// Two categories of events, never conflated:
//   - OUR events are a closed, typed union (ContactCreated, EmailEngagement, …).
//     Each Go type owns its projection via Project().
//   - A CUSTOMER's event (page_view, added_to_cart) is the user's domain — opaque
//     to us, stored as-is. Ingesting one is itself OUR typed event, CollectedEvent,
//     whose body carries the user's action + properties verbatim.
//
// An event belongs to a Workspace or to the Instance (a User's sign-up, a password reset): only a
// Workspace's event can be an Event of the Workspace, with a row of its own (Projected). An event
// job carries the envelope, with the typed event as Data (json); a consumer decodes it back into
// the concrete type via the name registry.
package events

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// NameCollected is the bus type of a customer's own Event: its action is the customer's, inside
// CollectedEvent.Action. The bus type of a System event is its action (package systemevent); the
// bus types of the events no Event row records are declared next to their events.
const NameCollected = "event.collected"

// reservedPrefixes are the namespaces of the actions only the system records: delivery
// (`email.*`), consent (`marketing.*`), the Contact's lifecycle, Tags and Custom fields
// (`contact.*`), its Enrollments (`automation.*`), its Telegram Bindings (`telegram.*`) and its SMS
// (`sms.*`), and the Needs attention changes sent to Webhook endpoints (`needs_attention.*`). Some are evidence (ADR 0013), and
// an Automation, a Rule or a Segment that names one must be sure the system recorded it, so a
// customer's own Event never carries one.
var reservedPrefixes = []string{"email.", "marketing.", "contact.", "automation.", "telegram.", "sms.", "needs_attention.", systemevent.InstanceActivityPrefix}

// ReservedAction reports whether action belongs to the system and is refused from a
// customer's Event.
func ReservedAction(action string) bool {
	a := strings.ToLower(strings.TrimSpace(action))
	return slices.ContainsFunc(reservedPrefixes, func(prefix string) bool { return strings.HasPrefix(a, prefix) })
}

// The surfaces a client event id arrives on, and the Instance itself; each has its own id space.
const (
	SourceCollect = "collect"
	SourceAPI     = "api"
	// SourceInstance is the Instance's own Events (the Instance activity), whose ids no customer's
	// client can name.
	SourceInstance = "instance"
)

// EventSourceNamespace is the id space of the client event ids (`messageId`) an Event source
// receives (ADR 0236): its own, apart from every surface's and every other Event source's.
func EventSourceNamespace(eventSourceID int64) string {
	return "event-source-" + strconv.FormatInt(eventSourceID, 10)
}

// DedupKey namespaces a client event id by its intake source and Workspace for the public
// Event source id. The bus independently scopes consumption receipts to the Workspace and fact.
func DedupKey(source string, workspaceID int64, clientEventID string) string {
	return fmt.Sprintf("%s:%d:%s", source, workspaceID, clientEventID)
}

// ErrRejected is a customer's Event the platform refuses; Reject makes it With the reason, worded
// for the caller.
var ErrRejected = validation.Refuse("events: event rejected", i18n.ErrorsEventRejected)

// ErrReservedAction is the refusal of an Event that claims an action reserved for the system; it is
// an ErrRejected, which errors.Is still matches, that the intake counts apart (ADR 0260).
var ErrReservedAction = ErrRejected.Args(nil)

// Reject is the refusal of a customer's Event for reason.
func Reject(reason string) error { return ErrRejected.With(reason) }

// CheckAction refuses an action that is empty or reserved for the system.
func CheckAction(action string) error {
	switch {
	case strings.TrimSpace(action) == "":
		return Reject("subject id and action are required")
	case ReservedAction(action):
		return ErrReservedAction.With(fmt.Sprintf("action %q is reserved for the system", action))
	}
	return nil
}

// Envelope is the generic bus message. It carries transport metadata plus the
// typed event as Data; subscribers decode Data via the registry.
type Envelope struct {
	ID          string          `json:"id"`                    // ULID; the event's own id
	Name        string          `json:"name"`                  // bus event type (registry key)
	Version     int             `json:"version"`               // schema version of Data
	WorkspaceID int64           `json:"workspaceId,omitempty"` // 0: an event of the Instance, no Workspace's
	OccurredAt  time.Time       `json:"occurredAt"`
	Data        json.RawMessage `json:"data"` // the typed event, marshaled
	// DedupKey is the raw upstream identity. SourceID namespaces it by event name. An event with a
	// natural upstream id (a provider notification) sets it so a redelivery is a
	// repeat Publish drops, while ID stays the event's own ULID.
	DedupKey string `json:"dedupKey,omitempty"`
	// RecordedAt is when the event was published, as opposed to OccurredAt, which a client may
	// backdate. Rules act only on events recorded after they were activated (ADR 0054).
	RecordedAt time.Time `json:"recordedAt"`
	// CausedBy names what published the event when it was not a customer or a provider: an
	// Action of a Rule stamps it on any event it publishes, and the Rule consumer skips an event
	// that carries it, so Rules never chain (ADR 0054). The Action's work runs in a context
	// CausedBy made, which the publisher stamps it from.
	CausedBy string `json:"causedBy,omitempty"`
	// SendLocked marks an event a write through an Agent connection without mcp:send published (ADR
	// 0132): the write's context made by SendLocked, which the publisher stamps it from. Such an
	// event enrolls no one and fires no Rule, but still ends an Enrollment as an exit or goal event
	// and still reaches the Webhook endpoints: the mark only stops sends from starting. Its stored
	// Event keeps it (events.send_locked).
	SendLocked bool `json:"sendLocked,omitempty"`
	// Cause is what brought the event in when it was not a live happening: an import job or a
	// Backfill (ADR 0138), stamped from the context made by WithCause. Whether the event is history,
	// never a trigger, is read from it by IsHistory alone; its stored Event keeps that
	// (events.backfill).
	Cause Cause `json:"cause,omitzero"`
	// CorrelationID is shared by every event of one chain: what a request, or the handling of
	// an event, published (correlation.go). CausationID is the id of the event whose handling
	// published this one, empty at the start of a chain.
	CorrelationID string `json:"correlationId,omitempty"`
	CausationID   string `json:"causationId,omitempty"`
	// Automations are the ids of the Automations the event's chain passed through (ADR 0127),
	// ascending: an event published on behalf of an Enrollment names its Automation and the ones
	// before it, and one published while handling such an event inherits them (correlation.go). An
	// Automation never enrolls a Contact on an event that names it (`cycle`).
	Automations []int64 `json:"automations,omitempty"`
}

// SourceID is the id the Event's row is stored under (events.source_id): the event name and
// natural upstream identity when present, else the envelope ULID. A Firing is unique on it, and a
// trigger job carries it so an Enrollment can copy the stored Event's properties (#752).
func (e Envelope) SourceID() string {
	if e.DedupKey != "" {
		return e.Name + ":" + e.DedupKey
	}
	return e.ID
}

// Projection is the durable Event-row an event maps to. Each event type computes
// its own via Project(), so the projection logic lives with the type rather than
// being flattened by producers.
type Projection struct {
	EmailRunAt time.Time // order of a delivery or a counting soft bounce (ADR 0186)
	// EmailInComplaintRate → events.email_in_complaint_rate: the Complaint rate counts the Event
	// (ADR 0232).
	EmailInComplaintRate bool
	Subject              string         // → events.subject_id snapshot; "" ⇒ anonymous
	Action               string         // → events.action; also the automation trigger key
	Email                string         // "" ⇒ unset
	Phone                string         // "" ⇒ unset
	Properties           map[string]any // → events.properties (opaque for customer events)
	OccurredAt           time.Time      // zero ⇒ publish time
	// ContactID is the authoritative Contact link (→ events.contact_id) AND the
	// automations enroll target; 0 ⇒ none (anonymous, pre-Identify).
	ContactID int64
	// VisitorID is the anonymous device (→ events.visitor_id), kept so an anonymous
	// event can be stitched onto a Contact at Identify. "" ⇒ unset.
	VisitorID string
	// EventSourceID is the Event source whose Visitor VisitorID is (→ events.event_source_id, ADR 0236):
	// 0 for the tracker's.
	EventSourceID int64
	// AutomationID is the Automation the Event came from (→ events.automation_id): the one whose
	// email it is about, or whose Enrollment of the Contact began or ended; 0 for any other Event.
	// An author filters a Trigger by it to leave the Automation's own Events out; the cycle guard
	// reads the chain (Envelope.Automations), not this (ADR 0053 as amended, ADR 0127).
	AutomationID int64
	// AutomationStep is the version and the Step id of the Automation message an open or a click
	// is about (→ events.automation_version_id, events.automation_step_id, ADR 0122), nil for any
	// other Event.
	AutomationStep *automationstep.VersionStep
	// BroadcastID is the Broadcast whose email the Event came from (→ events.broadcast_id), 0 for
	// any other Event.
	BroadcastID int64
	// URL is the link of a click (→ events.url), "" for any other Event.
	URL string
	// Machine marks an open or click made by software (ADR 0053, → events.machine). It is
	// recorded, but starts no Automation.
	Machine bool
	// Captured marks an Event of a send through a sender that delivers nowhere outside
	// (→ events.captured).
	Captured bool
}

// DomainEvent is a typed, producer-side domain event. Implementations are
// registered in registry and must use pointer receivers so Decode can unmarshal. An event is
// the Instance's (a User's sign-up, a password reset: no Workspace holds it) unless it is a
// WorkspaceEvent, and it has an Event row only when it is Projected.
type DomainEvent interface {
	EventName() string // bus type / registry key
	EventVersion() int // schema version
}

// WorkspaceEvent is a DomainEvent that belongs to a Workspace: its envelope names the Workspace,
// and a Workspace's deletion and a Contact's Erasure find its jobs by it.
type WorkspaceEvent interface {
	DomainEvent
	Workspace() int64 // owning workspace
}

// Projected is a WorkspaceEvent that is an Event of its Workspace (a data-plane fact): Publish
// writes its row from the projection, and the automations, the Rules and the webhooks react to
// it. Any other event (an Audit entry, a notice-worthy change of the Workspace's configuration,
// an event of the Instance) has no row and is seen only by the consumers that ask for it.
type Projected interface {
	WorkspaceEvent
	Project() Projection // how this event maps to the Event row + trigger
}

// workspaceOf is the Workspace ev belongs to, 0 for an event of the Instance.
func workspaceOf(ev DomainEvent) int64 {
	if w, ok := ev.(WorkspaceEvent); ok {
		return w.Workspace()
	}
	return 0
}

// ProjectionOf is ev's projection onto its Event row; ok is false for an event that has none.
func ProjectionOf(ev DomainEvent) (p Projection, ok bool) {
	if pe, ok := ev.(Projected); ok {
		return pe.Project(), true
	}
	return Projection{}, false
}

// setNonZero sets props[key] to v unless v is its type's zero value: a property an event does not
// have is left out of its Event row, never written as 0, "" or false.
func setNonZero[T comparable](props map[string]any, key string, v T) {
	var zero T
	if v != zero {
		props[key] = v
	}
}

// setAutomationStep names on an Event's properties the version, by its number, and the Step id of
// the Automation message it is about (ADR 0122), and returns the version and Step its row keeps:
// none for any other message.
func setAutomationStep(props map[string]any, sent *automationstep.Sent) *automationstep.VersionStep {
	if sent == nil {
		return nil
	}
	props[systemevent.AutomationVersionProperty] = sent.Version
	props[systemevent.AutomationStepIDProperty] = sent.StepID.String()
	return &sent.VersionStep
}

// IsUnprojected reports whether name is the bus type of events that are not Projected (an Audit
// entry): a name that is no bus type (a customer's action, a System event's action) is not.
func IsUnprojected(name string) bool {
	newEvent, ok := registry[name]
	if !ok {
		return false
	}
	_, projected := newEvent().(Projected)
	return !projected
}

// namesContact is an optional DomainEvent capability of an event without an Event row that names a
// Contact's data: its id or one of its destinations (an SMS or a Telegram observation). A Projected
// event names its Contact through its projection. Erasure purges the queued jobs of these events
// alone (PurgeEventJobs): an event that names no Contact (an Invitation, a change of a User's
// account) keeps its jobs, even when an address in it is a Contact's as well.
type namesContact interface {
	namesContact()
}

// contactEventNames are the names of the events that name a Contact (Projected or namesContact),
// sorted.
var contactEventNames = slices.Sorted(func(yield func(string) bool) {
	for name, newEvent := range registry {
		ev := newEvent()
		_, projected := ev.(Projected)
		_, names := ev.(namesContact)
		if (projected || names) && !yield(name) {
			return
		}
	}
})

// NamesContact reports whether the events called name are a Contact's, so Erasure purges their jobs.
func NamesContact(name string) bool {
	_, found := slices.BinarySearch(contactEventNames, name)
	return found
}

// observed is an optional DomainEvent capability of an event without an Event row: when the
// observation it reports happened, which dates its envelope instead of the publish (a Projected
// event says it in its Projection).
type observed interface {
	ObservationTime() time.Time
}

// identifiable is an optional DomainEvent capability: an event with a stable
// upstream id (a provider notification, an external message) implements it so the
// publisher records that id as the envelope's DedupKey and claims it before reactions, including
// for a fact with no Event row. A Projected event namespaces it by name for source_id. The envelope id
// stays a fresh ULID, independent of that upstream identity.
type identifiable interface {
	EventID() string
}

// registry maps a bus event name to a constructor for its concrete type, so a
// serialized envelope can be decoded back into the right Go type. All variants
// are ours and finite — there is no catch-all.
var registry = map[string]func() DomainEvent{
	NameWorkspaceCreated:                          func() DomainEvent { return &WorkspaceCreated{} },
	NameSendingDomainVerified:                     func() DomainEvent { return &SendingDomainVerified{} },
	NameAutomationCreated:                         func() DomainEvent { return &AutomationCreated{} },
	NameAutomationPublished:                       func() DomainEvent { return &AutomationPublished{} },
	NameBroadcastCreated:                          func() DomainEvent { return &BroadcastCreated{} },
	NameBroadcastSendingStarted:                   func() DomainEvent { return &BroadcastSendingStarted{} },
	NameTelegramResumeObserved:                    func() DomainEvent { return &TelegramResumeObserved{} },
	NameTelegramStopObserved:                      func() DomainEvent { return &TelegramStopObserved{} },
	NameSmsStopObserved:                           func() DomainEvent { return &SmsStopObserved{} },
	NameSmsStartObserved:                          func() DomainEvent { return &SmsStartObserved{} },
	NameSmsDestinationUnreachable:                 func() DomainEvent { return &SmsDestinationUnreachable{} },
	NameSmsOptOutRecorded:                         func() DomainEvent { return &SmsOptOutRecorded{} },
	NameEmailSuppressionRecorded:                  func() DomainEvent { return &EmailSuppressionRecorded{} },
	NameSmsSuppressionRecorded:                    func() DomainEvent { return &SmsSuppressionRecorded{} },
	NameMessageUnsubscribed:                       func() DomainEvent { return &MessageUnsubscribed{} },
	systemevent.ContactCreated:                    func() DomainEvent { return &ContactCreated{} },
	systemevent.ContactErased:                     func() DomainEvent { return &ContactErased{} },
	systemevent.EmailSent:                         func() DomainEvent { return &EmailEngagement{} },
	systemevent.EmailOpened:                       func() DomainEvent { return &EmailEngagement{} },
	systemevent.EmailClicked:                      func() DomainEvent { return &EmailEngagement{} },
	systemevent.EmailUnsubscribed:                 func() DomainEvent { return &EmailEngagement{} },
	systemevent.EmailDelivered:                    func() DomainEvent { return &EmailDelivery{} },
	systemevent.EmailDelayed:                      func() DomainEvent { return &EmailDelivery{} },
	systemevent.EmailDropped:                      func() DomainEvent { return &EmailDelivery{} },
	systemevent.EmailBounced:                      func() DomainEvent { return &EmailDelivery{} },
	systemevent.EmailComplained:                   func() DomainEvent { return &EmailDelivery{} },
	systemevent.MarketingConfirmed:                func() DomainEvent { return &MarketingConfirmed{} },
	systemevent.SmsConfirmed:                      func() DomainEvent { return &SmsConfirmed{} },
	NameCollected:                                 func() DomainEvent { return &CollectedEvent{} },
	systemevent.ContactTagged:                     func() DomainEvent { return &ContactTagChange{} },
	systemevent.ContactUntagged:                   func() DomainEvent { return &ContactTagChange{} },
	systemevent.ContactFieldChanged:               func() DomainEvent { return &ContactFieldChanged{} },
	systemevent.AutomationEnrolled:                func() DomainEvent { return &EnrollmentChange{} },
	systemevent.AutomationCompleted:               func() DomainEvent { return &EnrollmentChange{} },
	systemevent.AutomationGoalReached:             func() DomainEvent { return &EnrollmentChange{} },
	systemevent.AutomationExited:                  func() DomainEvent { return &EnrollmentChange{} },
	systemevent.TelegramBound:                     func() DomainEvent { return &BindingChange{} },
	systemevent.TelegramUnbound:                   func() DomainEvent { return &BindingChange{} },
	systemevent.TelegramReceived:                  func() DomainEvent { return &TelegramReceived{} },
	systemevent.TelegramSent:                      func() DomainEvent { return &TelegramSent{} },
	systemevent.TelegramClicked:                   func() DomainEvent { return &TelegramClicked{} },
	systemevent.TelegramUnsubscribed:              func() DomainEvent { return &TelegramUnsubscribed{} },
	systemevent.TelegramResubscribed:              func() DomainEvent { return &TelegramResubscribed{} },
	systemevent.SmsReceived:                       func() DomainEvent { return &SmsReceived{} },
	systemevent.SmsSent:                           func() DomainEvent { return &SmsSent{} },
	systemevent.SmsDelivered:                      func() DomainEvent { return &SmsDelivery{} },
	systemevent.SmsUndelivered:                    func() DomainEvent { return &SmsDelivery{} },
	systemevent.SmsClicked:                        func() DomainEvent { return &SmsClicked{} },
	systemevent.SmsUnsubscribed:                   func() DomainEvent { return &SmsUnsubscribed{} },
	systemevent.EmailResubscribed:                 func() DomainEvent { return &EmailResubscribed{} },
	systemevent.ContactConsentSuperseded:          func() DomainEvent { return &ConsentSuperseded{} },
	systemevent.ContactOptOutsCarried:             func() DomainEvent { return &OptOutsCarried{} },
	systemevent.EmailEngagementTrackingGranted:    func() DomainEvent { return &EngagementTrackingGranted{} },
	systemevent.EmailEngagementTrackingDenied:     func() DomainEvent { return &EngagementTrackingDenied{} },
	systemevent.SmsEngagementTrackingGranted:      func() DomainEvent { return &EngagementTrackingGranted{} },
	systemevent.SmsEngagementTrackingDenied:       func() DomainEvent { return &EngagementTrackingDenied{} },
	systemevent.TelegramEngagementTrackingGranted: func() DomainEvent { return &EngagementTrackingGranted{} },
	systemevent.TelegramEngagementTrackingDenied:  func() DomainEvent { return &EngagementTrackingDenied{} },
	NameAttentionOpened:                           func() DomainEvent { return &AttentionChange{} },
	NameAttentionResolved:                         func() DomainEvent { return &AttentionChange{} },
	NameAuditEntry:                                func() DomainEvent { return &AuditEntry{} },
	NameTrackingDomainChanged:                     func() DomainEvent { return &TrackingDomainChanged{} },

	NameUserVerificationRequested:  func() DomainEvent { return &LinkRequested{} },
	NameUserPasswordResetRequested: func() DomainEvent { return &LinkRequested{} },
	NameUserEmailChangeRequested:   func() DomainEvent { return &LinkRequested{} },
	NameUserDeletionRequested:      func() DomainEvent { return &LinkRequested{} },
	NameUserAddressClaimed:         func() DomainEvent { return &AddressClaimed{} },
	NameUserSignUpStarted:          func() DomainEvent { return &UserSignUpStarted{} },
	NameUserSignedUp:               func() DomainEvent { return &UserSignedUp{} },
	NameUserEmailConfirmed:         func() DomainEvent { return &UserEmailConfirmed{} },
	NameUserEmailChanged:           func() DomainEvent { return &EmailChanged{} },
	NameUserPasswordChanged:        func() DomainEvent { return &PasswordChanged{} },
	NameUserIdentityLinked:         func() DomainEvent { return &IdentityLinked{} },
	NameUserDeleted:                func() DomainEvent { return &UserDeleted{} },
	NameUserPasskeyAdded:           func() DomainEvent { return &PasskeyChange{} },
	NameUserPasskeyRemoved:         func() DomainEvent { return &PasskeyChange{} },
	NameUserSecondFactorReset:      func() DomainEvent { return &SecondFactorReset{} },

	NameInvitationCreated:                 func() DomainEvent { return &InvitationCreated{} },
	NameWorkspaceSecondFactorRequired:     func() DomainEvent { return &SecondFactorRequired{} },
	NameMembershipSecondFactorReminderDue: func() DomainEvent { return &SecondFactorReminderDue{} },
	NameWorkspaceSuspended:                func() DomainEvent { return &WorkspaceSuspended{} },
	NameWorkspaceAbuseWarned:              func() DomainEvent { return &AbuseWarned{} },
	NameJoinDomainLost:                    func() DomainEvent { return &JoinDomainLost{} },
	NameSendingDomainVerificationLost:     func() DomainEvent { return &SendingDomainVerificationLost{} },
	NameTrackingDomainReplaced:            func() DomainEvent { return &TrackingDomainReplaced{} },
	NameTrackingDomainRemoved:             func() DomainEvent { return &TrackingDomainRemoved{} },
	NameWebhookEndpointDisabled:           func() DomainEvent { return &WebhookEndpointDisabled{} },
	NameNotifyQueued:                      func() DomainEvent { return &NotifyQueued{} },
}

// Names are the bus types of every event Decode knows, sorted.
func Names() []string {
	return slices.Sorted(maps.Keys(registry))
}

// Decode reconstructs the typed event from an envelope.
func Decode(env Envelope) (DomainEvent, error) {
	newEvent, ok := registry[env.Name]
	if !ok {
		return nil, fmt.Errorf("events: unknown event %q", env.Name)
	}
	ev := newEvent()
	if err := json.Unmarshal(env.Data, ev); err != nil {
		return nil, fmt.Errorf("events: decode %q: %w", env.Name, err)
	}
	return ev, nil
}

// ContactCreated is emitted when a contact is created in a workspace.
type ContactCreated struct {
	WorkspaceID int64  `json:"workspaceId"`
	ContactID   int64  `json:"contactId"`
	Email       string `json:"email"`
}

func (*ContactCreated) EventName() string  { return systemevent.ContactCreated }
func (*ContactCreated) EventVersion() int  { return 1 }
func (e *ContactCreated) Workspace() int64 { return e.WorkspaceID }
func (e *ContactCreated) Project() Projection {
	return Projection{Subject: e.Email, Action: systemevent.ContactCreated, Email: e.Email, ContactID: e.ContactID}
}

// ContactErased is emitted once per Erasure (ADR 0021): the PII-free accountability
// record, and the signal the customer's webhook uses to erase downstream copies.
// SubjectID is the Contact's own subject_id, or its sphericon id when it had none. It
// exists only in this message (so the webhook payload carries it): Project() leaves
// it, and any Contact reference or address, off the stored Event. The keys below it
// are for the webhook receiver and stay off the stored Event too.
type ContactErased struct {
	WorkspaceID    int64  `json:"workspaceId"`
	SubjectID      string `json:"subjectId"`
	IdentifierKind string `json:"identifierKind"` // what the requester identified the person by
	RequesterKind  string `json:"requesterKind"`  // user|api_token
	RequesterID    int64  `json:"requesterId"`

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
func (e *ContactErased) Project() Projection {
	return Projection{Action: systemevent.ContactErased, Properties: map[string]any{
		"identifierKind": e.IdentifierKind,
		"requesterKind":  e.RequesterKind,
		"requesterId":    e.RequesterID,
	}}
}

// EmailEngagement is emitted when one of our emails is sent to a recipient, or
// when the recipient opens, clicks, or unsubscribes from a broadcast email.
// Action is the specific name; URL is set for clicks only. DedupID, when set,
// makes a second publish of the same send a repeat that is dropped — the
// send path sets it (a deterministic per-recipient/per-step key) so a job retry
// can't write a second email.sent row; open/click/unsubscribe leave it empty and
// fall back to the envelope ULID.
type EmailEngagement struct {
	ObservedAt  time.Time `json:"observedAt,omitzero"`
	Action      string    `json:"action"` // email.sent|email.opened|email.clicked|email.unsubscribed
	WorkspaceID int64     `json:"workspaceId"`
	ContactID   int64     `json:"contactId"`
	Email       string    `json:"email"`
	BroadcastID int64     `json:"broadcastId"`
	URL         string    `json:"url,omitempty"`
	DedupID     string    `json:"dedupId,omitempty"`
	// Machine is set on an open or click made by software (ADR 0053): it stays in the Event log
	// and only a machine open figure counts it. It sets no rollup and starts no Automation.
	Machine bool `json:"machine,omitempty"`

	// The envelope an Outbound send stamps on email.sent (ADR 0015, ADR 0011):
	// which surface sent it, under which Sending source and Sending domain, and the
	// ids that tie the Event back to the Outbound message and the provider's copy.
	Surface           string             `json:"surface,omitempty"`
	SendingSource     sendingsource.Kind `json:"sendingSource,omitempty"`
	SendingDomain     string             `json:"sendingDomain,omitempty"`
	AutomationID      int64              `json:"automationId,omitempty"`
	OutboundMessageID int64              `json:"outboundMessageId,omitempty"`
	ProviderMessageID string             `json:"providerMessageId,omitempty"`
	// The version and the Step of the Automation message an open or a click is about (ADR 0122),
	// as the message holds them: a credit the click earns names its Step (ADR 0191).
	AutomationStep *automationstep.Sent `json:"automationStep,omitempty"`
	// Captured is set when the send went through a sender that delivers nowhere outside (a
	// Test inbox): Activity says "captured, not delivered".
	Captured bool `json:"captured,omitempty"`
	// Via is how the person unsubscribed, on email.unsubscribed: one of UnsubscribedBy*, as the
	// opt-out's row says.
	Via string `json:"via,omitempty"`
}

func (e *EmailEngagement) EventName() string { return e.Action }
func (*EmailEngagement) EventVersion() int   { return 1 }
func (e *EmailEngagement) Workspace() int64  { return e.WorkspaceID }
func (e *EmailEngagement) EventID() string   { return e.DedupID }
func (e *EmailEngagement) Project() Projection {
	props := map[string]any{}
	// Automation sends carry no broadcast, so omit broadcastId rather than write 0 —
	// otherwise a "broadcastId = 0" segment filter would select every automation send.
	setNonZero(props, "broadcastId", e.BroadcastID)
	setNonZero(props, "url", e.URL)
	setNonZero(props, "surface", e.Surface)
	setNonZero(props, sendingSourceProperty, e.SendingSource)
	setNonZero(props, "sendingDomain", e.SendingDomain)
	setNonZero(props, "providerMessageId", e.ProviderMessageID)
	setNonZero(props, "automationId", e.AutomationID)
	step := setAutomationStep(props, e.AutomationStep)
	setNonZero(props, outboundMessageIDProperty, e.OutboundMessageID)
	setNonZero(props, CapturedProperty, e.Captured)
	setNonZero(props, MachineProperty, e.Machine)
	setNonZero(props, "via", e.Via)
	return Projection{
		OccurredAt: e.ObservedAt,
		Subject:    e.Email, Action: e.Action, Email: e.Email, Properties: props, ContactID: e.ContactID,
		AutomationID: e.AutomationID, AutomationStep: step,
		BroadcastID: e.BroadcastID, URL: e.URL, Machine: e.Machine, Captured: e.Captured,
	}
}

// EmailDelivery is emitted when a provider reports what became of one of our sends: a
// Delivery notice (ADR 0053) ingested from a provider callback, e.g. SES via SNS. Action is
// the specific name. BounceKind distinguishes a hard bounce from a soft one and is empty for
// the other kinds. EmailRunAt orders the evidence of a Soft bounce run (ADR 0186). ContactID is 0 when
// the address has no contact in the workspace; OutboundMessageID is 0 when the notice named no
// message or none matched, and the Event then stays at the level of the address.
type EmailDelivery struct {
	EmailRunAt time.Time `json:"emailRunAt,omitzero"`
	// InComplaintRate says whether the Complaint rate counts the Event: its source reported both
	// complaints and deliveries when the notice arrived (ADR 0232). Only a delivery or a
	// complaint is ever counted.
	InComplaintRate bool      `json:"inComplaintRate,omitempty"`
	ObservedAt      time.Time `json:"observedAt,omitzero"`
	Action          string    `json:"action"` // email.delivered|email.delayed|email.dropped|email.bounced|email.complained
	WorkspaceID     int64     `json:"workspaceId"`
	ContactID       int64     `json:"contactId,omitempty"`
	Email           string    `json:"email"`
	StatusCode      string    `json:"statusCode,omitempty"` // RFC 3463 (bounces only)
	BounceKind      string    `json:"bounceKind,omitempty"` // hard|soft (bounces only)
	Provider        string    `json:"provider,omitempty"`   // ses, ...
	// SendingDomain is the domain the failed message was sent from (ADR 0011), so the
	// complaint/bounce rate can be grained per Sending domain.
	SendingDomain string `json:"sendingDomain,omitempty"`
	// Reason is the provider's short explanation of a bounce, delay or drop, at most
	// 500 characters.
	Reason string `json:"reason,omitempty"`
	// ProviderMessageID is the id the notice named, kept even when no Outbound message
	// matched it.
	ProviderMessageID string `json:"providerMessageId,omitempty"`
	// The Outbound message the notice was linked to, and where that message came from.
	OutboundMessageID int64              `json:"outboundMessageId,omitempty"`
	Surface           string             `json:"surface,omitempty"`
	SendingSource     sendingsource.Kind `json:"sendingSource,omitempty"`
	BroadcastID       int64              `json:"broadcastId,omitempty"`
	AutomationID      int64              `json:"automationId,omitempty"`
	// DedupID is the stable upstream id (e.g. SNS messageId + recipient) used as
	// part of the Event's namespaced source identity, so a provider redelivery is a repeat.
	DedupID string `json:"dedupId,omitempty"`
	// Captured is set when the message went through a sender that delivers nowhere outside.
	Captured bool `json:"captured,omitempty"`
}

func (e *EmailDelivery) EventName() string { return e.Action }
func (*EmailDelivery) EventVersion() int   { return 1 }
func (e *EmailDelivery) Workspace() int64  { return e.WorkspaceID }
func (e *EmailDelivery) EventID() string   { return e.DedupID }
func (e *EmailDelivery) Project() Projection {
	props := map[string]any{}
	setNonZero(props, systemevent.BounceKindProperty, e.BounceKind)
	setNonZero(props, systemevent.StatusCodeProperty, e.StatusCode)
	setNonZero(props, systemevent.ProviderProperty, e.Provider)
	setNonZero(props, "sendingDomain", e.SendingDomain)
	setNonZero(props, "reason", e.Reason)
	setNonZero(props, "providerMessageId", e.ProviderMessageID)
	setNonZero(props, "surface", e.Surface)
	setNonZero(props, sendingSourceProperty, e.SendingSource)
	setNonZero(props, outboundMessageIDProperty, e.OutboundMessageID)
	setNonZero(props, "broadcastId", e.BroadcastID)
	setNonZero(props, "automationId", e.AutomationID)
	setNonZero(props, CapturedProperty, e.Captured)
	// A notice of delivery is never a trigger nor an end of an Automation (ADR 0053), so its
	// AutomationID only marks whose email it was.
	return Projection{
		EmailRunAt: e.EmailRunAt, EmailInComplaintRate: e.InComplaintRate,
		OccurredAt: e.ObservedAt,
		Subject:    e.Email, Action: e.Action, Email: e.Email, Properties: props, ContactID: e.ContactID,
		AutomationID: e.AutomationID, BroadcastID: e.BroadcastID, Captured: e.Captured,
	}
}

// MarketingConfirmed is emitted when an email address confirms its subscription
// (double opt-in, ADR 0013). It is the immutable source of truth for the
// confirmation — the derived Confirmation row is the read-model — and carries the
// GDPR Art. 7 proof: when, how (provenance), and the confirming IP. Publishing it
// also lets a welcome automation trigger on "marketing.confirmed". It is email's
// alone: an SMS Confirmation publishes SmsConfirmed, since a trigger is an action with
// no property filter and a welcome email's Automation must not enroll a phone's consent. A
// grandfathered one is recorded as history (ADR 0013): its envelope's Cause is a Backfill, so it
// triggers nothing (IsHistory).
type MarketingConfirmed struct {
	WorkspaceID int64  `json:"workspaceId"`
	ContactID   int64  `json:"contactId,omitempty"`
	Email       string `json:"email"`
	Provenance  string `json:"provenance"`   // double_opt_in|grandfathered|imported
	IP          string `json:"ip,omitempty"` // confirming client IP (double_opt_in only)
	// Wording, Source and Brand are the evidence of an imported Confirmation (ADR 0077, ADR 0138):
	// the wording the person was shown, where it was collected and the brand.
	Wording string `json:"wording,omitempty"`
	Source  string `json:"source,omitempty"`
	Brand   string `json:"brand,omitempty"`
}

func (*MarketingConfirmed) EventName() string  { return systemevent.MarketingConfirmed }
func (*MarketingConfirmed) EventVersion() int  { return 1 }
func (e *MarketingConfirmed) Workspace() int64 { return e.WorkspaceID }
func (e *MarketingConfirmed) Project() Projection {
	props := map[string]any{}
	setNonZero(props, "provenance", e.Provenance)
	setNonZero(props, "ip", e.IP)
	setNonZero(props, "wording", e.Wording)
	setNonZero(props, "source", e.Source)
	setNonZero(props, "brand", e.Brand)
	return Projection{Subject: e.Email, Action: systemevent.MarketingConfirmed, Email: e.Email, Properties: props, ContactID: e.ContactID}
}

// SmsConfirmed is emitted when a phone number's SMS Confirmation is recorded (ADR 0077): consent
// the Workspace collected outside sphericon, relayed with its evidence (imported), or a START the
// person texted (keyword). As marketing.confirmed is on email, it is the immutable proof the
// Confirmation row is derived from: when, how (provenance), and for an imported one the wording
// the person was shown, its source and the brand.
type SmsConfirmed struct {
	WorkspaceID int64 `json:"workspaceId"`
	// ContactID is the Contact whose phone the number is, 0 when no Contact has it.
	ContactID int64 `json:"contactId,omitempty"`
	// Phone is the confirmed number in E.164.
	Phone      string `json:"phone"`
	Provenance string `json:"provenance"` // keyword|imported
	// The evidence of an imported Confirmation; empty on a keyword one.
	Wording string `json:"wording,omitempty"`
	Source  string `json:"source,omitempty"`
	Brand   string `json:"brand,omitempty"`
}

func (*SmsConfirmed) EventName() string  { return systemevent.SmsConfirmed }
func (*SmsConfirmed) EventVersion() int  { return 1 }
func (e *SmsConfirmed) Workspace() int64 { return e.WorkspaceID }
func (e *SmsConfirmed) Project() Projection {
	props := map[string]any{}
	setNonZero(props, "provenance", e.Provenance)
	setNonZero(props, "wording", e.Wording)
	setNonZero(props, "source", e.Source)
	setNonZero(props, "brand", e.Brand)
	return Projection{Action: systemevent.SmsConfirmed, Phone: e.Phone, Properties: props, ContactID: e.ContactID}
}

// CollectedEvent wraps a customer's own event ingested via the collect or external
// API. Its body is the user's domain, stored as-is: Action and Properties are
// opaque to us. Identity is resolved at ingest: ContactID is the Contact this device
// resolves to (0 ⇒ anonymous, pre-Identify), VisitorID the anonymous device — kept
// so the event can be stitched onto a Contact when Identify later arrives. Its Action
// is also the automation trigger key (a user can trigger on "page_view").
type CollectedEvent struct {
	WorkspaceID int64  `json:"workspaceId"`
	ContactID   int64  `json:"contactId,omitempty"` // 0 ⇒ anonymous
	VisitorID   string `json:"visitorId,omitempty"`
	// EventSourceID is the Event source whose Visitor VisitorID is (ADR 0236); 0 for the tracker's.
	EventSourceID int64 `json:"eventSourceId,omitempty"`
	// VisitorNamespace is the namespace of that Event source's Visitors, its platform's word; empty for
	// the tracker's (ADR 0236). It rides the message for the Webhook delivery, which looks nothing up.
	VisitorNamespace visitornamespace.Namespace `json:"visitorNamespace,omitempty"`
	SubjectID        string                     `json:"subjectId,omitempty"`
	Action           string                     `json:"action"`
	Email            string                     `json:"email,omitempty"`
	Phone            string                     `json:"phone,omitempty"`
	Properties       map[string]any             `json:"properties,omitempty"`
	OccurredAt       time.Time                  `json:"occurredAt,omitzero"`
	// DedupID is the upstream identity when the client gave it a clientEventId
	// (DedupKey: the source, the Workspace and that id). Empty for an event without one.
	DedupID string `json:"dedupId,omitempty"`
}

func (*CollectedEvent) EventName() string  { return NameCollected }
func (*CollectedEvent) EventVersion() int  { return 1 }
func (e *CollectedEvent) Workspace() int64 { return e.WorkspaceID }
func (e *CollectedEvent) EventID() string  { return e.DedupID }
func (e *CollectedEvent) Project() Projection {
	return Projection{
		Subject:       e.SubjectID,
		Action:        e.Action,
		Email:         e.Email,
		Phone:         e.Phone,
		Properties:    e.Properties,
		OccurredAt:    e.OccurredAt,
		ContactID:     e.ContactID,
		VisitorID:     e.VisitorID,
		EventSourceID: e.EventSourceID,
	}
}
