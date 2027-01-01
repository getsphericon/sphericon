// Package channelstopunchecked records Channel stops whose source the use case checks.
package channelstopunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop/internal/automationstop"
)

// Module records email opt-outs whose Automation source the use case has checked.
type Module struct {
	stops *channelstop.Module
}

// New builds the unchecked Automation opt-out operation over Channel stops.
func New(stops *channelstop.Module) *Module { return &Module{stops: stops} }

// RecordAutomationEmail records a hand opt-out after its Automation source has been checked.
func (m *Module) RecordAutomationEmail(ctx context.Context, s *scoped.Scoped, in channelstop.HandStop) error {
	return m.stops.RecordAutomationEmailByHand(ctx, s, in, automationstop.AfterValidation(in.Source))
}
