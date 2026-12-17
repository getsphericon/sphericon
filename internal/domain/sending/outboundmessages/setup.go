package outboundmessages

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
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

// SetupSenders checks the current routes with their configured sender identities.
func (m *Module) SetupSenders(ctx context.Context, s *ent.Scoped) ([]SetupSender, error) {
	rows, err := m.integrations.ExternalSenders(ctx, s)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ws, err := m.workspace(ctx, s)
	if err != nil {
		return nil, err
	}
	out := make([]SetupSender, 0, len(rows))
	for _, row := range rows {
		sender, err := m.setupSender(ctx, s, ws, row)
		if err != nil {
			return nil, fmt.Errorf("check sending setup: %w", err)
		}
		out = append(out, sender)
	}
	return out, nil
}

func (m *Module) setupSender(ctx context.Context, s *ent.Scoped, ws *ent.Workspace, row *ent.Integration) (SetupSender, error) {
	sender := SetupSender{ID: row.ID, Name: row.Name, Channel: row.Channel, Status: SetupUnavailable}
	var content Content
	switch row.Channel {
	case channels.Email:
		content = EmailContent{}
	case channels.SMS:
		content = SMSContent{}
	case channels.Telegram:
		content = TelegramContent{}
	}
	g, err := m.gate(ctx, s, ws, content, &row.ID)
	if errors.Is(err, messaging.ErrUnusableConfig) {
		sender.RouteHold = new(holdreason.NoIntegration)
		return sender, nil
	}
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
