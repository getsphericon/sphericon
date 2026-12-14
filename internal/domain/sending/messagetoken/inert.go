package messagetoken

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"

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

// InertOpenURL is the open pixel URL of a Test send or a Preview in workspaceID: it records nothing.
func (t *Tracker) InertOpenURL(workspaceID int64) (string, error) {
	token, err := t.inertToken(inertOpenAudience, workspaceID, "")
	if err != nil {
		return "", err
	}
	return t.OpenURL(token), nil
}

// InertClickURL wraps dest for a Test send or a Preview: it redirects to dest and records nothing.
func (t *Tracker) InertClickURL(workspaceID int64, dest string) (string, error) {
	token, err := t.inertToken(inertClickAudience, workspaceID, dest)
	if err != nil {
		return "", err
	}
	return paths.ClickEndpoint.Link(token).On(t.base), nil
}

// InertUnsubscribeURL is the unsubscribe link of a Test send or a Preview: its page says it was a
// test, and it unsubscribes no one.
func (t *Tracker) InertUnsubscribeURL(workspaceID int64) (string, error) {
	token, err := t.inertToken(inertUnsubAudience, workspaceID, "")
	if err != nil {
		return "", err
	}
	return paths.UnsubscribeEndpoint.Link(token).On(t.base), nil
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

// UnsubLink is what an unsubscribe token names. A live one has its Target; an inert one only its
// Workspace. WorkspaceID is set for both, so a Tracking host can refuse another Workspace's link.
type UnsubLink struct {
	Inert       bool
	WorkspaceID int64
	Target      linktarget.Unsubscribe
}

// ReadOpen validates an open token, live or inert, and says which it is.
func (t *Tracker) ReadOpen(token string) (Open, error) {
	if c, err := t.decodeInert(token, inertOpenAudience); err == nil {
		return Open{Inert: true, Message: Message{WorkspaceID: c.WorkspaceID}}, nil
	}
	m, err := t.Decode(token)
	if err != nil {
		return Open{}, err
	}
	return Open{Message: m}, nil
}

// ReadClick validates a click token, live or inert, and says which it is. The destination of an
// inert click is checked as a live one's is.
func (t *Tracker) ReadClick(token string) (Click, error) {
	if c, err := t.decodeInert(token, inertClickAudience); err == nil {
		if !Trackable(c.Destination) {
			return Click{}, errors.New("tracking: missing or invalid dest claim")
		}
		return Click{Inert: true, Message: Message{WorkspaceID: c.WorkspaceID}, Destination: c.Destination}, nil
	}
	m, dest, err := t.DecodeClick(token)
	if err != nil {
		return Click{}, err
	}
	return Click{Message: m, Destination: dest}, nil
}

// ReadUnsub validates an unsubscribe token, live or inert, and says which it is; one that does not
// stand is ErrLinkInvalid.
func (t *Tracker) ReadUnsub(token string) (UnsubLink, error) {
	if c, err := t.decodeInert(token, inertUnsubAudience); err == nil {
		return UnsubLink{Inert: true, WorkspaceID: c.WorkspaceID}, nil
	}
	target, err := t.DecodeUnsub(token)
	if err != nil {
		return UnsubLink{}, err
	}
	return UnsubLink{WorkspaceID: target.WorkspaceID, Target: target}, nil
}
