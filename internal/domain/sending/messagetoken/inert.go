package messagetoken

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"

	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// An inert token (ADR 0256) is the open, click or unsubscribe token of a mail that is a Test send or
// a Preview: signed like the others and naming its Workspace (and, for a click, its signed
// destination), but no Outbound message, Contact or Broadcast to act on. Each kind has an audience
// of its own, which a live token never carries, so a reader tells an inert token from a live one
// by the token alone and refuses an inert token of another kind.
const (
	inertOpenAudience  = "inert-open"
	inertClickAudience = "inert-click"
	inertUnsubAudience = "inert-unsubscribe"
)

type inertClaims struct {
	jwt.RegisteredClaims

	WorkspaceID int64  `json:"ws,string"`
	Destination string `json:"dest,omitempty"`
}

func (t *Tracker) inertToken(audience string, workspaceID int64, dest string) (string, error) {
	return t.sign(&inertClaims{
		Audience:    jwt.ClaimStrings{audience},
		WorkspaceID: workspaceID,
		Destination: dest,
	})
}

func (t *Tracker) decodeInert(token, audience string) (inertClaims, error) {
	var c inertClaims
	if err := t.parse(token, &c, jwt.WithAudience(audience)); err != nil {
		return inertClaims{}, err
	}
	if c.WorkspaceID == 0 {
		return inertClaims{}, errors.New("tracking: missing ws claim")
	}
	return c, nil
}

// inertURL is the link on endpoint to the inert token of audience for workspaceID, signing dest.
func (t *Tracker) inertURL(endpoint applink.Endpoint, audience string, workspaceID int64, dest string) (string, error) {
	token, err := t.inertToken(audience, workspaceID, dest)
	if err != nil {
		return "", err
	}
	return endpoint.Link(token).On(t.base), nil
}

// InertOpenURL is the open pixel URL of a Test send or a Preview in workspaceID: it records nothing.
func (t *Tracker) InertOpenURL(workspaceID int64) (string, error) {
	return t.inertURL(paths.OpenEndpoint, inertOpenAudience, workspaceID, "")
}

// InertClickURL wraps dest for a Test send or a Preview: it redirects to dest and records nothing.
func (t *Tracker) InertClickURL(workspaceID int64, dest string) (string, error) {
	return t.inertURL(paths.ClickEndpoint, inertClickAudience, workspaceID, dest)
}

// InertUnsubscribeURL is the unsubscribe link of a Test send or a Preview: its page says it was a
// test, and it unsubscribes no one.
func (t *Tracker) InertUnsubscribeURL(workspaceID int64) (string, error) {
	return t.inertURL(paths.UnsubscribeEndpoint, inertUnsubAudience, workspaceID, "")
}

// InertInstrument is Instrument for a Test send or a Preview in workspaceID: the links of body,
// except those in keep, go through inert click URLs and the pixel is the inert open one, so nothing
// they are followed to records anything (ADR 0256).
func (t *Tracker) InertInstrument(body string, workspaceID int64, keep ...string) (string, error) {
	open, err := t.InertOpenURL(workspaceID)
	if err != nil {
		return body, err
	}
	return t.instrument(body, open, func(dest string) (string, error) { return t.InertClickURL(workspaceID, dest) }, keep), nil
}

// Open is what an open token names: a live one the Outbound message, an inert one only its
// Workspace (Message.ID is 0).
type Open struct {
	Inert   bool
	Message Message
}

// Click is what a click token names, with the destination it signs.
type Click struct {
	Inert       bool
	Message     Message
	Destination string
}

// UnsubLink is the Destination link accepted by the Preference page. A live link has a Target;
// an inert one names only its Workspace. WorkspaceID lets a Tracking host refuse another
// Workspace's link. Only ReadPreference accepts the fresh link kind.
type UnsubLink struct {
	Inert         bool
	WorkspaceID   int64
	target        linktarget.Unsubscribe
	fresh         bool
	narrowing     bool
	integrationID int64
}

// Target returns the authenticated claims of a live link, or a zero target for an inert link.
func (l UnsubLink) Target() linktarget.Unsubscribe { return l.target }

// readInert reads token as an inert one of audience, built into a T by inert, and otherwise as a
// live one, built by live: every kind reads its inert form first, which a live token never has.
func readInert[T any](t *Tracker, token, audience string, inert func(inertClaims) (T, error), live func() (T, error)) (T, error) {
	if c, err := t.decodeInert(token, audience); err == nil {
		return inert(c)
	}
	return live()
}

// ReadOpen validates an open token, live or inert, and says which it is.
func (t *Tracker) ReadOpen(token string) (Open, error) {
	return readInert(t, token, inertOpenAudience,
		func(c inertClaims) (Open, error) {
			return Open{Inert: true, Message: Message{WorkspaceID: c.WorkspaceID}}, nil
		},
		func() (Open, error) {
			m, err := t.Decode(token)
			return Open{Message: m}, err
		})
}

// ReadClick validates a click token, live or inert, and says which it is. The destination of an
// inert click is checked as a live one's is.
func (t *Tracker) ReadClick(token string) (Click, error) {
	return readInert(t, token, inertClickAudience,
		func(c inertClaims) (Click, error) {
			if !Trackable(c.Destination) {
				return Click{}, errors.New("tracking: missing or invalid dest claim")
			}
			return Click{Inert: true, Message: Message{WorkspaceID: c.WorkspaceID}, Destination: c.Destination}, nil
		},
		func() (Click, error) {
			m, dest, err := t.DecodeClick(token)
			return Click{Message: m, Destination: dest}, err
		})
}

// ReadUnsub validates an unsubscribe token, live or inert, and says which it is; one that does not
// stand is ErrLinkInvalid.
func (t *Tracker) ReadUnsub(token string) (UnsubLink, error) {
	return readInert(t, token, inertUnsubAudience,
		func(c inertClaims) (UnsubLink, error) { return UnsubLink{Inert: true, WorkspaceID: c.WorkspaceID}, nil },
		func() (UnsubLink, error) {
			target, err := t.DecodeUnsub(token)
			return UnsubLink{WorkspaceID: target.WorkspaceID, target: target}, err
		})
}
