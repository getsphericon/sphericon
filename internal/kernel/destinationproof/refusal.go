package destinationproof

import (
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// ErrPreferenceLinkInvalid refuses a Preference link with no live Workspace in its scope.
var ErrPreferenceLinkInvalid = validation.InvalidReference("preference page: invalid link", i18n.ErrorsTrackingLinkInvalid)

// errFreshLinkRequired refuses a change that needs verified possession of its Destination.
var errFreshLinkRequired = validation.Denied("consent: a fresh link is required", i18n.ErrorsPreferenceFreshLinkRequired)

// Require refuses a widening that lacks proof for the Workspace, Channel and Destination.
func (p Proof) Require(workspaceID int64, channel channels.Channel, destination string) error {
	if !p.Matches(workspaceID, channel, destination) {
		return errFreshLinkRequired
	}
	return nil
}
