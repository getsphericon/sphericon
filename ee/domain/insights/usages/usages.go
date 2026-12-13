// Package usages materializes what each Workspace did per Usage period (ADR 0009): the
// Usage snapshot of a closed period and the Live usage of the open one, one row per
// (Workspace, period, metric) in the usages table. A periodic job of the Enterprise job
// runner (ee/jobs), like the retention prune, fans out into one job per Workspace (ADR 0144),
// which closes the Workspace's elapsed periods and refreshes the open one; a read never
// recounts. Unlicensed (no `staff` feature),
// the job does nothing and no row is ever written.
//
// The raw client is used only to list and read Workspaces and to page their figures; every
// measurement and write goes through the Workspace's scoped client.
//
// Adding a metric: declare a Metric constant, add a measurer to metrics (and the
// UsageMetric enum of typespec/service/resources/usage.tsp). A measurer gets the
// period, whether it is still open and the prior row, so a high-water mark can keep the
// peak it already stored. Nothing else changes: the schema holds the metric as a string.
//
// Governed by ee/LICENSE, not the AGPL.
package usages

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	entusage "github.com/getsphericon/sphericon/ent/usage"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// Interval is how often the Edition's job closes elapsed periods and refreshes Live usage in every
// Workspace (Due, Refresh).
const Interval = 5 * time.Minute

// Metric names one measured figure.
type Metric string

// EmailsSent is the number of emails sent: one per recipient across Broadcast,
// Automation and Transactional, never a suppressed, held or failed message.
const EmailsSent Metric = "emails_sent"

// InFlightSends is the number of sends claimed and not yet answered. It is Live usage
// only, kept apart from EmailsSent so an unanswered send is never billed as sent; it is 0
// in a Usage snapshot.
const InFlightSends Metric = "in_flight_sends"

// Period is one Usage period: the calendar month in UTC, [Start, End).
type Period struct{ Start, End time.Time }

// PeriodOf is the Usage period containing t.
func PeriodOf(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func periodFrom(start time.Time) Period { return Period{Start: start, End: start.AddDate(0, 1, 0)} }

// measurer computes one metric of a Workspace over a period. open is true for the
// period still running; prior is the
// row already stored for it, or nil.
type measurer func(ctx context.Context, s *ent.Scoped, p Period, open bool, prior *ent.Usage) (int64, error)

var metrics = []struct {
	metric  Metric
	measure measurer
}{
	{EmailsSent, measureEmailsSent},
	{InFlightSends, measureInFlightSends},
	{Contacts, measureContacts},
}

// measureEmailsSent counts the Outbound messages the provider accepted in the period,
// by the time they were accepted: a send accepted after the period ended belongs to the
// next one, so the figure of a closed period is the same whenever it is computed. Sends
// still in flight are never in it: they are the separate InFlightSends figure.
func measureEmailsSent(ctx context.Context, s *ent.Scoped, p Period, _ bool, _ *ent.Usage) (int64, error) {
	n, err := s.OutboundMessage().Query().Where(
		outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStateSent),
		outboundmessage.SentAtGTE(p.Start), outboundmessage.SentAtLT(p.End),
	).Count(ctx)
	return int64(n), err
}

// measureInFlightSends counts every pending email message of the Workspace, a released claim
// included, whatever its claim time (ADR 0245).
// A closed period has none: what was still in flight at the close is counted by
// EmailsSent in the period it is accepted in.
func measureInFlightSends(ctx context.Context, s *ent.Scoped, _ Period, open bool, _ *ent.Usage) (int64, error) {
	if !open {
		return 0, nil
	}
	n, err := s.OutboundMessage().Query().Where(
		outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStatePending),
		outboundmessage.ChannelEQ(channels.Email),
	).Count(ctx)
	return int64(n), err
}

// Module is the Usage of every Workspace: the job that materializes it and the reads of what it
// stored.
type Module struct {
	client *ent.Client
	lic    *licensekey.License
	now    func() time.Time
}

// New builds the module over the raw client, the license whose `staff` feature switches the
// refresh on, and the Instance clock the refresh measures at.
func New(client *ent.Client, lic *licensekey.License, now func() time.Time) *Module {
	return &Module{client: client, lic: lic, now: now}
}

// Due is the live Workspaces, the ones the job refreshes one by one (Refresh). Without the staff
// license it is none.
func (m *Module) Due(ctx context.Context) ([]int64, error) {
	if !m.lic.Has(licensekey.FeatureStaff) {
		return nil, nil
	}
	ids, err := m.client.Workspace.Query().
		Where(workspaces.Live()).
		Order(ent.Asc(workspace.FieldID)).
		IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}
	return ids, nil
}

// Refresh closes every elapsed Usage period of the Workspace that is not closed yet and refreshes
// the Live usage of the open one, as of the clock's now. It is a pure function of now and the
// stored data: running it twice or late gives the same rows, and a closed figure is never
// rewritten. A Workspace in its deletion window or gone is left alone. Without the staff license
// it does nothing.
func (m *Module) Refresh(ctx context.Context, workspaceID int64) error {
	if !m.lic.Has(licensekey.FeatureStaff) {
		return nil
	}
	now := m.now()
	ws, err := m.client.Workspace.Query().
		Where(workspace.ID(workspaceID), workspaces.Live()).
		Select(workspace.FieldID, workspace.FieldCreatedAt).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read workspace %d: %w", workspaceID, err)
	}
	if err := refreshWorkspace(ctx, m.client.Scoped(ws.ID), PeriodOf(ws.CreatedAt), PeriodOf(now), now); err != nil {
		return fmt.Errorf("usage of workspace %d: %w", ws.ID, err)
	}
	return nil
}

func refreshWorkspace(ctx context.Context, s *ent.Scoped, first, current, now time.Time) error {
	rows, err := s.Usage().Query().Where(entusage.PeriodStartGTE(first), entusage.PeriodStartLTE(current)).All(ctx)
	if err != nil {
		return err
	}
	type key struct {
		start  time.Time
		metric Metric
	}
	stored := make(map[key]*ent.Usage, len(rows))
	for _, r := range rows {
		stored[key{r.PeriodStart.UTC(), Metric(r.Metric)}] = r
	}
	for start := first; !start.After(current); start = start.AddDate(0, 1, 0) {
		open := start.Equal(current)
		for _, m := range metrics {
			prior := stored[key{start, m.metric}]
			if prior != nil && prior.FinalizedAt != nil {
				continue
			}
			if err := materialize(ctx, s, periodFrom(start), m.metric, m.measure, open, prior, now); err != nil {
				return fmt.Errorf("%s of %s: %w", m.metric, start.Format("2006-01"), err)
			}
		}
	}
	return nil
}

// The unique constraint of the Usage table (ADR 0106): one row per period and metric.
var _ = db.Declare(
	db.Fault("usage_workspace_id_period_start_metric", "a row is inserted ON CONFLICT (workspace_id, period_start, metric): materialize updates it, raise does nothing"),
)

// materialize measures one metric and stores it: Live usage while the period is open,
// the Usage snapshot (final) once it has closed.
func materialize(ctx context.Context, s *ent.Scoped, p Period, metric Metric, measure measurer, open bool, prior *ent.Usage, now time.Time) error {
	value, err := measure(ctx, s, p, open, prior)
	if err != nil {
		return err
	}
	var closed *time.Time
	if !open {
		closed = &now
	}
	if prior == nil {
		// The contacts peak (raise) may have inserted the row since it was read: the measure
		// stored here replaces it.
		return s.Usage().Create().
			SetPeriodStart(p.Start).SetMetric(string(metric)).
			SetValue(value).SetNillableFinalizedAt(closed).SetComputedAt(now).
			OnConflictColumns(entusage.FieldWorkspaceID, entusage.FieldPeriodStart, entusage.FieldMetric).
			UpdateNewValues().
			Exec(ctx)
	}
	if closed == nil {
		return s.Usage().UpdateOneID(prior.ID).
			Where(entusage.FinalizedAtIsNil()).
			SetValue(value).SetComputedAt(now).
			Exec(ctx)
	}
	// The snapshot is a latch (ADR 0109): once final, a Usage is never rewritten.
	err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.Usage().Update().
			Where(entusage.ID(prior.ID), entusage.FinalizedAtIsNil()).
			SetValue(value).SetFinalizedAt(*closed).SetComputedAt(now).
			Save(ctx)
		return n > 0, err
	})
	// Another refresh stored the snapshot first.
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	return err
}

// Figure is one metric's value over a period.
type Figure struct {
	Metric     Metric
	Value      int64
	Final      bool
	ComputedAt time.Time
}

// figureOf is the figure a stored row holds: it is final once the period closed (finalized_at set).
func figureOf(r *ent.Usage) Figure {
	return Figure{Metric: Metric(r.Metric), Value: r.Value, Final: r.FinalizedAt != nil, ComputedAt: r.ComputedAt}
}

// WorkspaceUsage is the figures of one Workspace for one period.
type WorkspaceUsage struct {
	WorkspaceID int64
	Period      time.Time
	Figures     []Figure
}

// List is one page of the stored figures of every Workspace that has any for the
// period, by Workspace id. It reads the stored rows and never recounts.
func (m *Module) List(ctx context.Context, period time.Time, p pagination.Params) (pagination.Page[WorkspaceUsage], error) {
	period = PeriodOf(period)
	inPeriod := entusage.PeriodStart(period)
	page, err := pagination.List(ctx, p, m.client.Workspace.Query().
		Where(workspace.HasUsagesWith(inPeriod)).
		WithUsages(func(q *ent.UsageQuery) { q.Where(inPeriod).Order(ent.Asc(entusage.FieldMetric)) }).
		Order(ent.Asc(workspace.FieldID)))
	if err != nil {
		return pagination.Page[WorkspaceUsage]{}, err
	}
	return page.Map(func(w *ent.Workspace) WorkspaceUsage {
		out := WorkspaceUsage{WorkspaceID: w.ID, Period: period}
		for _, r := range w.Edges.Usages {
			out.Figures = append(out.Figures, figureOf(r))
		}
		return out
	}), nil
}

// Get is the stored figures of one Workspace for the period, by metric. It reads the
// stored rows and never recounts; a Workspace with none yet has no figures.
func (m *Module) Get(ctx context.Context, s *ent.Scoped, period time.Time) (WorkspaceUsage, error) {
	period = PeriodOf(period)
	rows, err := s.Usage().Query().
		Where(entusage.PeriodStart(period)).
		Order(ent.Asc(entusage.FieldMetric)).
		All(ctx)
	if err != nil {
		return WorkspaceUsage{}, err
	}
	out := WorkspaceUsage{WorkspaceID: s.WorkspaceID(), Period: period}
	for _, r := range rows {
		out.Figures = append(out.Figures, figureOf(r))
	}
	return out, nil
}
