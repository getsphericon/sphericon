package unsubscriberecording

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

// ErrLinkNotFound means the link names another Workspace than the Tracking host it came in on
// (ADR 0038): it is not found there, as an open or a click of another Workspace's message is.
var ErrLinkNotFound = errors.New("unsubscriberecording: link not found")

// ErrLinkInvalid means the token of a link is not one of ours or does not authenticate.
var ErrLinkInvalid = errors.New("unsubscriberecording: invalid link")

// OpenPreference checks that the Preference page link token may open on host. It is
// messagetoken.ErrLinkExpired for an expired link of this host's Workspace (its page asks for a new
// one), ErrLinkNotFound for a link of another Workspace, and ErrLinkInvalid for a token that is not a
// link of ours.
func (u *Link) OpenPreference(token string, host int64) error {
	link, err := u.tracker.ReadPreference(token)
	if errors.Is(err, messagetoken.ErrLinkExpired) {
		if !linktarget.OnHost(host, link.WorkspaceID) {
			return ErrLinkNotFound
		}
		return err
	}
	if err != nil {
		return ErrLinkInvalid
	}
	if !linktarget.OnHost(host, link.WorkspaceID) {
		return ErrLinkNotFound
	}
	return nil
}

// OpenConfirmation checks that the confirmation link token may open on host. An expired link still
// names its Workspace and Contact, and opens: its page reads that it expired and offers a new one
// (ADR 0013). ErrLinkNotFound is a link of another Workspace, ErrLinkInvalid a token that is not a
// link of ours.
func (u *Link) OpenConfirmation(token string, host int64) error {
	target, _, err := u.tracker.DecodeConfirmLink(token)
	if err != nil {
		return ErrLinkInvalid
	}
	if !linktarget.OnHost(host, target.WorkspaceID) {
		return ErrLinkNotFound
	}
	return nil
}

// HostedLink is a signed link as received on a Tracking host or the Instance host.
type HostedLink struct {
	Token           string
	HostWorkspaceID int64
}

// UnsubscribeOneClick performs the opt-out of the unsubscribe link token, the target of the mailbox
// provider's one-click POST (RFC 8058), recorded `one_click`, when the link may act on host
// (ErrLinkNotFound, ErrLinkInvalid). A link of another Channel, which no `List-Unsubscribe` header
// carries, records as its page does. A test link, a Test send's or a Preview's (ADR 0256), is
// answered as a live one and records nothing.
func (u *Link) UnsubscribeOneClick(ctx context.Context, in HostedLink, scopeFor func(int64) *scoped.Scoped) error {
	link, err := u.tracker.ReadUnsub(in.Token)
	if err != nil {
		return ErrLinkInvalid
	}
	if !linktarget.OnHost(in.HostWorkspaceID, link.WorkspaceID) {
		return ErrLinkNotFound
	}
	if link.Inert {
		return nil
	}
	if err := u.record(ctx, scopeFor(link.WorkspaceID), link.Target(), events.UnsubscribedByOneClick); err != nil {
		return fmt.Errorf("one-click unsubscribe, workspace %d, contact %d, source %s: %w", link.WorkspaceID, link.Target().ContactID, link.Target().Source.String(), err)
	}
	return nil
}
