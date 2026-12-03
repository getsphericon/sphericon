package workspaceoversight

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// UsageList is a page of every Workspace's stored figures for a Usage period (the current one
// when period is zero). It reads tenant metadata through the raw
// client and never recounts.
func (m *Module) UsageList(ctx context.Context, period time.Time, p pagination.Params) (pagination.Page[usages.WorkspaceUsage], error) {
	if err := m.licensed(); err != nil {
		return pagination.Page[usages.WorkspaceUsage]{}, err
	}
	return m.usage.List(ctx, m.usagePeriod(period), p)
}

// WorkspaceUsage reads one Workspace's stored figures for a Usage period (the current one when
// period is zero), scoped over the one Workspace the call names after its row is loaded.
// ErrWorkspaceNotFound for an unknown Workspace.
func (m *Module) WorkspaceUsage(ctx context.Context, workspaceID int64, period time.Time) (usages.WorkspaceUsage, error) {
	if err := m.licensed(); err != nil {
		return usages.WorkspaceUsage{}, err
	}
	s, err := m.scopeOver(ctx, workspaceID)
	if err != nil {
		return usages.WorkspaceUsage{}, err
	}
	return m.usage.Get(ctx, s, m.usagePeriod(period))
}

// usagePeriod is the Usage period a read names: the one given, or the current one for zero.
func (m *Module) usagePeriod(period time.Time) time.Time {
	if period.IsZero() {
		return usages.PeriodOf(m.now())
	}
	return period
}
