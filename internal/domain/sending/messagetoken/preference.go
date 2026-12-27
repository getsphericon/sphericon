package messagetoken

import (
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

const preferencePurpose = "sphericon:destination-link:v1:preference"
const preferenceTTL = 7 * 24 * time.Hour

// narrowingPurpose binds the token a customer's server gets for its own signed-in person (ADR 0278)
// to that use: a purpose of its own, so no other reader of a Destination token opens it, and it opens
// in no other reader of this package's.
const narrowingPurpose = "sphericon:destination-link:v1:preference-narrowing"

// NarrowingLinkTTL is how long a Preference page link of the external API stays valid (ADR 0278).
const NarrowingLinkTTL = 24 * time.Hour

type narrowingClaims struct {
	ExpiresAt   int64            `json:"exp"`
	WorkspaceID int64            `json:"ws,string"`
	Channel     channels.Channel `json:"ch"`
	Destination string           `json:"dest"`
}

// NarrowingURL seals the link a customer's server hands to a person signed in to its product: it
// opens the Preference page of one email Destination for NarrowingLinkTTL and only narrows (ADR
// 0278). It names the Workspace, the Channel and the Destination, and no message, source or action.
// It is never proof of the address: ReadPreference marks what it opens as Narrowing, which no
// widening reads as proof.
func (t *Tracker) NarrowingURL(target linktarget.Preference) (NarrowingLink, error) {
	expiresAt := time.Unix(t.now().Add(NarrowingLinkTTL).Unix(), 0).UTC()
	token, err := t.sealDestination(narrowingPurpose, narrowingClaims{
		ExpiresAt: expiresAt.Unix(), WorkspaceID: target.WorkspaceID, Channel: channels.Email, Destination: target.Destination,
	})
	if err != nil {
		return NarrowingLink{}, err
	}
	return NarrowingLink{URL: paths.UnsubscribeEndpoint.Link(token).On(t.base), ExpiresAt: expiresAt}, nil
}

// NarrowingLink is the link of the external API and when it stops opening the page.
type NarrowingLink struct {
	URL       string
	ExpiresAt time.Time
}

type preferenceClaims struct {
	ExpiresAt     int64            `json:"exp"`
	WorkspaceID   int64            `json:"ws,string"`
	Channel       channels.Channel `json:"ch"`
	Destination   string           `json:"dest"`
	IntegrationID int64            `json:"integration,string,omitempty"`
	Captured      bool             `json:"captured,omitempty"`
}

// PreferenceURL seals a fresh link for the recipient's Preference page.
func (t *Tracker) PreferenceURL(target linktarget.Preference) (string, error) {
	token, err := t.sealDestination(preferencePurpose, preferenceClaims{
		ExpiresAt: t.now().Add(preferenceTTL).Unix(), WorkspaceID: target.WorkspaceID,
		Channel: target.Channel, Destination: target.Destination, IntegrationID: target.IntegrationID,
		Captured: target.Captured,
	})
	if err != nil {
		return "", err
	}
	return paths.UnsubscribeEndpoint.Link(token).On(t.base), nil
}

// ReadPreference authenticates either kind of link accepted by the Preference page.
func (t *Tracker) ReadPreference(token string) (UnsubLink, error) {
	var c preferenceClaims
	if err := t.openDestination(preferencePurpose, token, &c); err != nil {
		if link, ok, err := t.readNarrowing(token); ok {
			return link, err
		}
		return t.ReadUnsub(token)
	}
	if c.ExpiresAt == 0 || c.WorkspaceID <= 0 || c.Destination == "" {
		return UnsubLink{}, ErrLinkInvalid
	}
	if !c.validChannel() {
		return UnsubLink{}, ErrLinkInvalid
	}
	link := UnsubLink{
		WorkspaceID: c.WorkspaceID, fresh: true, integrationID: c.IntegrationID,
		target: linktarget.Unsubscribe{WorkspaceID: c.WorkspaceID, Channel: c.Channel, Destination: c.Destination, Captured: c.Captured},
	}
	if t.now().Unix() >= c.ExpiresAt {
		return UnsubLink{WorkspaceID: c.WorkspaceID}, ErrLinkExpired
	}
	return link, nil
}

// readNarrowing reads token as the link of the external API; ok is false for any other token. An
// expired one is a link that leads nowhere, ErrLinkInvalid: its page says to ask for a new one where
// it came from, and none is sent from here.
func (t *Tracker) readNarrowing(token string) (link UnsubLink, ok bool, err error) {
	var c narrowingClaims
	if err := t.openDestination(narrowingPurpose, token, &c); err != nil {
		// Not a token of this kind: the next reader decides.
		return UnsubLink{}, false, nil //nolint:nilerr // the token is another kind's, not a failure
	}
	if c.ExpiresAt == 0 || c.WorkspaceID <= 0 || c.Destination == "" || !c.Channel.Valid() || t.now().Unix() >= c.ExpiresAt {
		return UnsubLink{}, true, ErrLinkInvalid
	}
	switch c.Channel {
	case channels.Email:
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		return UnsubLink{}, true, ErrLinkInvalid
	}
	return UnsubLink{
		WorkspaceID: c.WorkspaceID, narrowing: true,
		target: linktarget.Unsubscribe{WorkspaceID: c.WorkspaceID, Channel: c.Channel, Destination: c.Destination},
	}, true, nil
}

func (c preferenceClaims) validChannel() bool {
	switch c.Channel {
	case channels.Email:
		return c.IntegrationID == 0
	case channels.Telegram:
		return c.IntegrationID > 0
	case channels.SMS, channels.WhatsApp:
		return false
	}
	return false
}

// Fresh reports whether this is a verified fresh Preference page token.
func (l UnsubLink) Fresh() bool { return l.fresh }

// IntegrationID is the Telegram Integration of a fresh Preference page token.
func (l UnsubLink) IntegrationID() int64 { return l.integrationID }

// Narrowing reports whether this is the link of the external API (ADR 0278): it never proves its
// Destination, whatever the Workspace or its message history says.
func (l UnsubLink) Narrowing() bool { return l.narrowing }
