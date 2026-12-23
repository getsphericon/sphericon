// Package messagesenders answers whether the Broadcasts and Automations a sent-by test names
// (ADR 0153, ADR 0180) are the Workspace's: a Segment, a Rule and an Automation refuse, each in its
// own words, when they are saved, a filter that names one the Workspace does not have. An archived one is the
// Workspace's: Archive keeps its row and the Events that name it, so a filter naming it still
// counts them, and neither is ever deleted by its owner (ADR 0100), so it reads both tables with
// QueryWithArchived (ADR 0102: a reader chooses the rows it takes). It is no Definition use: the
// Removal check does not read it. It is a module of its own because rules, which checks a filter,
// cannot import automations, which imports rules; it holds no state, so the modules that check a
// filter build it themselves.
package messagesenders

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Module answers for the senders a filter names.
type Module struct{}

// New builds the module. It needs nothing: every question reads in the scope it is given.
func New() *Module { return &Module{} }

// Unknown is the first of named the Workspace of s does not have, archived ones being the
// Workspace's, or nil when it has them all.
func (m *Module) Unknown(ctx context.Context, s *ent.Scoped, named []condition.NamedSender) (*condition.NamedSender, error) {
	if len(named) == 0 {
		return nil, nil
	}
	ids := func(sender conditiontree.Sender) []int64 {
		return lo.Uniq(lo.FilterMap(named, func(n condition.NamedSender, _ int) (int64, bool) { return n.ID, n.Sender == sender }))
	}
	var broadcasts []int64
	if asked := ids(conditiontree.SenderBroadcast); len(asked) > 0 {
		var err error
		if broadcasts, err = s.Broadcast().QueryWithArchived().Where(broadcast.IDIn(asked...)).IDs(ctx); err != nil {
			return nil, fmt.Errorf("read the named broadcasts: %w", err)
		}
	}
	automations, err := m.KnownAutomations(ctx, s, ids(conditiontree.SenderAutomation))
	if err != nil {
		return nil, err
	}
	has := map[conditiontree.Sender][]int64{conditiontree.SenderBroadcast: broadcasts, conditiontree.SenderAutomation: automations}
	for _, n := range named {
		if !lo.Contains(has[n.Sender], n.ID) {
			return &n, nil
		}
	}
	return nil, nil
}

// RequireInSegment refuses a Segment's Condition whose event test names a sender the Workspace of s
// does not have (Unknown), with refuse, the Segment's own words; a nil Condition names none.
func (m *Module) RequireInSegment(ctx context.Context, s *ent.Scoped, cond *conditiontree.Segment, refuse func(condition.NamedSender) error) error {
	if cond == nil {
		return nil
	}
	unknown, err := m.Unknown(ctx, s, condition.NamedSenders(cond.Group))
	if err != nil || unknown == nil {
		return err
	}
	return refuse(*unknown)
}

// KnownAutomations is the ids among ids of the Automations the Workspace of s has, archived ones
// included: the existence check of an Automation a Rule's Action names (a Record opt-out's Sending
// source).
func (m *Module) KnownAutomations(ctx context.Context, s *ent.Scoped, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	found, err := s.Automation().QueryWithArchived().Where(automation.IDIn(lo.Uniq(ids)...)).IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the named automations: %w", err)
	}
	return found, nil
}

// Targets is the Automations among ids the Workspace of s has, archived ones included, each with its
// live and draft versions: what a Rule's Enroll Action is judged against (enrollmenttarget).
func (m *Module) Targets(ctx context.Context, s *ent.Scoped, ids []int64) ([]*ent.Automation, error) {
	found, err := s.Automation().QueryWithArchived().Where(automation.IDIn(lo.Uniq(ids)...)).WithLiveAndDraftVersions().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the targets of an Enroll action: %w", err)
	}
	return found, nil
}
