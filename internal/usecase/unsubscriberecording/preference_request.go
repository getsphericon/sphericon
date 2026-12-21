package unsubscriberecording

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferenceactions"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

// freshLinkOption is the proceed state for an older link whose Destination still has a Contact.
func (u *PreferencePage) freshLinkOption(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, link messagetoken.UnsubLink) (grant Grant, reason *WideningReason, err error) {
	availability, err := u.actions.FreshLinkOption(ctx, s, target, link)
	if err != nil {
		return "", nil, err
	}
	switch availability {
	case preferenceactions.FreshLinkAvailable:
		return GrantFreshLink, nil, nil
	case preferenceactions.FreshLinkCannotDeliver:
		return GrantUnavailable, new(WideningCannotDeliver), nil
	case preferenceactions.FreshLinkNoSender:
		return GrantUnavailable, new(WideningNoSender), nil
	case preferenceactions.FreshLinkUnavailable:
		return GrantUnavailable, nil, nil
	}
	return GrantUnavailable, nil, nil
}
