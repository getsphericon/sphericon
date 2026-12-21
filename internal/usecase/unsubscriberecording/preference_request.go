package unsubscriberecording

import "github.com/getsphericon/sphericon/internal/domain/sending/preferenceactions"

// freshLinkOption maps the Destination's delivery conditions to the page's widening action.
func freshLinkOption(fresh preferenceactions.FreshLink) (Grant, *WideningReason) {
	switch {
	case fresh.CanRequest:
		return GrantFreshLink, nil
	case fresh.Suppressed:
		return GrantUnavailable, new(WideningCannotDeliver)
	case fresh.NoSender:
		return GrantUnavailable, new(WideningNoSender)
	default:
		return GrantUnavailable, nil
	}
}
