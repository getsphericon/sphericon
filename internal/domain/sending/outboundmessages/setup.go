package outboundmessages

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// SetupStatus is a configured sender's readiness for marketing messages.
type SetupStatus string

const (
	SetupReady                  SetupStatus = "ready"
	SetupPendingDNS             SetupStatus = "pendingDns"
	SetupMissingBusinessDetails SetupStatus = "missingBusinessDetails"
	SetupUnavailable            SetupStatus = "unavailable"
)

// SetupSender describes the configured route before a message or recipient has been chosen.
type SetupSender struct {
	ID                 int64
	Name               string
	Channel            channels.Channel
	Status             SetupStatus
	RouteReady         bool
	RouteHold          *holdreason.Reason
	NeedsPostalAddress bool
	NeedsConsent       bool
	TransactionalReady bool
}

// SetupSenders checks the current routes with their configured sender identities. Each sender that can
// send reads its account's authorization and its Sending domain; the rest is read once for all.
func (m *Module) SetupSenders(ctx context.Context, s *scoped.Scoped) ([]SetupSender, error) {
	rows, err := m.integrations.ExternalSenders(ctx, s)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ws, hold, err := m.setupWorkspace(ctx, s)
	if err != nil {
		return nil, err
	}
	out := make([]SetupSender, 0, len(rows))
	for _, row := range rows {
		sender, err := m.setupSender(ctx, s, ws, hold, row)
		if err != nil {
			return nil, fmt.Errorf("check sending setup: %w", err)
		}
		out = append(out, sender)
	}
	return out, nil
}

// MarkSetupAttention marks the enabled senders among views, in place, that have a setup step not
// done: the Sending domain of their From not verified, or the Workspace's business details missing
// from marketing email (ADR 0305). Both are steps of email, so a sender of another Channel has none, and
// a sender of a Built-in provider has no setup to do.
func (m *Module) MarkSetupAttention(ctx context.Context, s *scoped.Scoped, views []integrations.View) error {
	var ws *ent.Workspace
	var hold holdreason.Reason
	for i := range views {
		row := views[i].Row
		if row.ConnectionID == nil || !row.Enabled || !hasSetupSteps(row.Channel) {
			continue
		}
		if ws == nil {
			var err error
			if ws, hold, err = m.setupWorkspace(ctx, s); err != nil {
				return err
			}
		}
		sender, err := m.setupSender(ctx, s, ws, hold, row)
		if err != nil {
			return fmt.Errorf("check the setup of sender %d: %w", row.ID, err)
		}
		if sender.Status == SetupPendingDNS || sender.Status == SetupMissingBusinessDetails {
			views[i].NeedsAttention = true
		}
	}
	return nil
}

// hasSetupSteps reports whether a sender of ch has a step MarkSetupAttention looks for.
func hasSetupSteps(ch channels.Channel) bool {
	switch ch {
	case channels.Email:
		return true
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	}
	return false
}

// setupWorkspace reads what every sender's setup shares: the Workspace and what freezes it, "" for
// nothing.
func (m *Module) setupWorkspace(ctx context.Context, s *scoped.Scoped) (*ent.Workspace, holdreason.Reason, error) {
	ws, err := workspace(ctx, s)
	if err != nil {
		return nil, "", err
	}
	hold, err := m.holds.ReasonOf(ctx, s, ws)
	return ws, hold, err
}

// setupGate is gate for a sender already read with its Connection, in a Workspace whose freeze is hold.
func (m *Module) setupGate(ctx context.Context, s *scoped.Scoped, hold holdreason.Reason, row *ent.Integration, content Content) (gateResult, error) {
	if hold != "" {
		return gateResult{hold: hold}, nil
	}
	if !integrations.CanSend(row) {
		return gateResult{hold: holdreason.NoIntegration}, nil
	}
	part, err := m.channel(row.Channel)
	if err != nil {
		return gateResult{}, err
	}
	route, err := m.routeOf(ctx, s, row, part)
	if err != nil {
		return gateResult{}, err
	}
	return m.through(ctx, s, route, content)
}

func (m *Module) setupSender(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, hold holdreason.Reason, row *ent.Integration) (SetupSender, error) {
	sender := SetupSender{ID: row.ID, Name: row.Name, Channel: row.Channel, Status: SetupUnavailable}
	var content Content
	switch row.Channel {
	case channels.Email:
		content = EmailContent{}
	case channels.SMS:
		content = SMSContent{}
	case channels.Telegram:
		content = TelegramContent{}
	case channels.WhatsApp:
		content = WhatsAppContent{}
	}
	g, err := m.setupGate(ctx, s, hold, row, content)
	if err != nil {
		return SetupSender{}, err
	}
	if g.hold != "" {
		sender.RouteHold = &g.hold
	}
	email := row.Channel == channels.Email
	sender.NeedsPostalAddress = email && !workspaces.HasPostalAddress(ws)
	sender.NeedsConsent = email && m.ConsentStatementRequired(ws)
	sender.RouteReady = g.hold == "" && !g.captured()
	sender.TransactionalReady = sender.RouteReady && email && row.IsDefault
	switch {
	case g.hold == holdreason.UnverifiedDomain:
		sender.Status = SetupPendingDNS
	case sender.RouteReady && (sender.NeedsPostalAddress || sender.NeedsConsent):
		sender.Status = SetupMissingBusinessDetails
	case sender.RouteReady:
		sender.Status = SetupReady
	}
	return sender, nil
}
