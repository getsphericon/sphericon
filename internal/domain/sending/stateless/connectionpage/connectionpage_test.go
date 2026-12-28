package connectionpage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionpage"
)

func TestOfIsThePageTheConsoleLooksAfterTheConnectionOn(t *testing.T) {
	connection := connectionpage.Connection{WorkspaceID: 1, ConnectionID: 7, ProviderID: "example"}
	const account = "/workspaces/1/settings/sending-providers/example/accounts/7"
	for name, tc := range map[string]struct {
		provider connectionpage.Provider
		want     string
	}{
		"one that sends":                   {connectionpage.Provider{Sends: true}, account},
		"one that sends and brings events": {connectionpage.Provider{Sends: true, Adapter: true, AdAudiences: true}, account},
		"a data source":                    {connectionpage.Provider{Adapter: true}, "/workspaces/1/settings/data-sources/platforms/example?connectionId=7"},
		"a data source and ad platform":    {connectionpage.Provider{Adapter: true, AdAudiences: true}, "/workspaces/1/settings/data-sources/platforms/example?connectionId=7"},
		"an ad platform":                   {connectionpage.Provider{AdAudiences: true}, "/workspaces/1/settings/ad-platforms/7"},
		"one the catalog does not list":    {connectionpage.Provider{}, account},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, connectionpage.Of(connection, tc.provider).String())
		})
	}
}
