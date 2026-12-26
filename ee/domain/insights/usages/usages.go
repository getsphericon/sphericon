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
// UsageMetric enum of ee/typespec/service/resources/usage.tsp). A measurer gets the
// period, whether it is still open and the prior row, so a high-water mark can keep the
// peak it already stored. Nothing else changes: the schema holds the metric as a string.
//
// Governed by ee/LICENSE.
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
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// Interval is how often the Edition's job closes elapsed periods and refreshes Live usage in every
// Workspace (Due, Refresh).
const Interval = 5 * time.Minute

// Metric names one measured figure.
type Metric string

// EmailsSent is the number of email Outbound messages a provider outside accepted (ADR 0248),
// whatever their surface or Sending source (Broadcast, Automation, Transactional, a Confirmation
// request). A Captured message, an SMS, a Telegram message and an Unconfirmed one are not counted,
// nor is a suppressed, held or failed one.
const EmailsSent Metric = "emails_sent"

// InFlightSends is the number of email sends pending, whatever their claim time: claimed and not
// yet answered, or released and waiting for a retry. It is Live usage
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

type metricDefinition struct {
	metric  Metric
	measure measurer
}

var metrics = []metricDefinition{
	{EmailsSent, measureEmailsSent},
	{InFlightSends, measureInFlightSends},
	{Contacts, measureContacts},
}

// metricOf reads a stored metric name as a Metric the registry measures; a row of a metric no longer
// measured is no figure.
func metricOf(name string) (Metric, bool) {
	for _, m := range metrics {
		if string(m.metric) == name {
			return m.metric, true
		}
	}
	return "", false
}

// measureEmailsSent counts the email Outbound messages a provider outside accepted in the period,
// by the time they were accepted: a send accepted after the period ended belongs to the
// next one, so the figure of a closed period is the same whenever it is computed. Sends
// still in flight are never in it: they are the separate InFlightSends figure.
func measureEmailsSent(ctx context.Context, s *ent.Scoped, p Period, _ bool, _ *ent.Usage) (int64, error) {
	n, err := s.OutboundMessage().Query().Where(
		handedover.Counted(), outboundmessage.ChannelEQ(channels.Email),
		outboundmessage.SentAtGTE(p.Start), outboundmessage.SentAtLT(p.End),
	).Count(ctx)
	return int64(n), err
}

// measureInFlightSends counts the pending email sends of the Workspace, whatever their claim time.
// A closed period has none: what was still in flight at the close is counted by
// EmailsSent in the period it is accepted in.
func measureInFlightSends(ctx context.Context, s *ent.Scoped, _ Period, open bool, _ *ent.Usage) (int64, error) {
	if !open {
		return 0, nil
	}
	n, err := s.OutboundMessage().Query().Where(
		outboundmessage.DeliveryStateEQ(deliverystate.Pending),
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
		if metric, ok := metricOf(r.Metric); ok {
			stored[key{r.PeriodStart.UTC(), metric}] = r
		}
	}
	for start := first; !start.After(current); start = start.AddDate(0, 1, 0) {
		open := start.Equal(current)
		for _, m := range metrics {
			prior := stored[key{start, m.metric}]
			if prior != nil && prior.FinalizedAt != nil {
				continue
			}
			if err := m.materialize(ctx, s, periodFrom(start), open, prior, now); err != nil {
				return fmt.Errorf("%s of %s: %w", m.metric, start.Format("2006-01"), err)
			}
		}
	}
	return nil
}

// The unique constraint of the Usage table (ADR 0106): one row per period and metric.
var _ = db.Declare(
	db.Fault("usage_workspace_id_period_start_metric", "a row is inserted ON CONFLICT (workspace_id, period_start, metric): materialize and raise do nothing and then update the row only while it is open, the peak only upward"),
)

// materialize measures one metric and stores it: Live usage while the period is open,
// the Usage snapshot (final) once it has closed.
func (m metricDefinition) materialize(ctx context.Context, s *ent.Scoped, p Period, open bool, prior *ent.Usage, now time.Time) error {
	value, err := m.measure(ctx, s, p, open, prior)
	if err != nil {
		return err
	}
	var closed *time.Time
	if !open {
		closed = &now
	}
	// The contacts peak is a high-water mark: a Contact write may have raised it since the refresh
	// read it, so it only ever rises (ADR 0248). Raised first, in a statement of its own, the close
	// then leaves its value alone.
	peak := m.metric == Contacts
	if prior == nil {
		// The contacts peak (raise) may have inserted the row since it was read.
		inserted, err := insertUsage(ctx, s.Usage().Create().
			SetPeriodStart(p.Start).SetMetric(string(m.metric)).
			SetValue(value).SetNillableFinalizedAt(closed).SetComputedAt(now))
		if err != nil || inserted {
			return err
		}
	}
	row := func() *ent.UsageScopedUpdate { return openUsage(s, p.Start, m.metric) }
	if peak {
		if _, err := row().Where(entusage.ValueLT(value)).SetValue(value).Save(ctx); err != nil {
			return err
		}
	}
	// The peak's value was raised above, in a statement of its own: the refresh and the close leave it alone.
	setValue := func(u *ent.UsageScopedUpdate) *ent.UsageScopedUpdate {
		if peak {
			return u
		}
		return u.SetValue(value)
	}
	if closed == nil {
		_, err = setValue(row().SetComputedAt(now)).Save(ctx)
		return err
	}
	// The snapshot is a latch (ADR 0109): once final, a Usage is never rewritten.
	// The condition of openUsage is stated again, where the check of the latches reads it.
	err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := setValue(row().Where(entusage.FinalizedAtIsNil()).SetFinalizedAt(*closed).SetComputedAt(now)).Save(ctx)
		return n > 0, err
	})
	// Another refresh stored the snapshot first.
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	return err
}

// openUsage is the update of the row of a period and metric while it is open.
func openUsage(s *ent.Scoped, periodStart time.Time, metric Metric) *ent.UsageScopedUpdate {
	return s.Usage().Update().Where(entusage.PeriodStart(periodStart), entusage.Metric(string(metric)), entusage.FinalizedAtIsNil())
}

// insertUsage inserts the row create describes unless its period and metric already have one, and
// reports whether it did.
func insertUsage(ctx context.Context, create *ent.UsageScopedCreate) (bool, error) {
	return db.Inserted(create.
		OnConflictColumns(entusage.FieldWorkspaceID, entusage.FieldPeriodStart, entusage.FieldMetric).
		DoNothing().
		Exec(ctx))
}

// Figure is one metric's value over a period.
type Figure struct {
	Metric     Metric
	Value      int64
	Final      bool
	ComputedAt time.Time
}

// figureOf is the figure a stored row holds: it is final once the period closed (finalized_at set).
func figureOf(r *ent.Usage) (Figure, bool) {
	metric, ok := metricOf(r.Metric)
	return Figure{Metric: metric, Value: r.Value, Final: r.FinalizedAt != nil, ComputedAt: r.ComputedAt}, ok
}

// figuresOf are the figures the stored rows hold, in the rows' order.
func figuresOf(rows []*ent.Usage) []Figure {
	var figures []Figure
	for _, r := range rows {
		if f, ok := figureOf(r); ok {
			figures = append(figures, f)
		}
	}
	return figures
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
		return WorkspaceUsage{WorkspaceID: w.ID, Period: period, Figures: figuresOf(w.Edges.Usages)}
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
	return WorkspaceUsage{WorkspaceID: s.WorkspaceID(), Period: period, Figures: figuresOf(rows)}, nil
}
