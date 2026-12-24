package connections

import (
	"context"
	"strconv"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

const (
	diffOperation = "operation"
	diffIssue     = "issue"

	diffImportStream   = "import_stream"
	diffImportSettings = "import_settings"
)

func recordConnectionActivity(ctx context.Context, s *ent.Scoped, pub events.Publisher, id int64, action string, diff map[string]any) error {
	name, err := s.Connection().Query().Where(connection.ID(id)).Select(connection.FieldName).String(ctx)
	if err != nil {
		return err
	}
	return events.RecordAudit(ctx, pub, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(), Action: action, TargetName: name,
		TargetType: connection.Label, TargetID: strconv.FormatInt(id, 10), Diff: diff,
	})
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
