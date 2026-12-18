package connections

import (
	"context"
	"strconv"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

const (
	diffOperation = "operation"
	diffIssue     = "issue"
)

func recordConnectionActivity(ctx context.Context, s *ent.Scoped, pub events.Publisher, id int64, action string, diff map[string]any) error {
	return events.RecordAudit(ctx, pub, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(), Action: action,
		TargetType: connection.Label, TargetID: strconv.FormatInt(id, 10), Diff: diff,
	})
}

func (m *Module) recordSetupFailure(ctx context.Context, s *ent.Scoped, id int64, operation string, issue v1.CheckIssue) error {
	return m.recordConnectionSetupIssue(ctx, s, id, operation, checkIssue(issue))
}

func (m *Module) recordConnectionSetupIssue(ctx context.Context, s *ent.Scoped, id int64, operation string, issue CheckIssue) error {
	if issue == "" {
		issue = IssueTemporarilyUnavailable
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		return recordConnectionActivity(ctx, ts, pub, id, events.ActionConnectionSetupFailed,
			map[string]any{diffOperation: events.Became(operation), diffIssue: events.Became(issue)})
	})
}
