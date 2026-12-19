// Package sendingwindow reads the Sending window of the sending context (ADR 0134) from the
// Workspace's settings (internal/domain/identity/workspaces) into the rule that judges it
// (sendpolicy.WindowRule: for a number, the Contact's time zone and a moment, whether the window is
// open in every zone that may be the recipient's, and if not the next moment it is open in all of
// them). It writes nothing.
package sendingwindow

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	entwindow "github.com/getsphericon/sphericon/ent/sendingwindow"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// Module is the Sending window module. It is stateless.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Rule reads the Sending window rule of the scoped Workspace's Channel ch from its window rows; the
// rule decides (sendpolicy.WindowRule.Judge). A Channel no window holds (workspaces.HasSendingWindow)
// has a rule with none.
func (m *Module) Rule(ctx context.Context, s *ent.Scoped, ch channels.Channel) (sendpolicy.WindowRule, error) {
	countries := map[string]window.Window{}
	takes := workspaces.TakesCountry(ch)
	if !workspaces.HasSendingWindow(ch) {
		return sendpolicy.NewWindowRule(takes, nil, countries), nil
	}
	rows, err := s.SendingWindow().Query().Where(entwindow.ChannelEQ(ch)).All(ctx)
	if err != nil {
		return sendpolicy.WindowRule{}, fmt.Errorf("sendingwindow: read the windows: %w", err)
	}
	var own *window.Window
	for _, r := range rows {
		w := window.NewWindow(workspaces.WindowHours(r))
		if r.Country == nil {
			own = &w
			continue
		}
		countries[*r.Country] = w
	}
	return sendpolicy.NewWindowRule(takes, own, countries), nil
}
