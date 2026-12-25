package messagetoken

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Associated data separates Destination tokens from stored secrets and binds each token to its
// purpose. These values are part of the mailed link format and must stay stable.
const (
	unsubscribePurpose  = "sphericon:destination-link:v1:unsubscribe"
	confirmationPurpose = "sphericon:destination-link:v1:confirmation"
)

func (t *Tracker) sealDestination(purpose string, claims any) (string, error) {
	plain, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("encode Destination claims: %w", err)
	}
	return t.cipher.SealToken(plain, purpose)
}

func (t *Tracker) openDestination(purpose, token string, claims any) error {
	plain, err := t.cipher.OpenToken(token, purpose)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrLinkInvalid, err)
	}
	if err := json.Unmarshal(plain, claims); err != nil {
		return ErrLinkInvalid.With(i18n.Raw("invalid Destination claims"))
	}
	return nil
}

// confirmTTL is how long a double-opt-in confirmation link stays valid. Unlike
// the eternal unsubscribe/tracking tokens, a confirmation link expires (ADR 0013):
// stale consent should not be confirmable weeks later, and never-confirmed tokens
// become purgeable. An expired link routes the recipient to "request a new one".
const confirmTTL = 7 * 24 * time.Hour

type unsubClaims struct {
	Channel     string `json:"ch"`
	Source      string `json:"src"`
	Destination string `json:"dest"`
	WorkspaceID int64  `json:"ws,string"`
	ContactID   int64  `json:"cid,string"`
	BroadcastID int64  `json:"bid,string"`
	// MessageID is absent when the opt-out names no received message.
	MessageID int64 `json:"mid,string,omitempty"`
	// Captured marks a link of a Captured message.
	Captured bool `json:"captured,omitempty"`
}

type confirmClaims struct {
	ExpiresAt               int64                        `json:"exp"`
	FormEngagementConsentAt int64                        `json:"formEngagementConsentAt,omitempty"`
	Form                    *linktarget.ConfirmationForm `json:"form,omitempty"`

	Destination string `json:"dest"`
	WorkspaceID int64  `json:"ws,string"`
	ContactID   int64  `json:"cid,string"`
	Captured    bool   `json:"captured,omitempty"`
}

// target is the link the claims name: a token that names no address or no Workspace is no link of
// ours.
func (c confirmClaims) target() (linktarget.Confirmation, error) {
	switch {
	case c.Destination == "":
		return linktarget.Confirmation{}, ErrLinkInvalid.With(i18n.Raw("missing dest claim"))
	case c.WorkspaceID == 0:
		return linktarget.Confirmation{}, ErrLinkInvalid.With(i18n.Raw("missing ws claim"))
	}
	return linktarget.Confirmation{Destination: c.Destination, WorkspaceID: c.WorkspaceID, ContactID: c.ContactID, FormEngagementConsentAt: c.FormEngagementConsentAt, Form: c.Form, Captured: c.Captured}, nil
}

// unsubToken seals a scoped unsubscribe token.
func (t *Tracker) unsubToken(target linktarget.Unsubscribe) (string, error) {
	return t.sealDestination(unsubscribePurpose, unsubClaims{
		Channel:     string(target.Channel),
		Source:      target.Source.String(),
		Destination: target.Destination,
		WorkspaceID: target.WorkspaceID,
		ContactID:   target.ContactID,
		BroadcastID: target.BroadcastID,
		MessageID:   target.OutboundMessageID,
		Captured:    target.Captured,
	})
}

// ErrLinkInvalid is a malformed link token, a token that fails authentication or one missing a
// required claim.
var ErrLinkInvalid = validation.InvalidReference("tracking: invalid link token", i18n.ErrorsTrackingLinkInvalid)

// ErrLinkExpired is a Destination link past its TTL (KindGone). A broken or forged link stays
// ErrLinkInvalid.
var ErrLinkExpired = validation.Gone("tracking: destination link expired", i18n.ErrorsTrackingLinkExpired)

// DecodeUnsub validates a scoped-unsubscribe token and returns its target; a token that does
// not stand is ErrLinkInvalid.
func (t *Tracker) DecodeUnsub(token string) (linktarget.Unsubscribe, error) {
	var c unsubClaims
	if err := t.openDestination(unsubscribePurpose, token, &c); err != nil {
		return linktarget.Unsubscribe{}, err
	}
	// The claim uses the Sending source's text form.
	source, err := validation.ParseSendingSource(c.Source)
	if err != nil {
		return linktarget.Unsubscribe{}, ErrLinkInvalid.With(i18n.Raw("missing or invalid src claim"))
	}
	channel, ok := channels.Parse(c.Channel)
	if !ok {
		return linktarget.Unsubscribe{}, ErrLinkInvalid.With(i18n.Raw("missing or unknown ch claim"))
	}
	if c.WorkspaceID == 0 {
		return linktarget.Unsubscribe{}, ErrLinkInvalid.With(i18n.Raw("missing ws claim"))
	}
	return linktarget.Unsubscribe{
		Channel: channel, Source: source, Destination: c.Destination,
		WorkspaceID: c.WorkspaceID, ContactID: c.ContactID, BroadcastID: c.BroadcastID,
		OutboundMessageID: c.MessageID, Captured: c.Captured,
	}, nil
}

// confirmToken seals a confirmation token that expires seven days after issue.
func (t *Tracker) confirmToken(target linktarget.Confirmation) (string, error) {
	return t.sealDestination(confirmationPurpose, confirmClaims{
		ExpiresAt:               t.now().Add(confirmTTL).Unix(),
		Destination:             target.Destination,
		WorkspaceID:             target.WorkspaceID,
		ContactID:               target.ContactID,
		FormEngagementConsentAt: target.FormEngagementConsentAt, Form: target.Form,
		Captured: target.Captured,
	})
}

// DecodeConfirm validates a confirmation token. An expired link cannot confirm and returns
// ErrLinkExpired so its recipient can ask for a replacement.
func (t *Tracker) DecodeConfirm(token string) (linktarget.Confirmation, error) {
	target, expired, err := t.DecodeConfirmLink(token)
	if expired {
		return linktarget.Confirmation{}, ErrLinkExpired
	}
	return target, err
}

// DecodeConfirmLink also reads the target of an authenticated, expired confirmation link so its
// Workspace can offer a replacement (ADR 0013).
func (t *Tracker) DecodeConfirmLink(token string) (linktarget.Confirmation, bool, error) {
	var c confirmClaims
	if err := t.openDestination(confirmationPurpose, token, &c); err != nil {
		return linktarget.Confirmation{}, false, err
	}
	if c.ExpiresAt == 0 {
		return linktarget.Confirmation{}, false, ErrLinkInvalid.With(i18n.Raw("missing exp claim"))
	}
	target, err := c.target()
	if err != nil {
		return linktarget.Confirmation{}, false, err
	}
	return target, t.now().Unix() >= c.ExpiresAt, nil
}
