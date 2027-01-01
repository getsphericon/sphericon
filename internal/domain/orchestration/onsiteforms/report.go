package onsiteforms

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	"github.com/getsphericon/sphericon/ent/onsiteformdailystepfigures"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

const reportDays = 30

var _ = db.Declare(
	db.Fault("onsite_form_daily_figures_bucket", "a repeat increment of this report bucket uses upsert"),
	db.Fault("onsite_form_daily_step_figures_bucket", "a repeat increment of this step bucket uses upsert"),
)

type Figures struct {
	Views              int64
	Closes             int64
	Clicks             int64
	SubmitRate         *float64
	Submits            int64
	NewContacts        int64 `sql:"new_contacts"`
	EmailConfirmations int64 `sql:"email_confirmations"`
	// Spam counts the Form submits a bot check caught; they are no part of Submits (ADR 0315).
	Spam int64
}

// add sums the counts of other into f; SubmitRate is left to the caller.
func (f *Figures) add(other Figures) {
	f.Views += other.Views
	f.Closes += other.Closes
	f.Clicks += other.Clicks
	f.Submits += other.Submits
	f.NewContacts += other.NewContacts
	f.EmailConfirmations += other.EmailConfirmations
	f.Spam += other.Spam
}

type ReportDay struct {
	Figures

	Day             string
	CapturedRevenue money.Amount
}

type DeviceFigures struct {
	Device          onsiteformdef.FigureDevice
	Figures         Figures
	CapturedRevenue money.Amount
}

type Report struct {
	Versions          []int32
	ByDevice          []DeviceFigures
	ReportingCurrency *string
	CapturedRevenue   money.Amount
	Totals            Figures
	Daily             []ReportDay
}

type figureBucket struct {
	form, version int64
	device        onsiteformdef.FigureDevice
}

// recordIn increments the non-personal bucket in the transaction of the accepted interaction.
func (b figureBucket) recordIn(ctx context.Context, s *scoped.Scoped, at time.Time, figures Figures) error {
	day, err := dayOf(ctx, s, at)
	if err != nil {
		return err
	}
	return b.recordDayIn(ctx, s, day, figures)
}

func (b figureBucket) recordDayIn(ctx context.Context, s *scoped.Scoped, day string, figures Figures) error {
	return s.OnsiteFormDailyFigures().Create().
		SetOnsiteFormID(b.form).SetVersionID(b.version).SetDevice(b.device).SetDay(day).
		SetViews(figures.Views).SetCloses(figures.Closes).SetClicks(figures.Clicks).
		SetSubmits(figures.Submits).SetNewContacts(figures.NewContacts).SetEmailConfirmations(figures.EmailConfirmations).SetSpam(figures.Spam).
		OnConflictColumns(onsiteformdailyfigures.FieldWorkspaceID, onsiteformdailyfigures.FieldOnsiteFormID,
			onsiteformdailyfigures.FieldDay, onsiteformdailyfigures.FieldVersionID, onsiteformdailyfigures.FieldDevice).
		Update(func(update *scoped.OnsiteFormDailyFiguresScopedUpsert) {
			update.AddViews(figures.Views).AddCloses(figures.Closes).AddClicks(figures.Clicks).
				AddSubmits(figures.Submits).AddNewContacts(figures.NewContacts).AddEmailConfirmations(figures.EmailConfirmations).
				AddSpam(figures.Spam).UpdateUpdatedAt()
		}).Exec(ctx)
}

// reachedIn counts a Form step reached in the step rollup beside the daily figures (ADR 0360).
func (b figureBucket) reachedIn(ctx context.Context, s *scoped.Scoped, at time.Time, step onsiteformdef.Step) error {
	day, err := dayOf(ctx, s, at)
	if err != nil {
		return err
	}
	return s.OnsiteFormDailyStepFigures().Create().
		SetOnsiteFormID(b.form).SetVersionID(b.version).SetDevice(b.device).SetDay(day).SetStep(string(step)).SetReached(1).
		OnConflictColumns(onsiteformdailystepfigures.FieldWorkspaceID, onsiteformdailystepfigures.FieldOnsiteFormID,
			onsiteformdailystepfigures.FieldDay, onsiteformdailystepfigures.FieldVersionID, onsiteformdailystepfigures.FieldDevice,
			onsiteformdailystepfigures.FieldStep).
		Update(func(update *scoped.OnsiteFormDailyStepFiguresScopedUpsert) {
			update.AddReached(1).UpdateUpdatedAt()
		}).Exec(ctx)
}

// dayOf is the calendar day of at in the Workspace's time zone.
func dayOf(ctx context.Context, s *scoped.Scoped, at time.Time) (string, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return "", err
	}
	loc, err := timezone.Location(ws.Timezone)
	if err != nil {
		return "", err
	}
	return at.In(loc).Format(reportday.Format), nil
}

func (m *Module) ReportOf(ctx context.Context, s *scoped.Scoped, id int64, version *int32) (Report, error) {
	var report Report
	err := m.bus.WithinSnapshotTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		report, err = m.reportIn(ctx, ts, id, version)
		return err
	})
	return report, err
}

func (m *Module) reportIn(ctx context.Context, s *scoped.Scoped, id int64, version *int32) (Report, error) {
	if _, err := s.OnsiteForm().QueryWithArchived().Where(onsiteform.ID(id)).OnlyID(ctx); err != nil {
		return Report{}, db.NotFoundAs(err, ErrNotFound)
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return Report{}, err
	}
	window, err := reportday.TrailingIn(m.now(), ws.Timezone, reportDays)
	if err != nil {
		return Report{}, err
	}
	report := Report{ReportingCurrency: ws.ReportingCurrency}
	selected, err := report.selectVersion(ctx, s, id, version)
	if err != nil {
		return Report{}, err
	}
	q := s.OnsiteFormDailyFigures().Query().
		Where(onsiteformdailyfigures.OnsiteFormID(id),
			onsiteformdailyfigures.DayGTE(window.First()), onsiteformdailyfigures.DayLTE(window.Last()))
	if selected != 0 {
		q.Where(onsiteformdailyfigures.VersionID(selected))
	}
	var sums []struct {
		Figures

		Day    string
		Device onsiteformdef.FigureDevice
	}
	err = q.GroupBy(onsiteformdailyfigures.FieldDay, onsiteformdailyfigures.FieldDevice).
		Aggregate(
			sumFigure(onsiteformdailyfigures.FieldViews), sumFigure(onsiteformdailyfigures.FieldCloses),
			sumFigure(onsiteformdailyfigures.FieldClicks), sumFigure(onsiteformdailyfigures.FieldSubmits),
			sumFigure(onsiteformdailyfigures.FieldNewContacts), sumFigure(onsiteformdailyfigures.FieldEmailConfirmations),
			sumFigure(onsiteformdailyfigures.FieldSpam),
		).Scan(ctx, &sums)
	if err != nil {
		return Report{}, err
	}
	byDay := make(map[string]ReportDay)
	byDevice := make(map[onsiteformdef.FigureDevice]DeviceFigures)
	for _, sum := range sums {
		report.Totals.add(sum.Figures)
		day, device := byDay[sum.Day], byDevice[sum.Device]
		day.add(sum.Figures)
		device.Figures.add(sum.Figures)
		byDay[sum.Day], byDevice[sum.Device] = day, device
	}
	if report.Totals.Submits != 0 && ws.ReportingCurrency != nil {
		captures, err := m.captures(ctx, s, id, window)
		if err != nil {
			return Report{}, err
		}
		for _, c := range captures {
			if selected != 0 && selected != c.version {
				continue
			}
			day, device := byDay[c.day], byDevice[c.device]
			day.CapturedRevenue = day.CapturedRevenue.Plus(c.amount)
			device.CapturedRevenue = device.CapturedRevenue.Plus(c.amount)
			byDay[c.day], byDevice[c.device] = day, device
			report.CapturedRevenue = report.CapturedRevenue.Plus(c.amount)
		}
	}
	report.Totals.SubmitRate = submitRate(report.Totals.Submits, report.Totals.Views)
	report.Daily = reportday.Fill(window, byDay, func(day string, row ReportDay) ReportDay {
		row.Day = day
		row.SubmitRate = submitRate(row.Submits, row.Views)
		return row
	})
	for _, device := range slices.Sorted(maps.Keys(byDevice)) {
		row := byDevice[device]
		row.Device = device
		row.Figures.SubmitRate = submitRate(row.Figures.Submits, row.Figures.Views)
		report.ByDevice = append(report.ByDevice, row)
	}
	return report, nil
}

// selectVersion keeps every published version in the selector and resolves the
// requested number to its row ID. Zero includes all published versions.
func (report *Report) selectVersion(ctx context.Context, s *scoped.Scoped, id int64, version *int32) (int64, error) {
	versions, err := s.OnsiteFormVersion().Query().
		Where(onsiteformversion.OnsiteFormID(id), onsiteformversion.PublishedAtNotNil()).
		Order(ent.Desc(onsiteformversion.FieldVersion)).
		Select(onsiteformversion.FieldID, onsiteformversion.FieldVersion).All(ctx)
	if err != nil {
		return 0, err
	}
	var selected int64
	for _, v := range versions {
		number := narrow.Int32(v.Version)
		report.Versions = append(report.Versions, number)
		if version != nil && *version == number {
			selected = v.ID
		}
	}
	if version != nil && selected == 0 {
		return 0, ErrNotFound
	}
	return selected, nil
}

func (m *Module) reportWindow(ctx context.Context, s *scoped.Scoped) (reportday.Window, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return reportday.Window{}, err
	}
	return reportday.TrailingIn(m.now(), ws.Timezone, reportDays)
}

func sumFigure(field string) ent.AggregateFunc {
	return ent.As(ent.Sum(field), field)
}

func submitRate(submits, views int64) *float64 {
	if views == 0 {
		return nil
	}
	return new(float64(submits) / float64(views))
}

// ConfirmationReportSubscriber credits a newly confirmed address in the bucket of the filling that asked for it.
func ConfirmationReportSubscriber(bus *events.Bus) events.Subscriber {
	return events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			confirmed, ok := ev.(*contactevents.EmailConfirmed)
			// A confirmation through a Captured message's link is nobody the form reached.
			return ok && confirmed.Form != nil && !confirmed.Captured
		},
		Handle: func(ctx context.Context, s *scoped.Scoped, _ events.Envelope, ev events.DomainEvent) error {
			confirmed, _ := ev.(*contactevents.EmailConfirmed) // Wants established the type.
			form := confirmed.Form
			first, err := bus.ClaimReceiptIn(ctx, s, "onsite_form.email_confirmation_report", form.Filling)
			if err != nil || !first {
				return err
			}
			// The Confirmation counts on the day, version and device of the filling it confirms (ADR 0326).
			return (figureBucket{form: form.ID, version: form.VersionID, device: deviceOf(form.Device)}).recordIn(ctx, s, time.Unix(form.FilledAt, 0),
				Figures{EmailConfirmations: 1})
		},
	}
}

// deviceOf is the figures' device of the one a form was filled on: a value outside the enum is
// counted as unknown, since the report keeps no row it cannot name.
func deviceOf(text string) onsiteformdef.FigureDevice {
	device, ok := closedset.ParseValid(text, onsiteformdailyfigures.DeviceValidator)
	if !ok {
		return onsiteformdef.FigureDeviceUnknown
	}
	return device
}
