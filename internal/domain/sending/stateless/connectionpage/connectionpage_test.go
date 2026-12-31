package connectionpage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionpage"
)

// The frontend's cases are the same (src/components/sending-setup/senderLink.test.ts).
func TestOfIsThePageTheFrontendLooksAfterTheConnectionOn(t *testing.T) {
	const (
		account     = "/workspaces/1/settings/sending-providers/example/accounts/7"
		integration = "/workspaces/1/settings/integrations/example/connections/7"
	)
	for name, tc := range map[string]struct {
		provider  connectionpage.Provider
		hasSender bool
		want      string
	}{
		"one that sends":                            {connectionpage.Provider{Listed: true, Sends: true}, false, account},
		"one that does not send":                    {connectionpage.Provider{Listed: true}, false, integration},
		"one not listed, with a sender":             {connectionpage.Provider{}, true, account},
		"one not listed, with no sender of its own": {connectionpage.Provider{}, false, integration},
	} {
		t.Run(name, func(t *testing.T) {
			connection := connectionpage.Connection{WorkspaceID: 1, ConnectionID: 7, ProviderID: "example", HasSender: tc.hasSender}
			assert.Equal(t, tc.want, connectionpage.Of(connection, tc.provider).String())
		})
	}
}
