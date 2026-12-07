package events

import (
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// ResubscribedViaConfirmation is how an email address returned to everything: by confirming a fresh
// confirmation link (ADR 0013). The Preference page adds its own way when it is built (ADR 0121).
const ResubscribedViaConfirmation = "confirmation"

// EmailResubscribed is the person's return to a Sending source of email they had left
// (email.resubscribed): the opt-out of Source is lifted, Via says how. It is evidentiary, kept as
// email.unsubscribed is (systemevent.KeptActions), and occurred at ObservedAt.
type EmailResubscribed struct {
	WorkspaceID int64              `json:"workspaceId"`
	ContactID   int64              `json:"contactId"`
	Email       string             `json:"email"`
	Source      sendingsource.Kind `json:"source"`
	Via         string             `json:"via"`
	ObservedAt  time.Time          `json:"observedAt"`
}

func (*EmailResubscribed) EventName() string            { return systemevent.EmailResubscribed }
func (*EmailResubscribed) EventVersion() int            { return 1 }
func (e *EmailResubscribed) Workspace() int64           { return e.WorkspaceID }
func (e *EmailResubscribed) ObservationTime() time.Time { return e.ObservedAt }
func (e *EmailResubscribed) Project() Projection {
	return Projection{
		Subject: e.Email, Action: systemevent.EmailResubscribed, Email: e.Email, ContactID: e.ContactID,
		OccurredAt: e.ObservedAt, Properties: map[string]any{"source": e.Source, "via": e.Via},
	}
}

// TelegramResubscribed is a Contact's return to the Workspace's Telegram marketing
// (telegram.resubscribed): a `/start` that made no new Binding, or an unblock, lifted the
// Channel-wide opt-out of a Telegram user it is Bound to (ADR 0211). IntegrationID names the bot asked, as
// telegram.unsubscribed names the bot stopped. It is evidentiary, kept as telegram.unsubscribed is
// (systemevent.KeptActions), and occurred at ObservedAt. DedupID is unique per Contact, so a
// redelivery records nothing twice.
type TelegramResubscribed struct {
	WorkspaceID   int64     `json:"workspaceId"`
	ContactID     int64     `json:"contactId"`
	Email         string    `json:"email,omitempty"`
	IntegrationID int64     `json:"integrationId,omitempty"`
	DedupID       string    `json:"dedupId,omitempty"`
	ObservedAt    time.Time `json:"observedAt"`
}

func (*TelegramResubscribed) EventName() string            { return systemevent.TelegramResubscribed }
func (*TelegramResubscribed) EventVersion() int            { return 1 }
func (e *TelegramResubscribed) Workspace() int64           { return e.WorkspaceID }
func (e *TelegramResubscribed) EventID() string            { return e.DedupID }
func (e *TelegramResubscribed) ObservationTime() time.Time { return e.ObservedAt }
func (e *TelegramResubscribed) Project() Projection {
	props := map[string]any{}
	setNonZero(props, "integrationId", e.IntegrationID)
	return Projection{
		Subject: e.Email, Action: systemevent.TelegramResubscribed, Email: e.Email, ContactID: e.ContactID,
		OccurredAt: e.ObservedAt, Properties: props,
	}
}
