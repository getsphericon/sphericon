package contactevents

import "time"

const (
	NameSmsOptOutRecorded      = "sms.opt_out_recorded"
	NameSmsSuppressionRecorded = "sms.suppression_recorded"
)

// SmsOptOutRecorded is an actual state change, distinct from a repeated stop observation.
type SmsOptOutRecorded struct {
	WorkspaceID int64     `json:"workspaceId"`
	Phone       string    `json:"phone"`
	ObservedAt  time.Time `json:"observedAt"`
}

func (*SmsOptOutRecorded) EventName() string            { return NameSmsOptOutRecorded }
func (*SmsOptOutRecorded) EventVersion() int            { return 1 }
func (e *SmsOptOutRecorded) Workspace() int64           { return e.WorkspaceID }
func (e *SmsOptOutRecorded) ObservationTime() time.Time { return e.ObservedAt }

// SmsSuppressionRecorded is a new suppression, not another report of one already standing.
type SmsSuppressionRecorded SmsOptOutRecorded

func (*SmsSuppressionRecorded) EventName() string            { return NameSmsSuppressionRecorded }
func (*SmsSuppressionRecorded) EventVersion() int            { return 1 }
func (e *SmsSuppressionRecorded) Workspace() int64           { return e.WorkspaceID }
func (e *SmsSuppressionRecorded) ObservationTime() time.Time { return e.ObservedAt }

func (*SmsOptOutRecorded) NamesContact()      {}
func (*SmsSuppressionRecorded) NamesContact() {}
