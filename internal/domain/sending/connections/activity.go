package connections

import (
	"context"
	"strconv"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// The keys of the Diff of a Connection's Audit entry that no column holds.
const (
	DiffOperation = "operation"
	DiffIssue     = "issue"

	DiffImportStream   = "import_stream"
	DiffImportSettings = "import_settings"
)

func (m *Module) recordConnectionActivity(ctx context.Context, s *scoped.Scoped, id int64, action auditaction.Action, diff map[string]any) error {
	name, err := s.Connection().Query().Where(connection.ID(id)).Select(connection.FieldName).String(ctx)
	if err != nil {
		return err
	}
	return m.bus.RecordAuditIn(ctx, s, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(), Action: action, TargetName: name,
		TargetType: connection.Label, TargetID: strconv.FormatInt(id, 10), Diff: diff,
	})
}

func (m *Module) recordConnectionSetupIssue(ctx context.Context, s *scoped.Scoped, id int64, operation string, issue CheckIssue) error {
	if issue == "" {
		issue = IssueTemporarilyUnavailable
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.recordConnectionActivity(ctx, ts, id, auditaction.ConnectionSetupFailed,
			map[string]any{DiffOperation: events.Became(operation), DiffIssue: events.Became(issue)})
	})
}
