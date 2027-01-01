// Package segmentpreview counts a Segment's match and the recipients a Broadcast would reach.
package segmentpreview

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/conditioncheck"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Input names the Condition and optional Broadcast channel. A nil IntegrationID selects its default.
type Input struct {
	Condition     *conditiontree.Segment
	Channel       *channels.Channel
	IntegrationID *int64
	// TopicID is the Topic of the Broadcast, nil for none: the recipients leave out who left it.
	TopicID *int64
	// Sample is how many of the matching Contacts to read, 0 for none.
	Sample int
}

// UseCase previews the match and audience of an unsaved Condition in a Workspace.
type UseCase struct {
	segments *segments.Module
	checks   *conditioncheck.Module
}

// New builds the Segment preview over the module that counts the matching Contacts and the condition
// module, which checks the Condition.
func New(segs *segments.Module, conditions *condition.Module) *UseCase {
	return &UseCase{segments: segs, checks: conditioncheck.New(conditions)}
}

// Run counts the Contacts that match the Condition and, for a Broadcast, the eligible recipients.
func (u *UseCase) Run(ctx context.Context, s *scoped.Scoped, in Input) (segments.Counts, error) {
	if in.Condition != nil {
		refused, err := u.checks.Segment(ctx, s, *in.Condition)
		if err != nil {
			return segments.Counts{}, err
		}
		if refused != nil {
			return segments.Counts{}, segments.Refuse(refused)
		}
	}
	match := segments.PreviewInput{Condition: in.Condition, Channel: in.Channel, TopicID: lo.FromPtr(in.TopicID), Sample: in.Sample}
	if in.Channel != nil {
		id, err := integrations.NewRoutes().AudienceIntegrationID(ctx, s, *in.Channel, in.IntegrationID)
		if err != nil {
			return segments.Counts{}, err
		}
		match.IntegrationID = id
	}
	return u.segments.Preview(ctx, s, match)
}
