// Package segmentuses reads where a Segment is used (ADR 0316): the armed uses that pinned one of its
// versions, each with the version it pinned. A use case, since the Segments module sits below the
// Broadcasts, Automations and On-site forms it would have to name.
package segmentuses

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Kind is what a use is: the kind a refused removal names its live work by (liveuse.Kind).
type Kind = liveuse.Kind

// Use is one armed use of a Segment: its kind (liveuse.Broadcast, liveuse.Automation or liveuse.OnsiteForm), the id and name of the Broadcast, Automation or On-site form
// and the number of the Segment version it pinned. Channel is a Broadcast's, nil for the others.
type Use struct {
	Kind    Kind
	ID      int64
	Name    string
	Channel *channels.Channel
	Version int64
}

// UseCase reads the uses of a Segment.
type UseCase struct {
	segments *segments.Module
}

// New builds the reader over the module that answers for the Segment itself.
func New(segs *segments.Module) *UseCase { return &UseCase{segments: segs} }

// Run returns the armed uses of the Segment, a Broadcast before an Automation before an On-site form
// and each kind in id order, or segments.ErrNotFound for a Segment the Workspace does not have. A
// Broadcast is armed while it is scheduled or sending; an Automation while it is active and its live
// version has the Segment entry Trigger; a form while its live version is published. A draft pins
// nothing and follows the Segment's latest version, so it is no use; neither is an archived
// Broadcast, Automation or form.
func (u *UseCase) Run(ctx context.Context, s *ent.Scoped, segmentID int64) ([]Use, error) {
	if _, err := u.segments.Get(ctx, s, segmentID); err != nil {
		return nil, err
	}
	broadcasts, err := s.Broadcast().Query().
		Where(broadcast.SegmentID(segmentID), broadcast.SegmentVersionNotNil(),
			broadcast.SendStateIn(sendstate.Scheduled, sendstate.Sending)).
		Order(ent.Asc(broadcast.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	automations, err := s.Automation().Query().
		Where(automation.ActivityStateEQ(definitionstate.ActivityStateActive), automation.ArchivedAtIsNil(),
			automation.HasLiveVersionWith(automationversion.TriggerSegmentID(segmentID), automationversion.TriggerSegmentVersionNotNil())).
		WithLiveVersion().
		Order(ent.Asc(automation.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	forms, err := s.OnsiteFormVersion().Query().
		Where(onsiteformversion.SegmentID(segmentID), onsiteformversion.SegmentVersionNotNil(),
			onsiteformversion.PublicationStateEQ(definitionstate.PublicationStateLive), onsiteformversion.PublishedAtNotNil(),
			onsiteformversion.HasOnsiteFormWith(onsiteform.ActivityStateEQ(definitionstate.ActivityStateActive), onsiteform.ArchivedAtIsNil())).
		WithOnsiteForm().
		Order(ent.Asc(onsiteformversion.FieldOnsiteFormID)).All(ctx)
	if err != nil {
		return nil, err
	}

	uses := lo.Map(broadcasts, func(b *ent.Broadcast, _ int) Use {
		return Use{Kind: liveuse.Broadcast, ID: b.ID, Name: b.Name, Channel: &b.Channel, Version: *b.SegmentVersion}
	})
	uses = append(uses, lo.Map(automations, func(a *ent.Automation, _ int) Use {
		return Use{Kind: liveuse.Automation, ID: a.ID, Name: a.Name, Version: *a.LiveVersion().TriggerSegmentVersion}
	})...)
	return append(uses, lo.Map(forms, func(v *ent.OnsiteFormVersion, _ int) Use {
		return Use{Kind: liveuse.OnsiteForm, ID: v.OnsiteFormID, Name: v.Edges.OnsiteForm.Name, Version: *v.SegmentVersion}
	})...), nil
}
