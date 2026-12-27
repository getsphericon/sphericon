package sendingevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The observations sending makes of a Channel: a stop, a start or a resumption of a person, a
// destination no text reaches. Each is consumed by the contacts that hold the destination, in the
// transaction that publishes it or from the queue; none is Projected.
const (
	NameSmsStopObserved           = "sms.stop_observed"
	NameSmsStartObserved          = "sms.start_observed"
	NameSmsDestinationUnreachable = "sms.destination_unreachable"
	NameWhatsAppStopObserved      = "whatsapp.stop_observed"
	NameWhatsAppStartObserved     = "whatsapp.start_observed"
	NameWhatsAppResumeObserved    = "whatsapp.resume_observed"
	NameTelegramStopObserved      = "telegram.stop_observed"
	NameTelegramResumeObserved    = "telegram.resume_observed"
	NameWhatsAppTemplateRefused   = "whatsapp.template_refused"
)

// SmsStopObserved is a semantic stop, not a public Event or a command naming a registry writer.
// Only a link on a received message supplies OutboundMessageID for independent attribution, and
// the Contact the message was sent to and its Broadcast or Automation, which the public
// sms.unsubscribed names when that Contact still holds the number.
type SmsStopObserved struct {
	WorkspaceID       int64     `json:"workspaceId"`
	Phone             string    `json:"phone"`
	Via               string    `json:"via"`
	OutboundMessageID int64     `json:"outboundMessageId,omitempty"`
	ContactID         int64     `json:"contactId,omitempty"`
	BroadcastID       int64     `json:"broadcastId,omitempty"`
	AutomationID      int64     `json:"automationId,omitempty"`
	DedupID           string    `json:"dedupId,omitempty"`
	ObservedAt        time.Time `json:"observedAt,omitzero"`
}

func (*SmsStopObserved) EventName() string            { return NameSmsStopObserved }
func (*SmsStopObserved) EventVersion() int            { return 1 }
func (e *SmsStopObserved) Workspace() int64           { return e.WorkspaceID }
func (e *SmsStopObserved) EventID() string            { return e.DedupID }
func (e *SmsStopObserved) ObservationTime() time.Time { return e.ObservedAt }

// SmsStartObserved gives a START its own source identity before it can lift a later stop.
type SmsStartObserved struct {
	WorkspaceID int64     `json:"workspaceId"`
	Phone       string    `json:"phone"`
	DedupID     string    `json:"dedupId,omitempty"`
	ObservedAt  time.Time `json:"observedAt,omitzero"`
}

func (*SmsStartObserved) EventName() string            { return NameSmsStartObserved }
func (*SmsStartObserved) EventVersion() int            { return 1 }
func (e *SmsStartObserved) Workspace() int64           { return e.WorkspaceID }
func (e *SmsStartObserved) EventID() string            { return e.DedupID }
func (e *SmsStartObserved) ObservationTime() time.Time { return e.ObservedAt }

// SmsDestinationUnreachable carries the adapter's verdict, never an error code to reinterpret.
type SmsDestinationUnreachable struct {
	WorkspaceID int64     `json:"workspaceId"`
	Phone       string    `json:"phone"`
	ContactID   int64     `json:"contactId,omitempty"`
	DedupID     string    `json:"dedupId,omitempty"`
	ObservedAt  time.Time `json:"observedAt,omitzero"`
}

func (*SmsDestinationUnreachable) EventName() string            { return NameSmsDestinationUnreachable }
func (*SmsDestinationUnreachable) EventVersion() int            { return 1 }
func (e *SmsDestinationUnreachable) Workspace() int64           { return e.WorkspaceID }
func (e *SmsDestinationUnreachable) EventID() string            { return e.DedupID }
func (e *SmsDestinationUnreachable) ObservationTime() time.Time { return e.ObservedAt }

// TelegramStopObserved is an internal consent observation, consumed before the atomic stop.
// Message attribution is an immutable scalar snapshot, never a provider error or an ent row.
// ObservedAt is when the stop occurred, and Sequence the bot's update_id of an update (0 for a
// refused send or a stop recorded by hand), which orders two observations of one bot (ADR 0154).
type TelegramStopObserved struct {
	WorkspaceID       int64  `json:"workspaceId"`
	Destination       string `json:"destination"`
	IntegrationID     int64  `json:"integrationId"`
	Sequence          int64  `json:"sequence,omitempty"`
	Via               string `json:"via"`
	OutboundMessageID int64  `json:"outboundMessageId,omitempty"`
	ContactID         int64  `json:"contactId,omitempty"`
	BroadcastID       int64  `json:"broadcastId,omitempty"`
	AutomationID      int64  `json:"automationId,omitempty"`
	// TopicID is the Topic of the message a press of its unsubscribe button was made on, 0 when the
	// message was not sent under one: the press then leaves the Topic, and not everything (ADR 0276).
	TopicID    int64     `json:"topicId,omitempty"`
	DedupID    string    `json:"dedupId,omitempty"`
	ObservedAt time.Time `json:"observedAt,omitzero"`
}

func (*TelegramStopObserved) EventName() string            { return NameTelegramStopObserved }
func (*TelegramStopObserved) EventVersion() int            { return 1 }
func (e *TelegramStopObserved) Workspace() int64           { return e.WorkspaceID }
func (e *TelegramStopObserved) EventID() string            { return e.DedupID }
func (e *TelegramStopObserved) ObservationTime() time.Time { return e.ObservedAt }

// TelegramResumption is how a Telegram user asked a bot to send again (TelegramResumeObserved.By).
type TelegramResumption string

const (
	// ResumedByUnblock: they unblocked the bot.
	ResumedByUnblock TelegramResumption = "unblock"
	// ResumedByStart: a `/start` that bound no chat anew, the return telegram.resubscribed records
	// when it lifts an opt-out (ADR 0211).
	ResumedByStart TelegramResumption = "start"
	// ResumedByBinding: a `/start` that bound the chat anew, which telegram.bound records.
	ResumedByBinding TelegramResumption = "binding"
)

// TelegramResumeObserved consumes a start or unblock independently of whether it lifts an opt-out.
// ObservedAt and Sequence are as a stop's, and By is how the user asked. Version 1 carried no By.
// No version 1 is ever read: its one reader, channelstop's Subscriber, reacts inside the
// transaction that publishes it, and no Consumer queues it.
type TelegramResumeObserved struct {
	WorkspaceID   int64              `json:"workspaceId"`
	Destination   string             `json:"destination"`
	IntegrationID int64              `json:"integrationId"`
	Sequence      int64              `json:"sequence,omitempty"`
	By            TelegramResumption `json:"by"`
	DedupID       string             `json:"dedupId,omitempty"`
	ObservedAt    time.Time          `json:"observedAt,omitzero"`
}

func (*TelegramResumeObserved) EventName() string            { return NameTelegramResumeObserved }
func (*TelegramResumeObserved) EventVersion() int            { return 2 }
func (e *TelegramResumeObserved) Workspace() int64           { return e.WorkspaceID }
func (e *TelegramResumeObserved) EventID() string            { return e.DedupID }
func (e *TelegramResumeObserved) ObservationTime() time.Time { return e.ObservedAt }

// SmsBroadcastContentChanged asks the Broadcast owner to reconsider the threshold after a
// durable content verdict or when a previously in-flight recipient returns to pending.
type SmsBroadcastContentChanged struct {
	WorkspaceID int64     `json:"workspaceId"`
	BroadcastID int64     `json:"broadcastId"`
	ObservedAt  time.Time `json:"observedAt"`
}

const NameSmsBroadcastContentChanged = "sms.broadcast_content_changed"

func (*SmsBroadcastContentChanged) EventName() string  { return NameSmsBroadcastContentChanged }
func (*SmsBroadcastContentChanged) EventVersion() int  { return 1 }
func (e *SmsBroadcastContentChanged) Workspace() int64 { return e.WorkspaceID }

// WhatsAppStopObserved is a person's stop of the business's marketing on WhatsApp, not a public
// Event: a STOP, the opt-out button, and a send or a report Meta refused because of it observe one.
type WhatsAppStopObserved struct {
	WorkspaceID int64     `json:"workspaceId"`
	Phone       string    `json:"phone"`
	Via         string    `json:"via"`
	DedupID     string    `json:"dedupId,omitempty"`
	ObservedAt  time.Time `json:"observedAt,omitzero"`
}

func (*WhatsAppStopObserved) EventName() string            { return NameWhatsAppStopObserved }
func (*WhatsAppStopObserved) EventVersion() int            { return 1 }
func (e *WhatsAppStopObserved) Workspace() int64           { return e.WorkspaceID }
func (e *WhatsAppStopObserved) EventID() string            { return e.DedupID }
func (e *WhatsAppStopObserved) ObservationTime() time.Time { return e.ObservedAt }

// WhatsAppStartObserved gives a START texted to a WhatsApp number its own source identity before it
// can lift a later stop.
type WhatsAppStartObserved struct {
	WorkspaceID int64     `json:"workspaceId"`
	Phone       string    `json:"phone"`
	DedupID     string    `json:"dedupId,omitempty"`
	ObservedAt  time.Time `json:"observedAt,omitzero"`
}

func (*WhatsAppStartObserved) EventName() string            { return NameWhatsAppStartObserved }
func (*WhatsAppStartObserved) EventVersion() int            { return 1 }
func (e *WhatsAppStartObserved) Workspace() int64           { return e.WorkspaceID }
func (e *WhatsAppStartObserved) EventID() string            { return e.DedupID }
func (e *WhatsAppStartObserved) ObservationTime() time.Time { return e.ObservedAt }

// WhatsAppResumeObserved is a person resuming marketing in WhatsApp's own control: it lifts the
// number's opt-out, as a START does, and records no Confirmation.
type WhatsAppResumeObserved struct {
	WorkspaceID int64     `json:"workspaceId"`
	Phone       string    `json:"phone"`
	DedupID     string    `json:"dedupId,omitempty"`
	ObservedAt  time.Time `json:"observedAt,omitzero"`
}

func (*WhatsAppResumeObserved) EventName() string            { return NameWhatsAppResumeObserved }
func (*WhatsAppResumeObserved) EventVersion() int            { return 1 }
func (e *WhatsAppResumeObserved) Workspace() int64           { return e.WorkspaceID }
func (e *WhatsAppResumeObserved) EventID() string            { return e.DedupID }
func (e *WhatsAppResumeObserved) ObservationTime() time.Time { return e.ObservedAt }

// WhatsAppTemplateRefused is a failed status that refuses the template of a message Meta had taken.
// The owner of the message's source, a Broadcast or a Step of an Automation, holds it when it still
// sends that template through that Integration (ADR 0079), in the transaction that publishes it.
type WhatsAppTemplateRefused struct {
	WorkspaceID   int64             `json:"workspaceId"`
	BroadcastID   int64             `json:"broadcastId,omitempty"`
	AutomationID  int64             `json:"automationId,omitempty"`
	StepID        automationstep.ID `json:"stepId,omitempty"`
	IntegrationID int64             `json:"integrationId"`
	Name          string            `json:"name"`
	Language      string            `json:"language"`
	RefusedAt     time.Time         `json:"refusedAt"`
}

func (*WhatsAppTemplateRefused) EventName() string  { return NameWhatsAppTemplateRefused }
func (*WhatsAppTemplateRefused) EventVersion() int  { return 1 }
func (e *WhatsAppTemplateRefused) Workspace() int64 { return e.WorkspaceID }
