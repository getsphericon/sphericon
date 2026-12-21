package unsubscriberecording

import "github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"

// PreferenceTracking is the public Engagement tracking consent and how a grant can proceed.
type PreferenceTracking struct {
	State       engagementtracking.Reading
	Effective   engagementtracking.Decision
	Grant       Grant
	GrantReason *WideningReason
}

func preferenceTracking(consent engagementtracking.Consent, page PreferenceView, proven bool) *PreferenceTracking {
	tracking := &PreferenceTracking{State: consent.State, Effective: consent.Effective, Grant: GrantUnavailable}
	if page.HasContact {
		if proven {
			tracking.Grant = GrantDirect
		} else {
			tracking.Grant, tracking.GrantReason = page.Grant, page.WideningReason
		}
	}
	return tracking
}
