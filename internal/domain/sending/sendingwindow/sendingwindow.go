// Package sendingwindow reads the Sending window of the sending context (ADR 0134) from the
// Workspace's windows into the rule that judges it (sendpolicy.WindowRule: for a number, the
// Contact's time zone and a moment, whether the window is open in every zone that may be the
// recipient's, and if not the next moment it is open in all of them). The Workspace's windows are its
// own table: it owns their rows, their checks and their replacement (settings.go), which the sending
// rules edit (internal/domain/sending/sendingrules) coordinates with the Workspace's revision.
package sendingwindow

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	entwindow "github.com/getsphericon/sphericon/ent/sendingwindow"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// Module is the Sending window module. It is stateless.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Rule reads the Sending window rule of the scoped Workspace's Channel ch from its window rows; the
// rule decides (sendpolicy.WindowRule.Judge). A Channel no window holds (channels.Channel.HasSendingWindow)
// has a rule with none.
func (m *Module) Rule(ctx context.Context, s *scoped.Scoped, ch channels.Channel) (sendpolicy.WindowRule, error) {
	countries := map[string]window.Window{}
	takes := ch.TakesCountry()
	if !ch.HasSendingWindow() {
		return sendpolicy.NewWindowRule(takes, nil, countries), nil
	}
	rows, err := s.SendingWindow().Query().Where(entwindow.ChannelEQ(ch)).All(ctx)
	if err != nil {
		return sendpolicy.WindowRule{}, fmt.Errorf("sendingwindow: read the windows: %w", err)
	}
	settings := lo.Map(rows, func(r *ent.SendingWindow, _ int) Setting { return settingOf(r) })
	var own *window.Window
	// The Channel's Default holds while the Workspace has no row of its own on it.
	for _, r := range WithDefaults(settings) {
		if r.Channel != ch {
			continue
		}
		w := window.NewWindow(r.Hours)
		if r.Country == nil {
			own = &w
			continue
		}
		countries[*r.Country] = w
	}
	return sendpolicy.NewWindowRule(takes, own, countries), nil
}
