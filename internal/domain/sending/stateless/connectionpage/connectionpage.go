// Package connectionpage says on which page of the console a Connection is looked after, as
// connectionPageLink (src/components/sending-setup/senderLink.ts) says for the console: an account
// that sends nothing has it among the Data sources or the Ad platforms, any other has its own.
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
}

// Provider is what the catalog says of the Connection's Provider, the zero value for one it does
// not list.
type Provider struct {
	// Sends is that it sends on some Channel.
	Sends bool
	// Adapter is a Data source that brings something in: events, subscriptions or an import. A database
	// that takes a Warehouse feed is looked after among them too.
	Adapter bool
	// AdAudiences is an Ad platform.
	AdAudiences bool
}

// Of is the page of c.
func Of(c Connection, p Provider) applink.Link {
	workspace, id := strconv.FormatInt(c.WorkspaceID, 10), strconv.FormatInt(c.ConnectionID, 10)
	switch {
	case p.Sends:
	case p.Adapter:
		return pagelinks.WorkspacesWorkspaceIdSettingsDataSourcesPlatformsPlatformConnectionsConnectionId(
			workspace, string(c.ProviderID), id)
	case p.AdAudiences:
		return pagelinks.WorkspacesWorkspaceIdSettingsAdPlatformsConnectionId(workspace, id)
	}
	return pagelinks.WorkspacesWorkspaceIdSettingsSendingProvidersProviderIdAccountsAccountId(workspace, string(c.ProviderID), id)
}
