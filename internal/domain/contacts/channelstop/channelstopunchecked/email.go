// Package channelstopunchecked records Channel stops whose source the use case checks.
package channelstopunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop/internal/automationstop"
)

// RecordAutomationEmail records a hand opt-out after its Automation source has been checked.
func RecordAutomationEmail(ctx context.Context, s *ent.Scoped, stops *channelstop.Module, in channelstop.HandStop) error {
	return stops.RecordAutomationEmailByHand(ctx, s, in, automationstop.AfterValidation(in.Source))
}
