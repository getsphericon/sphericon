package events

// NameStaffInvitationIssued identifies a Staff invitation issued or reissued on the Instance.
const NameStaffInvitationIssued = "staff_invitation.issued"

// StaffInvitationIssued identifies the invitation and its specific generation. The activation
// link itself is held only by the invitation owner.
type StaffInvitationIssued struct {
	InvitationID int64  `json:"invitationId"`
	Generation   string `json:"generation"`
}

func (*StaffInvitationIssued) EventName() string { return NameStaffInvitationIssued }
func (*StaffInvitationIssued) EventVersion() int { return 1 }
