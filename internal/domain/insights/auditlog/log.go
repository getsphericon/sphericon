package auditlog

import (
	"context"
	"iter"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	// ErrUnlicensed refuses the Audit log on an Instance whose License does not include it
	// (ADR 0014, ADR 0022).
	ErrUnlicensed = validation.Unlicensed("auditlog: the audit log needs an Enterprise license", i18n.ErrorsAuditUnlicensed)
	// ErrRetentionUnlicensed refuses the Audit log's retention window on an Instance whose License
	// does not include it.
	ErrRetentionUnlicensed = validation.Unlicensed("auditlog: audit retention needs an Enterprise license", i18n.ErrorsAuditRetentionUnlicensed)
)

// Reader is the Enterprise Audit log's read side (ee/domain/insights/auditentries), the one seam of
// it the core knows: what the License includes and the reads of a Workspace's entries. Unlicensed,
// Licensed and RetentionLicensed are false.
type Reader interface {
	Licensed() bool
	RetentionLicensed() bool
	// List returns one page of the entries matching the filter, newest first by id, with the exact
	// total of the entries that match (ADR 0342).
	List(ctx context.Context, s *ent.Scoped, f events.AuditFilter, p pagination.Params) (pagination.Page[*ent.AuditEntry], error)
	// Entries returns up to in.Limit entries matching in.Filter, newest first, preceding the
	// in.Cursor entry id (0 = from the newest), and the next page's cursor (0 = last page): the
	// keyset read the export iterates by.
	Entries(ctx context.Context, s *ent.Scoped, in EntriesInput) (pagination.IDPage[*ent.AuditEntry], error)
	// Facets returns the actors, actions and target types that occur in the log, sorted.
	Facets(ctx context.Context, s *ent.Scoped) (Facets, error)
	// Export records the export as an Audit entry of the scope's actor, then returns the entries
	// matching the filter, newest first, as CSV chunks the driver streams.
	Export(ctx context.Context, s *ent.Scoped, f events.AuditFilter) (iter.Seq2[[]byte, error], error)
}

// EntriesInput is what a Reader's page of entries is asked with: the filter, the id of the entry
// the page starts after (0 for the newest) and the page's size.
type EntriesInput struct {
	Filter events.AuditFilter
	Cursor int64
	Limit  int
}

// Log serves a Workspace's Audit log to the surfaces that show it (/site, /api), refused as
// ErrUnlicensed (its retention window as ErrRetentionUnlicensed) when the License lacks it. The
// reader's Role is checked by the surface's access before; a nil Log, or one over no Reader, is
// unlicensed.
type Log struct {
	reader     Reader
	workspaces *workspaces.Module
}

// New builds the Log over the Enterprise Edition's reader (nil for none) and the Workspaces, which
// hold the retention window.
func New(reader Reader, ws *workspaces.Module) *Log { return &Log{reader: reader, workspaces: ws} }

// Query is what a page of the log is asked with: the filter and the page by number.
type Query struct {
	Filter events.AuditFilter
	Page   pagination.Params
}

// Page is one page of the scoped Workspace's entries matching the query, newest first by id, as a
// customer sees them (a Staff member only as events.StaffLabel), with the exact total of the entries
// that match the filter (ADR 0342).
func (l *Log) Page(ctx context.Context, s *ent.Scoped, q Query) (pagination.Page[View], error) {
	if !l.Licensed() {
		return pagination.Page[View]{}, ErrUnlicensed
	}
	page, err := l.reader.List(ctx, s, q.Filter, q.Page)
	if err != nil {
		return pagination.Page[View]{}, err
	}
	return page.Map(ViewOf), nil
}

// Facets are the values that occur in the scoped Workspace's log, the choices of its filter.
func (l *Log) Facets(ctx context.Context, s *ent.Scoped) (Facets, error) {
	if !l.Licensed() {
		return Facets{}, ErrUnlicensed
	}
	return l.reader.Facets(ctx, s)
}

// Export records the export as an Audit entry of the scope's actor, then returns the scoped
// Workspace's entries matching the filter, newest first, as CSV chunks the driver streams.
func (l *Log) Export(ctx context.Context, s *ent.Scoped, f events.AuditFilter) (iter.Seq2[[]byte, error], error) {
	if !l.Licensed() {
		return nil, ErrUnlicensed
	}
	return l.reader.Export(ctx, s, f)
}

// RetentionWindow is the scoped Workspace's retention window: its days, nil while its entries are
// kept, and the Workspace's revision (ADR 0119), which a change names.
type RetentionWindow struct {
	Days     *int
	Revision int64
}

// Retention is the scoped Workspace's retention window.
func (l *Log) Retention(ctx context.Context, s *ent.Scoped) (RetentionWindow, error) {
	if !l.retentionLicensed() {
		return RetentionWindow{}, ErrRetentionUnlicensed
	}
	ws, err := l.workspaces.Get(ctx, s)
	if err != nil {
		return RetentionWindow{}, err
	}
	return RetentionWindow{Days: ws.RetentionDays, Revision: ws.Revision}, nil
}

// SetRetention sets the scoped Workspace's retention window, or clears it with nil, as the scope's
// actor, on the Workspace's revision the change was made on: a change is recorded as a
// `workspace.update` Audit entry. A nil revision names none (ADR 0205).
func (l *Log) SetRetention(ctx context.Context, s *ent.Scoped, revision *int64, days *int) (RetentionWindow, error) {
	if !l.retentionLicensed() {
		return RetentionWindow{}, ErrRetentionUnlicensed
	}
	ws, err := l.workspaces.SetAuditRetention(ctx, s, revision, days)
	if err != nil {
		return RetentionWindow{}, err
	}
	return RetentionWindow{Days: ws.RetentionDays, Revision: ws.Revision}, nil
}

// Licensed reports whether the Instance's License includes the Audit log.
func (l *Log) Licensed() bool { return l != nil && l.reader != nil && l.reader.Licensed() }

func (l *Log) retentionLicensed() bool {
	return l != nil && l.reader != nil && l.reader.RetentionLicensed()
}
