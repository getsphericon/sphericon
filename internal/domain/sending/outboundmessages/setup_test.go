package outboundmessages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// The setup check judges the senders from one read of them, and a send resolves its route on its own:
// both hold the same senders for the same reasons. The unverified From is the send's check after the
// route, so the route does not name it.
func TestTheSetupHoldsTheSendersTheirSendRouteHolds(t *testing.T) {
	for name, workspaceID := range map[string]int64{"Acme": fixtures.AcmeID, "Meridian": fixtures.MeridianID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := scoped.New(env.DB, workspaceID)
			m := testhelper.Module[*outboundmessages.Module](env)

			setup, err := m.SetupSenders(t.Context(), s)
			require.NoError(t, err)

			byRoute, bySetup := heldByRoute(t, m, s, setup), heldBySetup(setup)
			assert.NotEmpty(t, byRoute)
			assert.Equal(t, byRoute, bySetup)
		})
	}
}

// heldByRoute is why the Send route of each sender that is held holds it.
func heldByRoute(t *testing.T, m *outboundmessages.Module, s *scoped.Scoped, senders []outboundmessages.SetupSender) map[int64]holdreason.Reason {
	t.Helper()
	held := map[int64]holdreason.Reason{}
	for _, sender := range senders {
		route, err := m.Route(t.Context(), s, sender.Channel, &sender.ID)
		require.NoError(t, err)
		if route.Held() {
			held[sender.ID] = route.Hold
		}
	}
	return held
}

// heldBySetup is why the setup check holds each sender it holds, but for an unverified From.
func heldBySetup(senders []outboundmessages.SetupSender) map[int64]holdreason.Reason {
	held := map[int64]holdreason.Reason{}
	for _, sender := range senders {
		if sender.RouteHold != nil && *sender.RouteHold != holdreason.UnverifiedDomain {
			held[sender.ID] = *sender.RouteHold
		}
	}
	return held
}
