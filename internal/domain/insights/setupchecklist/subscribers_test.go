package setupchecklist_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/setupchecklist"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestTheFirstRealSendOfASurfaceThatCountsCompletesTheSetup(t *testing.T) {
	tests := []struct {
		name     string
		surface  messagesurface.Surface
		captured bool
		action   string
		want     bool
	}{
		{"broadcast", messagesurface.Broadcast, false, systemevent.MessageSent, true},
		{"automation", messagesurface.Automation, false, systemevent.MessageSent, true},
		{"transactional", messagesurface.Transactional, false, systemevent.MessageSent, true},
		{"confirmation", messagesurface.Confirmation, false, systemevent.MessageSent, false},
		{"preference", messagesurface.Preference, false, systemevent.MessageSent, false},
		{"captured", messagesurface.Broadcast, true, systemevent.MessageSent, false},
		{"failed", messagesurface.Broadcast, false, systemevent.MessageFailed, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			env.Bus.UseSubscribers(setupchecklist.Subscribers(testhelper.Module[*workspaces.Module](env))...)

			require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.MessageOutcome{
				Action: tt.action, Channel: channels.Email, WorkspaceID: fixtures.AcmeID,
				OutboundMessageID: 1, Surface: tt.surface, Captured: tt.captured,
			}))

			at, err := testhelper.Module[*workspaces.Module](env).SetupCompletedAt(t.Context(), scoped.New(env.DB, fixtures.AcmeID))
			require.NoError(t, err)
			assert.Equal(t, tt.want, at != nil)
		})
	}
}
