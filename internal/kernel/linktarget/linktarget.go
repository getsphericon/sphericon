// Package linktarget names what an unsubscribe link and a confirmation link carry: the opt-out or
// the Confirmation they record, sealed into the link's token by internal/domain/sending/messagetoken
// and recorded by internal/usecase/unsubscriberecording and internal/domain/contacts/confirmations.
// It sits below both, so recording one does not import the tokens.
package linktarget

import (
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// Unsubscribe is the self-describing payload an unsubscribe link carries. The
// opt-out is destination-keyed (ADR 0001), so the link records against the
// destination directly — no contact-row lookup, and it survives the contact being
// deleted between send and click. BroadcastID is set only for broadcast sends
// (for per-broadcast attribution); Source is the Sending source the opt-out
// is scoped to (`broadcasts`, an Automation's, `everything`). Channel is the Channel the
// opt-out is recorded on: a link in a Telegram message unsubscribes on Telegram only (ADR 0077),
// and Destination is that Channel's (the email address, the Telegram user id). OutboundMessageID is
// the message the link sits in, 0 for an opt-out made without a received message. Attribution
// uses that delivery record rather than the Contact, so it survives Erasure anonymously.
type Unsubscribe struct {
	Channel           channels.Channel
	Source            sendingsource.Source
	Destination       string
	WorkspaceID       int64
	ContactID         int64
	BroadcastID       int64
	OutboundMessageID int64
	// Captured says the message carrying the link was captured (ADR 0058): a return or a grant it
	// gives counts only for a send that is captured too. An opt-out it records is not limited.
	Captured bool
}

// ErrInvalidPreference marks a Preference link whose scope or Destination cannot be used.
var ErrInvalidPreference = errors.New("invalid preference link")

// RequireWorkspace refuses a Preference link scoped to another Workspace.
func (u Unsubscribe) RequireWorkspace(workspaceID int64) error {
	if u.WorkspaceID != workspaceID {
		return fmt.Errorf("%w: workspace does not match the link", ErrInvalidPreference)
	}
	return nil
}

// ForMessage scopes a message's unsubscribe target. A text opts its number out of every SMS of
// the Workspace (ADR 0077). Any other message opts its destination out of its own Sending source
// (ADR 0078).
func (u Unsubscribe) ForMessage() Unsubscribe {
	switch u.Channel {
	case channels.SMS:
		u.Source = sendingsource.Everything()
	case channels.Email, channels.Telegram, channels.WhatsApp: // The link keeps the message's own source.
	}
	return u
}

// Confirmation is the payload a double-opt-in confirmation link carries (ADR
// 0013). Like the opt-out, the confirmation is destination-keyed and not
// source-scoped: confirming an address makes it mailable across sources, so the
// link records against the destination directly (no contact-row lookup) and
// survives the contact being deleted between send and click.
type Confirmation struct {
	Destination string
	WorkspaceID int64
	ContactID   int64
	// FormEngagementConsentAt is the Unix time of an explicit form permission awaiting confirmation.
	FormEngagementConsentAt int64
	Form                    *ConfirmationForm
	// Captured says the message carrying the link was captured (ADR 0058).
	Captured bool
}

// ConfirmationForm is the originating filling's trusted report attribution.
type ConfirmationForm struct {
	ID        int64  `json:"id,string"`
	VersionID int64  `json:"versionId,string"`
	Device    string `json:"device"`
	Filling   string `json:"filling"`
	// FilledAt is the Unix time the filling was submitted: the day its Confirmation counts on.
	FilledAt int64 `json:"filledAt"`
}

// Preference is the Destination a fresh Preference page link proves.
type Preference struct {
	WorkspaceID   int64
	Channel       channels.Channel
	Destination   string
	IntegrationID int64
	// Captured says the message carrying the link was captured (ADR 0058).
	Captured bool
}

// OnHost reports whether a link or a message of workspaceID may act on host, the Workspace whose
// Tracking host the request came in on: always on the Instance's own host (0), and on a Tracking host
// only for that host's Workspace (ADR 0038).
func OnHost(host, workspaceID int64) bool {
	return host == 0 || host == workspaceID
}
