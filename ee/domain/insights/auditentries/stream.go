package auditentries

import (
	"context"
	"encoding/json"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/insights/exportstream"
	"github.com/getsphericon/sphericon/internal/kernel/publicid"
)

// AuditRows fetches one page of the Workspace's Audit Export stream.
func (l *Log) AuditRows(ctx context.Context, s *ent.Scoped, after exportstream.Cursor, n int) ([]exportstream.AuditRow, error) {
	rows, err := s.AuditEntry().Query().
		Where(predicate.AuditEntry(exportstream.Seek(after))).
		Order(exportstream.Order).
		Limit(n).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(e *ent.AuditEntry, _ int) exportstream.AuditRow { return auditRow(e) }), nil
}

// auditRow reads an entry through the customer-facing view, so a Staff member is
// "Sphericon staff" with no id and unchanged "Always" fields are left out, as on every
// other read surface (ADR 0022).
func auditRow(e *ent.AuditEntry) exportstream.AuditRow {
	v := auditlog.ViewOf(e)
	diff := make(map[string]json.RawMessage, len(v.Diff))
	for k, raw := range v.Diff {
		diff[k] = json.RawMessage(raw)
	}
	row := exportstream.AuditRow{
		ID:         publicid.ID(v.ID),
		OccurredAt: v.OccurredAt.UTC(),
		ActorKind:  v.ActorKind,
		ActorID:    v.ActorID,
		ActorName:  v.ActorName,
		Action:     v.Action,
		TargetType: v.TargetType,
		TargetID:   v.TargetID,
		TargetName: v.TargetName,
		Diff:       diff,
		RequestID:  v.RequestID,
		IP:         v.IP,
		UserAgent:  v.UserAgent,
		CreatedAt:  e.CreatedAt.UTC(),
		UpdatedAt:  e.UpdatedAt.UTC(),
	}
	if c := v.Credential; c != nil {
		row.CredentialKind, row.CredentialTokenID, row.CredentialTokenName = &c.Kind, c.TokenID, c.TokenName
		row.CredentialClientName, row.CredentialClientHost = c.ClientName, c.ClientHost
	}
	return row
}
