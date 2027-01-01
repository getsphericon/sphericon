package identityevents

import (
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

// The changes of a Workspace's members and standing that its people are told of. Each belongs to its
// Workspace, and none is Projected: no Event row, no automation trigger, no webhook. Each is
// published in the transaction of the change it reports, so it exists iff the change commits.
const (
	// NameInvitationCreated: an Invitation to the Workspace was made or renewed.
	NameInvitationCreated = "invitation.created"
	// NameWorkspaceSecondFactorRequired: the Workspace's Two-factor requirement was switched on
	// (ADR 0020).
	NameWorkspaceSecondFactorRequired = "workspace.second_factor_required"
	// NameWorkspaceMarketingEmailArmed: arming marketing email locked the Two-factor requirement.
	NameWorkspaceMarketingEmailArmed = "workspace.marketing_email_armed"
	// NameMembershipSecondFactorReminderDue: the grace of a Member without a Second factor ends
	// soon, and the reminder of that grace was claimed (ADR 0020).
	NameMembershipSecondFactorReminderDue = "membership.second_factor_reminder_due"
	// NameWorkspaceSuspended: the Workspace was suspended (ADR 0007).
	NameWorkspaceSuspended = "workspace.suspended"
	// NameJoinDomainLost: a verified Join domain of the Workspace lost its verification, by a
	// re-check or by a hand-over to another Workspace (ADR 0051).
	NameJoinDomainLost = "join_domain.lost"
	// NameWorkspaceAbuseWarned: a Sending domain of the Workspace went over a limit of the
	// deliverability warning, and its Owners are to be told (ADR 0273).
	NameWorkspaceAbuseWarned = "workspace.abuse_warned"
)

// InvitationCreated is an Invitation of Email to the Workspace by the User InvitedBy (0 for
// none), with the one-time Token of its link: the token is stored hashed, so the event is the
// one place it is kept until it is mailed.
type InvitationCreated struct {
	WorkspaceID  int64  `json:"workspaceId"`
	InvitationID int64  `json:"invitationId"`
	Email        string `json:"email"`
	Token        string `json:"token"`
	InvitedBy    int64  `json:"invitedBy,omitempty"`
}

func (*InvitationCreated) EventName() string  { return NameInvitationCreated }
func (*InvitationCreated) EventVersion() int  { return 1 }
func (e *InvitationCreated) Workspace() int64 { return e.WorkspaceID }

// SecondFactorRequired is the Workspace's Two-factor requirement switched on. Who has no Second
// factor is read when it is handled, so a requirement switched off again in between asks no one.
type SecondFactorRequired struct {
	WorkspaceID int64 `json:"workspaceId"`
}

func (*SecondFactorRequired) EventName() string  { return NameWorkspaceSecondFactorRequired }
func (*SecondFactorRequired) EventVersion() int  { return 1 }
func (e *SecondFactorRequired) Workspace() int64 { return e.WorkspaceID }

// MarketingEmailArmed records who belonged to the Workspace when its Two-factor requirement
// locked. PriorArming means the lock was applied during an upgrade for marketing already armed.
type MarketingEmailArmed struct {
	WorkspaceID   int64   `json:"workspaceId"`
	MembershipIDs []int64 `json:"membershipIds"`
	PriorArming   bool    `json:"priorArming,omitempty"`
}

func (*MarketingEmailArmed) EventName() string  { return NameWorkspaceMarketingEmailArmed }
func (*MarketingEmailArmed) EventVersion() int  { return 1 }
func (e *MarketingEmailArmed) Workspace() int64 { return e.WorkspaceID }

// SecondFactorReminderDue is the claimed reminder of the Membership MembershipID, whose grace
// under the Workspace's Two-factor requirement ends at Deadline.
type SecondFactorReminderDue struct {
	WorkspaceID  int64     `json:"workspaceId"`
	MembershipID int64     `json:"membershipId"`
	Deadline     time.Time `json:"deadline"`
}

func (*SecondFactorReminderDue) EventName() string  { return NameMembershipSecondFactorReminderDue }
func (*SecondFactorReminderDue) EventVersion() int  { return 1 }
func (e *SecondFactorReminderDue) Workspace() int64 { return e.WorkspaceID }

// WorkspaceSuspended is the Workspace suspended. Why and by whom is on the Workspace, read when
// it is handled, so a suspension lifted in between tells no one.
type WorkspaceSuspended struct {
	WorkspaceID int64 `json:"workspaceId"`
}

func (*WorkspaceSuspended) EventName() string  { return NameWorkspaceSuspended }
func (*WorkspaceSuspended) EventVersion() int  { return 1 }
func (e *WorkspaceSuspended) Workspace() int64 { return e.WorkspaceID }

// JoinDomainLost is the Join domain Domain of the Workspace no longer verified; Record is the
// DNS record that proves it again.
type JoinDomainLost struct {
	WorkspaceID  int64  `json:"workspaceId"`
	JoinDomainID int64  `json:"joinDomainId"`
	Domain       string `json:"domain"`
	Record       string `json:"record"`
}

func (*JoinDomainLost) EventName() string  { return NameJoinDomainLost }
func (*JoinDomainLost) EventVersion() int  { return 1 }
func (e *JoinDomainLost) Workspace() int64 { return e.WorkspaceID }

// NameWorkspaceCreated is the name of the event of a Workspace and its first Owner Membership
// created. Like the others it is no Projected event (no Event row, no Rule, no Webhook); the
// Instance activity sees it (ADR 0231). UserID is the User who acted, 0 for a fact the system caused.
const NameWorkspaceCreated = "workspace.created"

// WorkspaceCreated is a Workspace and its first Owner Membership created by the User UserID.
type WorkspaceCreated struct {
	events.OfOrganization

	WorkspaceID int64     `json:"workspaceId"`
	UserID      int64     `json:"userId,omitempty"`
	OccurredAt  time.Time `json:"occurredAt"`
}

func (*WorkspaceCreated) EventName() string  { return NameWorkspaceCreated }
func (*WorkspaceCreated) EventVersion() int  { return 1 }
func (e *WorkspaceCreated) Workspace() int64 { return e.WorkspaceID }

// AbuseWarned is the deliverability warning of a breach on the Workspace's Sending domain Domain
// (ADR 0273), worded as it was found: the breached rate's name (Metric), its value and its limit as
// percentages, and the counts behind the rate. One goes out per episode. It belongs to its Workspace
// and is not Projected: no Event row, no automation trigger, no webhook.
type AbuseWarned struct {
	WorkspaceID int64  `json:"workspaceId"`
	Domain      string `json:"domain"`
	Metric      string `json:"metric"`
	Rate        string `json:"rate"`
	Limit       string `json:"limit"`
	Count       int64  `json:"count"`
	Total       int64  `json:"total"`
}

func (*AbuseWarned) EventName() string  { return NameWorkspaceAbuseWarned }
func (*AbuseWarned) EventVersion() int  { return 1 }
func (e *AbuseWarned) Workspace() int64 { return e.WorkspaceID }
