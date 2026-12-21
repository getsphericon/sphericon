package workspaceoversight

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
)

// AuditEntriesInput is the page of a Workspace's Audit log the console asks for: the action to
// narrow to ("" for every entry) and the page by number.
type AuditEntriesInput struct {
	Action string
	Page   pagination.Params
}

// AuditEntries is one page of a Workspace's Audit log, newest first by id, as the console shows it
// (staffView: a Service credential named), with the exact total of the entries that match (ADR
// 0342). It rides the same read path as the /site page (auditentries.Log.List), through a scope over
// the Workspace the Staff member is looking at, so the query carries no hand-written Workspace
// predicate; ErrWorkspaceNotFound when the Workspace does not exist. With WorkspaceDeliverability
// and SentLast24h it is one of the three console reads this package builds a Workspace scope for
// (docs/architecture/workspace-scoping.md, scope list item 7).
//
// It is gated by the `staff` feature alone: the console is the Staff member's tool and
// the Audit log is one of its cards (ADR 0026). The separate `audit` license decides
// whether entries are recorded at all (the audit consumer discards them without it), so an
// instance with `staff` but no `audit` simply shows an empty log.
func (m *Module) AuditEntries(ctx context.Context, workspaceID int64, in AuditEntriesInput) (pagination.Page[auditlog.View], error) {
	if err := m.licensed(); err != nil {
		return pagination.Page[auditlog.View]{}, err
	}
	s, err := m.scopeOver(ctx, workspaceID)
	if err != nil {
		return pagination.Page[auditlog.View]{}, err
	}
	page, err := m.audit.List(ctx, s, events.AuditFilter{Action: in.Action}, in.Page)
	if err != nil {
		return pagination.Page[auditlog.View]{}, err
	}
	return page.Map(staffView), nil
}

// staffView is the console's view of an entry: the customer's, except that a Service credential is
// named, a machine identity of the platform the customer sees as "Sphericon staff" (ADR 0026). Only
// the console reads it, so it lives here, where no surface of a customer can import it.
func staffView(e *ent.AuditEntry) auditlog.View {
	v := auditlog.ViewOf(e)
	if e.ActorKind == auditactor.Service {
		v.ActorKind, v.ActorID, v.ActorName = string(e.ActorKind), e.ActorID, e.ActorName
	}
	return v
}
