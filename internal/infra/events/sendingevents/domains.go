package sendingevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

// The facts of a Workspace's Sending domains and Tracking hosts that sending publishes as ordinary
// domain events. None is Projected (no Event row, no Rule, no Webhook): each is seen by the
// consumers that ask for it, the Instance activity and the Notices among them (ADR 0231). Each is
// published in the transaction of the change it reports, so it exists iff the change commits.
const (
	// NameSendingDomainVerified: a Sending domain moved to verified.
	NameSendingDomainVerified = "sending_domain.verified"
	// NameSendingDomainVerificationLost: a check found that a verified Sending domain lost its
	// DKIM verification (ADR 0046).
	NameSendingDomainVerificationLost = "sending_domain.verification_lost"
	// NameTrackingDomainReplaced: a replacement Tracking host took over from the current one
	// (ADR 0071).
	NameTrackingDomainReplaced = "tracking_domain.replaced"
	// NameTrackingDomainRemoved: a retired Tracking host no longer reaches the edge and was
	// removed (ADR 0071).
	NameTrackingDomainRemoved = "tracking_domain.removed"
	// NameTrackingDomainChanged is the bus type of a Tracking domain state change (ADR 0038, 0071):
	// pending, dns_verified or serving became another of them.
	NameTrackingDomainChanged = "tracking_domain.changed"
)

// SendingDomainVerified is a Sending domain that moved to verified.
type SendingDomainVerified struct {
	events.OfOrganization

	WorkspaceID     int64     `json:"workspaceId"`
	SendingDomainID int64     `json:"sendingDomainId"`
	UserID          int64     `json:"userId,omitempty"`
	OccurredAt      time.Time `json:"occurredAt"`
}

func (*SendingDomainVerified) EventName() string  { return NameSendingDomainVerified }
func (*SendingDomainVerified) EventVersion() int  { return 1 }
func (e *SendingDomainVerified) Workspace() int64 { return e.WorkspaceID }

// SendingDomainVerificationLost is the Sending domain Domain of the Workspace no longer
// verified; Record is the DKIM record that verifies it again.
type SendingDomainVerificationLost struct {
	WorkspaceID     int64  `json:"workspaceId"`
	SendingDomainID int64  `json:"sendingDomainId"`
	Domain          string `json:"domain"`
	Record          string `json:"record"`
}

func (*SendingDomainVerificationLost) EventName() string  { return NameSendingDomainVerificationLost }
func (*SendingDomainVerificationLost) EventVersion() int  { return 1 }
func (e *SendingDomainVerificationLost) Workspace() int64 { return e.WorkspaceID }

// TrackingDomainReplaced is the Tracking host Host serving in place of Old, which is retired.
type TrackingDomainReplaced struct {
	WorkspaceID      int64  `json:"workspaceId"`
	TrackingDomainID int64  `json:"trackingDomainId"`
	Host             string `json:"host"`
	Old              string `json:"old"`
}

func (*TrackingDomainReplaced) EventName() string  { return NameTrackingDomainReplaced }
func (*TrackingDomainReplaced) EventVersion() int  { return 1 }
func (e *TrackingDomainReplaced) Workspace() int64 { return e.WorkspaceID }

// TrackingDomainRemoved is the retired Tracking host Host removed once its CNAME no longer reaches
// the edge.
type TrackingDomainRemoved struct {
	WorkspaceID      int64  `json:"workspaceId"`
	TrackingDomainID int64  `json:"trackingDomainId"`
	Host             string `json:"host"`
}

func (*TrackingDomainRemoved) EventName() string  { return NameTrackingDomainRemoved }
func (*TrackingDomainRemoved) EventVersion() int  { return 1 }
func (e *TrackingDomainRemoved) Workspace() int64 { return e.WorkspaceID }

// TrackingDomainChanged is published in the transaction that stores the new state, by a
// check of the host. It is not a data-plane fact, so it is not Projected: no Event
// row, no automation trigger, no webhook. Regressed marks a current host that fell back to an
// earlier state, which its Workspace's Owners are told of.
type TrackingDomainChanged struct {
	WorkspaceID      int64  `json:"workspaceId"`
	TrackingDomainID int64  `json:"trackingDomainId"`
	Host             string `json:"host"`
	From             string `json:"from"`
	To               string `json:"to"`
	Regressed        bool   `json:"regressed,omitempty"`
}

func (*TrackingDomainChanged) EventName() string  { return NameTrackingDomainChanged }
func (*TrackingDomainChanged) EventVersion() int  { return 1 }
func (e *TrackingDomainChanged) Workspace() int64 { return e.WorkspaceID }
