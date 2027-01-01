// Package segmentsaving is the use case that saves a Segment (ADR 0104, ADR 0110): the segments
// module's unchecked save (segmentsunchecked), after the check of its Condition (conditioncheck),
// which finds the Broadcasts, the Automations and the On-site forms its event tests' filters name to
// be the Workspace's (ADR 0153). The segments module sits in contacts, below what it would ask about
// (orchestration), so the check runs here. None of them is ever deleted by its owner (ADR 0100), so
// the answer cannot change between the check and the save; what can (a Tag, a Custom field) the
// save checks again under the Workspace's lock.
package segmentsaving

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments/segmentsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/conditioncheck"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// UseCase saves a Segment. Every call receives the Workspace-scoped client (ADR 0017) built by the
// entry point.
type UseCase struct {
	unchecked *segmentsunchecked.Module
	checks    *conditioncheck.Module
}

// New builds the use case over the bus, the segments module and the condition module, which checks
// the Condition; it builds the unchecked save, which only a use case may import (ADR 0110).
func New(bus *events.Bus, segs *segments.Module, conditions *condition.Module) *UseCase {
	return &UseCase{unchecked: segmentsunchecked.New(bus, segs), checks: conditioncheck.New(conditions)}
}

// Create stores a new Segment (segmentsunchecked.Module.Create), refusing a Condition that does not
// pass its check (segments.Refuse).
func (u *UseCase) Create(ctx context.Context, s *scoped.Scoped, in segments.CreateInput) (*ent.Segment, error) {
	if in.Condition != nil {
		if err := u.check(ctx, s, *in.Condition); err != nil {
			return nil, err
		}
	}
	return u.unchecked.Create(ctx, s, in)
}

// Update changes a Segment (segmentsunchecked.Module.Update), refusing a changed Condition as Create
// does.
func (u *UseCase) Update(ctx context.Context, s *scoped.Scoped, id int64, in segments.UpdateInput) (*ent.Segment, error) {
	if cond, ok := in.Condition.Get(); ok {
		if err := u.check(ctx, s, cond); err != nil {
			return nil, err
		}
	}
	return u.unchecked.Update(ctx, s, id, in)
}

func (u *UseCase) check(ctx context.Context, s *scoped.Scoped, cond conditiontree.Segment) error {
	refused, err := u.checks.Segment(ctx, s, cond)
	if err != nil {
		return err
	}
	if refused != nil {
		return segments.Refuse(refused)
	}
	return nil
}
