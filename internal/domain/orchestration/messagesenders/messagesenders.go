// Package messagesenders reads the Automations a Rule's Actions name: the Sending source of a Record
// opt-out and the target of an Enroll. An archived one is the Workspace's, so it reads the table with
// QueryWithArchived (ADR 0102: a reader chooses the rows it takes). It is a module of its own because
// rules cannot import automations, which imports rules; it holds no state, so rules builds it itself.
package messagesenders

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// Module answers for the Automations a Rule's Actions name.
type Module struct{}

// New builds the module. It needs nothing: every question reads in the scope it is given.
func New() *Module { return &Module{} }

// KnownAutomations is the ids among ids of the Automations the Workspace of s has, archived ones
// included: the existence check of an Automation a Rule's Action names (a Record opt-out's Sending
// source).
func (m *Module) KnownAutomations(ctx context.Context, s *scoped.Scoped, ids []int64) ([]int64, error) {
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
func (m *Module) Targets(ctx context.Context, s *scoped.Scoped, ids []int64) ([]*ent.Automation, error) {
	found, err := s.Automation().QueryWithArchived().Where(automation.IDIn(lo.Uniq(ids)...)).WithLiveAndDraftVersions().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the targets of an Enroll action: %w", err)
	}
	return found, nil
}
