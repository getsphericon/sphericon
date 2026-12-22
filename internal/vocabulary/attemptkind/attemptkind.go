// Package attemptkind names the flows whose failed attempts the throttle counts (an auth attempt row per flow).
package attemptkind

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is a flow whose attempts are throttled.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Kind string

const (
	Login                Kind = "login"
	StaffLogin           Kind = "staff_login"
	PasswordReset        Kind = "password_reset"
	SignUp               Kind = "sign_up"
	EmailChange          Kind = "email_change"
	TestSendUser         Kind = "test_send_user"
	TestSendWorkspace    Kind = "test_send_workspace"
	Confirmation         Kind = "confirmation"
	ConfirmationInstance Kind = "confirmation_instance"
)

// kindOrder is every Kind, in the order of the closed list.
var kindOrder = closedset.Order[Kind]{
	Login:                0,
	StaffLogin:           1,
	PasswordReset:        2,
	SignUp:               3,
	EmailChange:          4,
	TestSendUser:         5,
	TestSendWorkspace:    6,
	Confirmation:         7,
	ConfirmationInstance: 8,
}

// Values is every Kind as a string, for the ent enum columns typed with it.
func (Kind) Values() []string { return kindOrder.Values() }
