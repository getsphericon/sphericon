package auditlog

import (
	"context"
	"iter"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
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

// Reader is the read side of an Edition's Audit log, the one seam of
// it the core knows: what the License includes and the reads of a Workspace's entries and of an
// Organization audit log's (ADR 0411). Unlicensed, Licensed and RetentionLicensed are false.
type Reader interface {
	Licensed() bool
	RetentionLicensed() bool
	// List returns one page of the entries matching the filter, newest first by id, with the exact
	// total of the entries that match (ADR 0342).
	List(ctx context.Context, s *scoped.Scoped, f events.AuditFilter, p pagination.Params) (pagination.Page[*ent.AuditEntry], error)
	// Entries returns up to in.Limit entries matching in.Filter, newest first, preceding the
	// in.Cursor entry id (0 = from the newest), and the next page's cursor (0 = last page): the
	// keyset read the export iterates by.
	Entries(ctx context.Context, s *scoped.Scoped, in EntriesInput) (pagination.IDPage[*ent.AuditEntry], error)
	// Facets returns the actors, actions and target types that occur in the log, sorted.
	Facets(ctx context.Context, s *scoped.Scoped) (Facets, error)
	// Export records the export as an Audit entry of the scope's actor, then returns the entries
	// matching the filter, newest first, as CSV chunks the driver streams.
	Export(ctx context.Context, s *scoped.Scoped, f events.AuditFilter) (iter.Seq2[[]byte, error], error)
	// OrganizationList is List over an Organization audit log.
	OrganizationList(ctx context.Context, in OrganizationListInput) (pagination.Page[*ent.OrganizationAuditEntry], error)
	// OrganizationFacets returns the actors and actions that occur in that log, sorted.
	OrganizationFacets(ctx context.Context, organizationID int64) (OrganizationFacets, error)
	// OrganizationExport records the export in that log (organizationaudit.Export) as in.Actor,
	// then returns the entries matching in.Filter, newest first, as CSV chunks the driver streams,
	// each entry as OrganizationViewOf shows it.
	OrganizationExport(ctx context.Context, in OrganizationExportInput) (iter.Seq2[[]byte, error], error)
}

// OrganizationFilter narrows an Organization audit log, as events.AuditFilter narrows a Workspace's:
// that log holds no target, client address or request id.
type OrganizationFilter struct {
	// From is inclusive and To exclusive; a zero time is unbounded.
	From, To  time.Time
	ActorKind string
	ActorID   string
	Action    string
}

// OrganizationQuery is what a page of an Organization audit log is asked with.
type OrganizationQuery struct {
	Filter OrganizationFilter
	Page   pagination.Params
}

// OrganizationListInput is which Organization audit log a page is of, narrowed how.
type OrganizationListInput struct {
	OrganizationID int64
	Filter         OrganizationFilter
	Page           pagination.Params
}

// OrganizationExportInput is who exports which Organization audit log, narrowed how.
type OrganizationExportInput struct {
	OrganizationID int64
	Actor          events.Actor
	Filter         OrganizationFilter
}

// EntriesInput is what a Reader's page of entries is asked with: the filter, the id of the entry
// the page starts after (0 for the newest) and the page's size.
type EntriesInput struct {
	Filter events.AuditFilter
	Cursor int64
	Limit  int
}

// Log serves a Workspace's Audit log, and an Organization's, to the surfaces that show it (/ui, /api), refused as
// ErrUnlicensed (its retention window as ErrRetentionUnlicensed) when the License lacks it. The
// reader's Role is checked by the surface's access before; a nil Log, or one over no Reader, is
// unlicensed.
type Log struct {
	reader     Reader
	workspaces *workspaces.Module
}

// New builds the Log over the Edition's reader (nil for none) and the Workspaces, which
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
func (l *Log) Page(ctx context.Context, s *scoped.Scoped, q Query) (pagination.Page[View], error) {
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
func (l *Log) Facets(ctx context.Context, s *scoped.Scoped) (Facets, error) {
	if !l.Licensed() {
		return Facets{}, ErrUnlicensed
	}
	return l.reader.Facets(ctx, s)
}

// Export records the export as an Audit entry of the scope's actor, then returns the scoped
// Workspace's entries matching the filter, newest first, as CSV chunks the driver streams.
func (l *Log) Export(ctx context.Context, s *scoped.Scoped, f events.AuditFilter) (iter.Seq2[[]byte, error], error) {
	if !l.Licensed() {
		return nil, ErrUnlicensed
	}
	return l.reader.Export(ctx, s, f)
}

// OrganizationPage is Page over the Organization audit log of organizationID. The caller's role in
// the Organization is checked by the surface's access before.
func (l *Log) OrganizationPage(ctx context.Context, organizationID int64, q OrganizationQuery) (pagination.Page[OrganizationView], error) {
	if !l.Licensed() {
		return pagination.Page[OrganizationView]{}, ErrUnlicensed
	}
	page, err := l.reader.OrganizationList(ctx, OrganizationListInput{OrganizationID: organizationID, Filter: q.Filter, Page: q.Page})
	if err != nil {
		return pagination.Page[OrganizationView]{}, err
	}
	return page.Map(OrganizationViewOf), nil
}

// OrganizationFacets are the choices of the filter of that log.
func (l *Log) OrganizationFacets(ctx context.Context, organizationID int64) (OrganizationFacets, error) {
	if !l.Licensed() {
		return OrganizationFacets{}, ErrUnlicensed
	}
	return l.reader.OrganizationFacets(ctx, organizationID)
}

// OrganizationExport records the export in that log, then returns its matching entries as CSV
// chunks the driver streams.
func (l *Log) OrganizationExport(ctx context.Context, in OrganizationExportInput) (iter.Seq2[[]byte, error], error) {
	if !l.Licensed() {
		return nil, ErrUnlicensed
	}
	return l.reader.OrganizationExport(ctx, in)
}

// RetentionWindow is the scoped Workspace's retention window: its days, nil while its entries are
// kept, and the Workspace's revision (ADR 0119), which a change names.
type RetentionWindow struct {
	Days     *int
	Revision int64
}

// Retention is the scoped Workspace's retention window.
func (l *Log) Retention(ctx context.Context, s *scoped.Scoped) (RetentionWindow, error) {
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
func (l *Log) SetRetention(ctx context.Context, s *scoped.Scoped, revision *int64, days *int) (RetentionWindow, error) {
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
