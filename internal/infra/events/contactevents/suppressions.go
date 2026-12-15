package contactevents

import "time"

// NameEmailSuppressionRecorded announces an email Suppression added by a provider notice.
const NameEmailSuppressionRecorded = "email.suppression_recorded"

// EmailSuppressionRecorded describes the new entry. Repeated notices announce nothing.
type EmailSuppressionRecorded struct {
	WorkspaceID int64     `json:"workspaceId"`
	Email       string    `json:"email"`
	Reason      string    `json:"reason"`
	ObservedAt  time.Time `json:"observedAt"`
}

func (*EmailSuppressionRecorded) EventName() string            { return NameEmailSuppressionRecorded }
func (*EmailSuppressionRecorded) EventVersion() int            { return 1 }
func (e *EmailSuppressionRecorded) Workspace() int64           { return e.WorkspaceID }
func (e *EmailSuppressionRecorded) ObservationTime() time.Time { return e.ObservedAt }
func (*EmailSuppressionRecorded) NamesContact()                {}
