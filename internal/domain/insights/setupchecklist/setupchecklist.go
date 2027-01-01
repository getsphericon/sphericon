// Package setupchecklist reads the Workspace's Setup checklist (ADR 0298).
package setupchecklist

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// Checklist is the read model shown to one Workspace Member.
type Checklist struct {
	Senders     []outboundmessages.SetupSender
	Dismissed   bool
	CompletedAt *time.Time
}

// Module reads checklists.
type Module struct {
	workspaces *workspaces.Module
	outbound   *outboundmessages.Module
}

// New builds the checklist over the Workspace's standing and current send routes.
func New(ws *workspaces.Module, outbound *outboundmessages.Module) *Module {
	return &Module{workspaces: ws, outbound: outbound}
}

// Read computes the checklist of the Workspace behind s.
func (m *Module) Read(ctx context.Context, s *scoped.Scoped, member *ent.Membership) (Checklist, error) {
	completedAt, err := m.workspaces.SetupCompletedAt(ctx, s)
	if err != nil {
		return Checklist{}, err
	}
	senders, err := m.outbound.SetupSenders(ctx, s)
	if err != nil {
		return Checklist{}, err
	}
	return Checklist{
		Senders: senders, Dismissed: member.SetupDismissedAt != nil, CompletedAt: completedAt,
	}, nil
}
