package onsiteforms

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformdailyfigures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

const reportDays = 30

var _ = db.Declare(db.Fault("onsite_form_daily_figures_bucket", "a repeat increment of this report bucket uses upsert"))

type Figures struct {
	Views              int64
	Closes             int64
	Clicks             int64
	SubmitRate         *float64
	Submits            int64
	NewContacts        int64
	EmailConfirmations int64
	// Spam counts the Form submits a bot check caught; they are no part of Submits (ADR 0315).
	Spam int64
}

type ReportDay struct {
	Figures

	Day string
}

type Report struct {
	Totals Figures
	Daily  []ReportDay
}

type figureBucket struct {
	form, version int64
	device        onsiteformdef.FigureDevice
}

// recordIn increments the non-personal bucket in the transaction of the accepted interaction.
func (b figureBucket) recordIn(ctx context.Context, s *ent.Scoped, at time.Time, figures Figures) error {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return err
	}
	loc, err := timezone.Location(ws.Timezone)
	if err != nil {
		return err
	}
	return s.OnsiteFormDailyFigures().Create().
		SetOnsiteFormID(b.form).SetVersionID(b.version).SetDevice(b.device).SetDay(at.In(loc).Format(reportday.Format)).
		SetViews(figures.Views).SetCloses(figures.Closes).SetClicks(figures.Clicks).
		SetSubmits(figures.Submits).SetNewContacts(figures.NewContacts).SetEmailConfirmations(figures.EmailConfirmations).SetSpam(figures.Spam).
		OnConflictColumns(onsiteformdailyfigures.FieldWorkspaceID, onsiteformdailyfigures.FieldOnsiteFormID,
			onsiteformdailyfigures.FieldDay, onsiteformdailyfigures.FieldVersionID, onsiteformdailyfigures.FieldDevice).
		Update(func(update *ent.OnsiteFormDailyFiguresScopedUpsert) {
			update.AddViews(figures.Views).AddCloses(figures.Closes).AddClicks(figures.Clicks).
				AddSubmits(figures.Submits).AddNewContacts(figures.NewContacts).AddEmailConfirmations(figures.EmailConfirmations).
				AddSpam(figures.Spam).UpdateUpdatedAt()
		}).Exec(ctx)
}

func (m *Module) ReportOf(ctx context.Context, s *ent.Scoped, id int64) (Report, error) {
	if _, err := s.OnsiteForm().QueryWithArchived().Where(onsiteform.ID(id)).OnlyID(ctx); err != nil {
		return Report{}, db.NotFoundAs(err, ErrNotFound)
	}
	window, err := m.reportWindow(ctx, s)
	if err != nil {
		return Report{}, err
	}
	var sums []struct {
		Day                string `json:"day"`
		Views              int64  `json:"views"`
		Closes             int64  `json:"closes"`
		Clicks             int64  `json:"clicks"`
		Submits            int64  `json:"submits"`
		NewContacts        int64  `json:"new_contacts"`
		EmailConfirmations int64  `json:"email_confirmations"`
		Spam               int64  `json:"spam"`
	}
	err = s.OnsiteFormDailyFigures().Query().
		Where(onsiteformdailyfigures.OnsiteFormID(id),
			onsiteformdailyfigures.DayGTE(window.First()), onsiteformdailyfigures.DayLTE(window.Last())).
		GroupBy(onsiteformdailyfigures.FieldDay).
		Aggregate(
			sumFigure(onsiteformdailyfigures.FieldViews), sumFigure(onsiteformdailyfigures.FieldCloses),
			sumFigure(onsiteformdailyfigures.FieldClicks), sumFigure(onsiteformdailyfigures.FieldSubmits),
			sumFigure(onsiteformdailyfigures.FieldNewContacts), sumFigure(onsiteformdailyfigures.FieldEmailConfirmations),
			sumFigure(onsiteformdailyfigures.FieldSpam),
		).Scan(ctx, &sums)
	if err != nil {
		return Report{}, err
	}
	var report Report
	byDay := make(map[string]Figures, len(sums))
	for _, sum := range sums {
		byDay[sum.Day] = Figures{
			Views:              sum.Views,
			Closes:             sum.Closes,
			Clicks:             sum.Clicks,
			Submits:            sum.Submits,
			NewContacts:        sum.NewContacts,
			EmailConfirmations: sum.EmailConfirmations,
			Spam:               sum.Spam,
			SubmitRate:         submitRate(sum.Submits, sum.Views),
		}
		report.Totals.Views += sum.Views
		report.Totals.Closes += sum.Closes
		report.Totals.Clicks += sum.Clicks
		report.Totals.Submits += sum.Submits
		report.Totals.NewContacts += sum.NewContacts
		report.Totals.EmailConfirmations += sum.EmailConfirmations
		report.Totals.Spam += sum.Spam
	}
	report.Totals.SubmitRate = submitRate(report.Totals.Submits, report.Totals.Views)
	report.Daily = reportday.Fill(window, byDay, func(day string, figures Figures) ReportDay {
		return ReportDay{Day: day, Figures: figures}
	})
	return report, nil
}

func (m *Module) reportWindow(ctx context.Context, s *ent.Scoped) (reportday.Window, error) {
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
			return ok && confirmed.Form != nil
		},
		Handle: func(ctx context.Context, s *ent.Scoped, _ events.Publisher, _ events.Envelope, ev events.DomainEvent) error {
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
