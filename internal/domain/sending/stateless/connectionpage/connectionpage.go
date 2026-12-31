// Package connectionpage says on which page of the frontend a Connection is looked after, as
// connectionPageLink (src/components/sending-setup/senderLink.ts) says for the frontend: an account
// that sends has it among the Sending providers, any other among the integrations.
package connectionpage

import (
	"strconv"

	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Connection names the Connection whose page is asked for.
type Connection struct {
	WorkspaceID, ConnectionID int64
	ProviderID                providers.ID
	// HasSender is that an Integration sends through it, enabled or not.
	HasSender bool
}

// Provider is what the catalog says of the Connection's Provider, the zero value for one it does
// not list.
type Provider struct {
	Listed bool
	// Sends is that it sends messages, on a Channel of the app or not.
	Sends bool
}

// Of is the page of c. A Provider sends by what the catalog says of it, and one the catalog no longer
// lists by whether the Connection has a sender.
func Of(c Connection, p Provider) applink.Link {
	workspace, id := strconv.FormatInt(c.WorkspaceID, 10), strconv.FormatInt(c.ConnectionID, 10)
	sends := p.Sends
	if !p.Listed {
		sends = c.HasSender
	}
	if sends {
		return pagelinks.WorkspacesWorkspaceIdSettingsSendingProvidersProviderIdAccountsAccountId(workspace, string(c.ProviderID), id)
	}
	return pagelinks.WorkspacesWorkspaceIdSettingsIntegrationsProviderIdConnectionsConnectionId(workspace, string(c.ProviderID), id)
}
