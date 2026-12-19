package sendingwindow

import (
	"context"
	"errors"
	"fmt"
	"slices"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	entwindow "github.com/getsphericon/sphericon/ent/sendingwindow"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/sendingwindowbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/sendingrulekey"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// The unique constraint of the windows (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault("sending_windows_workspace_channel_country",
		"ReplaceIn is given windows Check has passed, which refuses two windows for one Channel and country (sendingrulekey.ErrRepeated), and deletes the old rows first"),
)

// The refusals of a window, each reported against the field of the window it is about
// (sendingWindows[<i>].hours[<j>].endMinute).
var (
	// ErrChannel refuses a window on a Channel that has none (channels.Channel.HasSendingWindow).
	ErrChannel = validation.RefuseField(fieldname.SendingWindows,
		"sendingwindow: the channel has no sending window", i18n.ErrorsSendingWindowChannel)
	// ErrNeverOpens refuses a window open on no day: its messages would wait for ever.
	ErrNeverOpens = validation.RefuseField(fieldname.SendingWindows,
		"sendingwindow: the sending window never opens", i18n.ErrorsSendingWindowNeverOpens)
	// ErrHours refuses a day whose window does not close after it opens.
	ErrHours = validation.RefuseField(fieldname.SendingWindows,
		"sendingwindow: a sending window closes after it opens", i18n.ErrorsSendingWindowHours)
)

// Setting is one of the Workspace's Sending windows (ADR 0134): the hours of the days it
// lists, in the recipient's local time, in which a marketing message on Channel may go out, for
// the numbers of Country or, with none, for every number on the Channel. A day it does not list
// stays closed.
type Setting struct {
	Channel channels.Channel   `json:"channel"`
	Country *string            `json:"country"`
	Hours   []window.OpenHours `json:"hours"`
}

// Week is a Sending window's week as a person edits it (ADR 0206): each day, open or not,
// with its hours.
type Week struct {
	Monday    Day
	Tuesday   Day
	Wednesday Day
	Thursday  Day
	Friday    Day
	Saturday  Day
	Sunday    Day
}

// Day is one day of a Week: whether the window opens on it, and the local times it
// opens and closes at (HH:MM, a close at 00:00 being the day's end). A day it does not open on
// holds the hours a new window opens between, which a replacement does not read.
type Day struct {
	Open   bool
	Opens  string
	Closes string
}

// days is the week's days, Monday first, each with its name.
func (w Week) days() []struct {
	day   localcalendar.Weekday
	hours Day
} {
	return []struct {
		day   localcalendar.Weekday
		hours Day
	}{
		{localcalendar.Monday, w.Monday},
		{localcalendar.Tuesday, w.Tuesday},
		{localcalendar.Wednesday, w.Wednesday},
		{localcalendar.Thursday, w.Thursday},
		{localcalendar.Friday, w.Friday},
		{localcalendar.Saturday, w.Saturday},
		{localcalendar.Sunday, w.Sunday},
	}
}

// Days is the window's week: each day it lists open with its hours, every other day closed.
func (w Setting) Days() Week {
	open := map[localcalendar.Weekday]window.OpenHours{}
	for _, h := range w.Hours {
		open[h.Day] = h
	}
	day := func(d localcalendar.Weekday) Day {
		h, ok := open[d]
		if !ok {
			return Day{Opens: sendingwindowbounds.OpensDefault, Closes: sendingwindowbounds.ClosesDefault}
		}
		opens, closes := h.Times()
		return Day{Open: true, Opens: opens, Closes: closes}
	}
	return Week{
		Monday: day(localcalendar.Monday), Tuesday: day(localcalendar.Tuesday),
		Wednesday: day(localcalendar.Wednesday), Thursday: day(localcalendar.Thursday),
		Friday: day(localcalendar.Friday), Saturday: day(localcalendar.Saturday),
		Sunday: day(localcalendar.Sunday),
	}
}

// SettingInput is a Sending window as a replacement of the rules names it: its Channel, its
// country (nil for every number on the Channel) and its week.
type SettingInput struct {
	Channel channels.Channel
	Country *string
	Days    Week
}

// Check checks every window and answers them in the order the rows are read in,
// each one's hours Monday first.
func Check(windows []SettingInput) ([]Setting, error) {
	if err := validation.Items(fieldname.SendingWindows, len(windows), 0, sendingwindowbounds.SendingWindowsMaxItems); err != nil {
		return nil, err
	}
	out := make([]Setting, 0, len(windows))
	seen := map[sendingrulekey.Key]bool{}
	for i := range windows {
		w := &windows[i]
		at := fieldpath.Index(fieldname.SendingWindows, i)
		key, err := sendingrulekey.Check(at, w.Channel, w.Country, contactbounds.CountryCodePattern)
		if err != nil {
			return nil, err
		}
		if !w.Channel.HasSendingWindow() {
			return nil, ErrChannel.On(validation.Nested(at, fieldname.Channel))
		}
		if seen[key] {
			return nil, sendingrulekey.ErrRepeated.On(key.Field(at))
		}
		seen[key] = true
		hours, err := checkWeek(validation.Nested(at, fieldname.Days), w.Days)
		if err != nil {
			return nil, err
		}
		out = append(out, Setting{Channel: w.Channel, Country: w.Country, Hours: hours})
	}
	slices.SortFunc(out, func(a, b Setting) int { return sendingrulekey.Compare(a.Key(), b.Key()) })
	return out, nil
}

// checkWeek checks the week of the window whose days are at, and answers the hours of the days it
// opens on, Monday first. A closed day's hours are not read.
func checkWeek(at string, week Week) ([]window.OpenHours, error) {
	hours := make([]window.OpenHours, 0, len(localcalendar.Weekdays))
	for _, d := range week.days() {
		if !d.hours.Open {
			continue
		}
		day := validation.Nested(at, string(d.day))
		h, err := window.ParseHours(d.day, d.hours.Opens, d.hours.Closes)
		switch {
		case errors.Is(err, window.ErrOpens):
			return nil, validation.PatternRefusal(validation.Nested(day, fieldname.Opens))
		case errors.Is(err, window.ErrCloses):
			return nil, validation.PatternRefusal(validation.Nested(day, fieldname.Closes))
		case errors.Is(err, window.ErrHoursOrder):
			return nil, ErrHours.On(validation.Nested(day, fieldname.Closes))
		case err != nil:
			return nil, fmt.Errorf("parse window hours: %w", err)
		}
		hours = append(hours, h)
	}
	if len(hours) == 0 {
		return nil, ErrNeverOpens.On(at)
	}
	return hours, nil
}

// Key is the Channel and the country the setting is for.
func (s Setting) Key() sendingrulekey.Key { return sendingrulekey.Of(s.Channel, s.Country) }

// Same reports whether two settings are one window.
func Same(a, b Setting) bool {
	return a.Channel == b.Channel && optional.Equal(a.Country, b.Country) && slices.Equal(a.Hours, b.Hours)
}

// Default is the Sending window a Workspace has on the Channel (ADR 0134) while it holds no row of its
// own there, nil for none: the contract's default hours every day on SMS, inside
// the narrowest hours the law sets in the places that set them; email and Telegram have none.
func Default(ch channels.Channel) *Setting {
	switch ch {
	case channels.SMS:
		hours := make([]window.OpenHours, 0, len(localcalendar.Weekdays))
		for _, day := range localcalendar.Weekdays {
			h := lo.Must(window.ParseHours(day, sendingwindowbounds.OpensDefault, sendingwindowbounds.ClosesDefault))
			hours = append(hours, h)
		}
		return &Setting{Channel: ch, Hours: hours}
	case channels.Email, channels.Telegram:
		return nil
	}
	return nil
}

// WithDefaults is rows with the Channel's Default added for each Channel that has no own row among
// them, in the order the rows are read in: the rules a Workspace holding rows has.
func WithDefaults(rows []Setting) []Setting {
	rows = slices.Clone(rows)
	for _, ch := range channels.All() {
		d := Default(ch)
		if d == nil || slices.ContainsFunc(rows, func(r Setting) bool { return r.Channel == ch && r.Country == nil }) {
			continue
		}
		rows = append(rows, *d)
	}
	slices.SortFunc(rows, func(a, b Setting) int { return sendingrulekey.Compare(a.Key(), b.Key()) })
	return rows
}

// WithoutFallback is rows with, for each Channel that has a Default and no own row among them, an
// own row open all day: a replacement that leaves such a Channel out lifts the window there rather
// than leaving the Default to apply.
func WithoutFallback(rows []Setting) []Setting {
	rows = slices.Clone(rows)
	for _, ch := range channels.All() {
		if Default(ch) == nil || slices.ContainsFunc(rows, func(r Setting) bool { return r.Channel == ch && r.Country == nil }) {
			continue
		}
		hours := make([]window.OpenHours, 0, len(localcalendar.Weekdays))
		for _, day := range localcalendar.Weekdays {
			hours = append(hours, lo.Must(window.ParseHours(day, "00:00", "00:00")))
		}
		rows = append(rows, Setting{Channel: ch, Hours: hours})
	}
	slices.SortFunc(rows, func(a, b Setting) int { return sendingrulekey.Compare(a.Key(), b.Key()) })
	return rows
}

// Settings reads the windows of the scoped Workspace in the order Channel then country (the
// Channel's own row first): its rows, and the Default of each Channel it holds no own row on.
func (m *Module) Settings(ctx context.Context, s *ent.Scoped) ([]Setting, error) {
	rows, err := s.SendingWindow().Query().
		Order(entwindow.ByChannel(), entwindow.ByCountry(entsql.OrderNullsFirst())).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("sendingwindow: read the windows: %w", err)
	}
	out := make([]Setting, 0, len(rows))
	for _, r := range rows {
		out = append(out, Setting{Channel: r.Channel, Country: r.Country, Hours: Hours(r)})
	}
	return WithDefaults(out), nil
}

// ReplaceIn deletes the scoped Workspace's windows and writes windows in their place, on ts, the
// transaction of the replacement. windows are those Check answered.
func (m *Module) ReplaceIn(ctx context.Context, ts *ent.Scoped, windows []Setting) error {
	if _, err := ts.SendingWindow().Delete().Exec(ctx); err != nil {
		return fmt.Errorf("delete the sending windows: %w", err)
	}
	for _, w := range windows {
		err := withHours(ts.SendingWindow().Create().SetChannel(w.Channel).SetNillableCountry(w.Country), w.Hours).Exec(ctx)
		if err != nil {
			return fmt.Errorf("write a sending window: %w", err)
		}
	}
	return nil
}

// Hours is the hours of the days a Sending window row is open on, Monday first: the one
// reading of its columns.
func Hours(r *ent.SendingWindow) []window.OpenHours {
	days := []struct {
		day           localcalendar.Weekday
		opens, closes *int
	}{
		{localcalendar.Monday, r.MondayOpens, r.MondayCloses},
		{localcalendar.Tuesday, r.TuesdayOpens, r.TuesdayCloses},
		{localcalendar.Wednesday, r.WednesdayOpens, r.WednesdayCloses},
		{localcalendar.Thursday, r.ThursdayOpens, r.ThursdayCloses},
		{localcalendar.Friday, r.FridayOpens, r.FridayCloses},
		{localcalendar.Saturday, r.SaturdayOpens, r.SaturdayCloses},
		{localcalendar.Sunday, r.SundayOpens, r.SundayCloses},
	}
	hours := make([]window.OpenHours, 0, len(days))
	for _, d := range days {
		if d.opens != nil && d.closes != nil {
			hours = append(hours, window.OpenHours{Day: d.day, StartMinute: *d.opens, EndMinute: *d.closes})
		}
	}
	return hours
}

// withHours is the create c with the hours of each day the window is open on; a day hours do not
// list stays closed (its columns null).
func withHours(c *ent.SendingWindowScopedCreate, hours []window.OpenHours) *ent.SendingWindowScopedCreate {
	for _, h := range hours {
		switch h.Day {
		case localcalendar.Monday:
			c = c.SetMondayOpens(h.StartMinute).SetMondayCloses(h.EndMinute)
		case localcalendar.Tuesday:
			c = c.SetTuesdayOpens(h.StartMinute).SetTuesdayCloses(h.EndMinute)
		case localcalendar.Wednesday:
			c = c.SetWednesdayOpens(h.StartMinute).SetWednesdayCloses(h.EndMinute)
		case localcalendar.Thursday:
			c = c.SetThursdayOpens(h.StartMinute).SetThursdayCloses(h.EndMinute)
		case localcalendar.Friday:
			c = c.SetFridayOpens(h.StartMinute).SetFridayCloses(h.EndMinute)
		case localcalendar.Saturday:
			c = c.SetSaturdayOpens(h.StartMinute).SetSaturdayCloses(h.EndMinute)
		case localcalendar.Sunday:
			c = c.SetSundayOpens(h.StartMinute).SetSundayCloses(h.EndMinute)
		}
	}
	return c
}
