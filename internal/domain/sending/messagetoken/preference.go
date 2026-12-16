package messagetoken

import (
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

const preferencePurpose = "sphericon:destination-link:v1:preference"
const preferenceTTL = 7 * 24 * time.Hour

type preferenceClaims struct {
	ExpiresAt     int64            `json:"exp"`
	WorkspaceID   int64            `json:"ws,string"`
	Channel       channels.Channel `json:"ch"`
	Destination   string           `json:"dest"`
	IntegrationID int64            `json:"integration,string,omitempty"`
}

// PreferenceURL seals a fresh link for the recipient's Preference page.
func (t *Tracker) PreferenceURL(target linktarget.Preference) (string, error) {
	token, err := t.sealDestination(preferencePurpose, preferenceClaims{
		ExpiresAt: t.now().Add(preferenceTTL).Unix(), WorkspaceID: target.WorkspaceID,
		Channel: target.Channel, Destination: target.Destination, IntegrationID: target.IntegrationID,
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
		target: linktarget.Unsubscribe{WorkspaceID: c.WorkspaceID, Channel: c.Channel, Destination: c.Destination},
	}
	if t.now().Unix() >= c.ExpiresAt {
		return UnsubLink{WorkspaceID: c.WorkspaceID}, ErrLinkExpired
	}
	return link, nil
}

func (c preferenceClaims) validChannel() bool {
	switch c.Channel {
	case channels.Email:
		return c.IntegrationID == 0
	case channels.Telegram:
		return c.IntegrationID > 0
	case channels.SMS:
		return false
	}
	return false
}

// Fresh reports whether this is a verified fresh Preference page token.
func (l UnsubLink) Fresh() bool { return l.fresh }

// IntegrationID is the Telegram Integration of a fresh Preference page token.
func (l UnsubLink) IntegrationID() int64 { return l.integrationID }
