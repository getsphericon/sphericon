package workspaces

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/frequencycap"
	"github.com/getsphericon/sphericon/ent/sendingwindow"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/frequencycapbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/localcalendarbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/sendingwindowbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/localcalendar"
)

// The unique constraints of the sending rules (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("frequency_caps_workspace_channel_country",
		"ReplaceSendingRules refuses two caps for one Channel and country (ErrSendingRuleRepeated) and deletes the old rows first; CreateIn writes one per Channel of a new Workspace"),
	db.Fault("sending_windows_workspace_channel_country",
		"ReplaceSendingRules refuses two windows for one Channel and country (ErrSendingRuleRepeated) and deletes the old rows first; CreateIn writes one per Channel of a new Workspace"),
)

// The Diff keys of a `workspace.sending_rules_change` Audit entry: each list that changed, from
// what it was to what it became.
const (
	DiffFrequencyCaps  = "frequency_caps"
	DiffSendingWindows = "sending_windows"
)

// SendingRules are the Workspace's sending rules (ADR 0134, ADR 0137): its Frequency caps and its
// Sending windows, each in the order Channel then country (the Channel's own row first), with the
// Workspace's revision they were read at (ADR 0119).
type SendingRules struct {
	FrequencyCaps  []FrequencyCap
	SendingWindows []SendingWindow
	Revision       int64
}

// FrequencyCap is one of the Workspace's Frequency caps (ADR 0137): at most MaxMessages marketing
// messages to one Destination on Channel per rolling PeriodMinutes, for the numbers of Country or,
// with none, for every Destination on the Channel. A cap with no maximum (and so no period) removes
// the cap there.
type FrequencyCap struct {
	Channel       channels.Channel `json:"channel"`
	Country       *string          `json:"country"`
	MaxMessages   *int             `json:"maxMessages"`
	PeriodMinutes *int             `json:"periodMinutes"`
}

// SendingWindow is one of the Workspace's Sending windows (ADR 0134): the hours of the days it
// lists, in the recipient's local time, in which a marketing message on Channel may go out, for
// the numbers of Country or, with none, for every number on the Channel. A day it does not list
// stays closed.
type SendingWindow struct {
	Channel channels.Channel `json:"channel"`
	Country *string          `json:"country"`
	Hours   []OpenHours      `json:"hours"`
}

// OpenHours is the stretch of one day a Sending window is open: from the minute of the day StartMinute
// to the later EndMinute (1440 is midnight at the day's end).
type OpenHours struct {
	Day         localcalendar.Weekday `json:"day"`
	StartMinute int                   `json:"startMinute"`
	EndMinute   int                   `json:"endMinute"`
}

// WindowWeek is a Sending window's week as a person edits it (ADR 0206): each day, open or not,
// with its hours.
type WindowWeek struct {
	Monday    WindowDay
	Tuesday   WindowDay
	Wednesday WindowDay
	Thursday  WindowDay
	Friday    WindowDay
	Saturday  WindowDay
	Sunday    WindowDay
}

// WindowDay is one day of a WindowWeek: whether the window opens on it, and the local times it
// opens and closes at (HH:MM, a close at 00:00 being the day's end). A day it does not open on
// holds the hours a new window opens between, which a replacement does not read.
type WindowDay struct {
	Open   bool
	Opens  string
	Closes string
}

// newWindowOpens and newWindowCloses are the minutes of the day a new Sending window opens and
// closes at, the contract's defaults of a day (sendingwindowbounds.OpensDefault and
// sendingwindowbounds.ClosesDefault): a new Workspace's window keeps them on every day
// (startingWindow), and a closed day of a WindowWeek reads with them.
var (
	newWindowOpens  = lo.Must(minuteOf(fieldname.Opens, sendingwindowbounds.OpensDefault))
	newWindowCloses = lo.Must(minuteOf(fieldname.Closes, sendingwindowbounds.ClosesDefault))
)

// minutesPerDay is the minute a window closes at to stay open to the day's end.
const minutesPerDay = 24 * 60

// days is the week's days, Monday first, each with its name.
func (w WindowWeek) days() []struct {
	day   localcalendar.Weekday
	hours WindowDay
} {
	return []struct {
		day   localcalendar.Weekday
		hours WindowDay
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
func (w SendingWindow) Days() WindowWeek {
	open := map[localcalendar.Weekday]OpenHours{}
	for _, h := range w.Hours {
		open[h.Day] = h
	}
	day := func(d localcalendar.Weekday) WindowDay {
		h, ok := open[d]
		if !ok {
			return WindowDay{Opens: localTime(newWindowOpens), Closes: localTime(newWindowCloses)}
		}
		return WindowDay{Open: true, Opens: localTime(h.StartMinute), Closes: localTime(h.EndMinute % minutesPerDay)}
	}
	return WindowWeek{
		Monday: day(localcalendar.Monday), Tuesday: day(localcalendar.Tuesday),
		Wednesday: day(localcalendar.Wednesday), Thursday: day(localcalendar.Thursday),
		Friday: day(localcalendar.Friday), Saturday: day(localcalendar.Saturday),
		Sunday: day(localcalendar.Sunday),
	}
}

// localTime is the minute of the day as HH:MM.
func localTime(minute int) string {
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}

// SendingWindowInput is a Sending window as a replacement of the rules names it: its Channel, its
// country (nil for every number on the Channel) and its week.
type SendingWindowInput struct {
	Channel channels.Channel
	Country *string
	Days    WindowWeek
}

// ReplaceSendingRulesInput is the whole of the Workspace's sending rules, made on Revision (ADR
// 0119): a cap or a window it leaves out is removed.
type ReplaceSendingRulesInput struct {
	Revision       *int64
	FrequencyCaps  []FrequencyCap
	SendingWindows []SendingWindowInput
}

// The refusals of a replacement of the sending rules, each reported against the field of the cap or
// window it is about, as the request names it (frequencyCaps[<i>].country,
// sendingWindows[<i>].hours[<j>].endMinute).
var (
	// ErrSendingRuleChannel refuses a Channel that is none.
	ErrSendingRuleChannel = validation.RefuseField(fieldname.FrequencyCaps,
		"workspaces: unknown channel", i18n.ErrorsSendingRuleChannelUnknown)
	// ErrSendingRuleCountry refuses a country on a Channel other than a phone's: the country is the
	// number's (TakesCountry).
	ErrSendingRuleCountry = validation.RefuseField(fieldname.FrequencyCaps,
		"workspaces: a country takes a rule only on a phone channel", i18n.ErrorsSendingRuleCountryOffPhone)
	// ErrSendingRuleRepeated refuses a second cap, or a second window, for one Channel and country.
	ErrSendingRuleRepeated = validation.RefuseField(fieldname.FrequencyCaps,
		"workspaces: two rules for one channel and country", i18n.ErrorsSendingRuleRepeated)
	// ErrFrequencyCapPeriod refuses a cap with a maximum and no period, or a period and no maximum.
	ErrFrequencyCapPeriod = validation.RefuseField(fieldname.FrequencyCaps,
		"workspaces: a cap has both a maximum and a period or neither", i18n.ErrorsFrequencyCapPeriod)
	// ErrSendingWindowChannel refuses a window on a Channel that has none (HasSendingWindow).
	ErrSendingWindowChannel = validation.RefuseField(fieldname.SendingWindows,
		"workspaces: the channel has no sending window", i18n.ErrorsSendingWindowChannel)
	// ErrSendingWindowNeverOpens refuses a window open on no day: its messages would wait for ever.
	ErrSendingWindowNeverOpens = validation.RefuseField(fieldname.SendingWindows,
		"workspaces: the sending window never opens", i18n.ErrorsSendingWindowNeverOpens)
	// ErrSendingWindowHours refuses a day whose window does not close after it opens.
	ErrSendingWindowHours = validation.RefuseField(fieldname.SendingWindows,
		"workspaces: a sending window closes after it opens", i18n.ErrorsSendingWindowHours)
)

// TakesCountry reports whether rules of the Channel may be set for a country, by the number's
// country: only on a phone Channel (ADR 0134, ADR 0137).
func TakesCountry(ch channels.Channel) bool {
	switch ch {
	case channels.SMS:
		return true
	case channels.Email, channels.Telegram:
		return false
	}
	return false
}

// HasSendingWindow reports whether marketing messages on the Channel wait for a Sending window
// (ADR 0134): those of a phone Channel (TakesCountry), whose number says which zones its recipient
// may be in. Email and Telegram, which no law restricts by the hour, do not.
func HasSendingWindow(ch channels.Channel) bool {
	return TakesCountry(ch)
}

// startingCap is the Frequency cap a new Workspace has on the Channel (ADR 0137), nil for none:
// three marketing texts per 24 hours on SMS, stricter than the strictest caps on marketing texts
// since it counts every subject, and none on email and Telegram.
func startingCap(ch channels.Channel) *FrequencyCap {
	switch ch {
	case channels.SMS:
		return &FrequencyCap{Channel: ch, MaxMessages: new(3), PeriodMinutes: new(24 * 60)}
	case channels.Email, channels.Telegram:
		return nil
	}
	return nil
}

// startingWindow is the Sending window a new Workspace has on the Channel (ADR 0134), nil for none:
// a new window's hours every day on SMS (newWindowOpens to newWindowCloses), inside
// the narrowest hours the law sets in the places that set them; email and Telegram have none.
func startingWindow(ch channels.Channel) *SendingWindow {
	switch ch {
	case channels.SMS:
		hours := make([]OpenHours, 0, len(localcalendar.Weekdays))
		for _, day := range localcalendar.Weekdays {
			hours = append(hours, OpenHours{Day: day, StartMinute: newWindowOpens, EndMinute: newWindowCloses})
		}
		return &SendingWindow{Channel: ch, Hours: hours}
	case channels.Email, channels.Telegram:
		return nil
	}
	return nil
}

// writeStartingRulesIn writes the sending rules a new Workspace starts with (startingCap,
// startingWindow) through ts, the scope of the transaction that creates it.
func writeStartingRulesIn(ctx context.Context, ts *ent.Scoped) error {
	for _, ch := range channels.All() {
		if c := startingCap(ch); c != nil {
			err := ts.FrequencyCap().Create().SetChannel(c.Channel).
				SetNillableMaxMessages(c.MaxMessages).SetNillablePeriodMinutes(c.PeriodMinutes).Exec(ctx)
			if err != nil {
				return fmt.Errorf("write the starting frequency cap: %w", err)
			}
		}
		if w := startingWindow(ch); w != nil {
			err := withHours(ts.SendingWindow().Create().SetChannel(w.Channel), w.Hours).Exec(ctx)
			if err != nil {
				return fmt.Errorf("write the starting sending window: %w", err)
			}
		}
	}
	return nil
}

// SendingRules reads the sending rules of the scoped Workspace with its revision.
func (m *Module) SendingRules(ctx context.Context, s *ent.Scoped) (SendingRules, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return SendingRules{}, err
	}
	return m.SendingRulesWith(ctx, s, ws)
}

// SendingRulesWith is SendingRules for a caller that already holds the scope's Workspace row ws,
// whose revision the rules carry.
func (m *Module) SendingRulesWith(ctx context.Context, s *ent.Scoped, ws *ent.Workspace) (SendingRules, error) {
	rules, err := sendingRulesOf(ctx, s)
	if err != nil {
		return SendingRules{}, err
	}
	rules.Revision = ws.Revision
	return rules, nil
}

// ReplaceSendingRules replaces the sending rules of the scoped Workspace as a whole (ADR 0134, ADR
// 0137): a cap or a window in.FrequencyCaps or in.SendingWindows leaves out is removed. Each is
// checked first, and the first refusal is returned with nothing written: a Channel that is none
// (ErrSendingRuleChannel), a country on a Channel other than a phone's (ErrSendingRuleCountry) or
// outside the contract's form (contactbounds.CountryCode), two caps or two windows for one Channel and
// country (ErrSendingRuleRepeated), a cap with a maximum and no period or the reverse
// (ErrFrequencyCapPeriod) or either outside its bounds, a window on a Channel that has none
// (ErrSendingWindowChannel), one that opens on no day (ErrSendingWindowNeverOpens), and an open
// day whose local times are not HH:MM (localcalendarbounds.LocalTime) or that does not close after it opens
// (ErrSendingWindowHours). It is an edit made on in.Revision, as every edit of the Workspace's
// settings is (ADR 0119): a change moves the Workspace's revision and is recorded as one
// `workspace.sending_rules_change` Audit entry of the scope's actor naming each list that changed;
// a replacement that changes nothing writes and records nothing, and is still refused on a stale
// revision (ErrRevisionChanged).
func (m *Module) ReplaceSendingRules(ctx context.Context, s *ent.Scoped, in ReplaceSendingRulesInput) (SendingRules, error) {
	caps, err := checkFrequencyCaps(in.FrequencyCaps)
	if err != nil {
		return SendingRules{}, err
	}
	windows, err := checkSendingWindows(in.SendingWindows)
	if err != nil {
		return SendingRules{}, err
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		before, err := sendingRulesOf(ctx, ts)
		if err != nil {
			return err
		}
		diff := map[string]any{}
		if !slices.EqualFunc(before.FrequencyCaps, caps, sameCap) {
			diff[DiffFrequencyCaps] = events.Change(before.FrequencyCaps, caps)
		}
		if !slices.EqualFunc(before.SendingWindows, windows, sameWindow) {
			diff[DiffSendingWindows] = events.Change(before.SendingWindows, windows)
		}
		if len(diff) == 0 {
			_, err := edit(ts, in.Revision).Save(ctx)
			return err
		}
		// The rows live beside the Workspace, so its revision is moved by touching it: a form read
		// before this change is refused, as for any other of its settings.
		ws, err := edit(ts, in.Revision).SetUpdatedAt(m.now()).Save(ctx)
		if err != nil {
			return err
		}
		if err := replaceRows(ctx, ts, caps, windows); err != nil {
			return err
		}
		return events.RecordAudit(ctx, pub, events.WorkspaceAudit(ws, ts.Actor(), events.ActionWorkspaceSendingRulesChange, diff))
	})
	if err != nil {
		return SendingRules{}, err
	}
	return m.SendingRules(ctx, s)
}

// replaceRows deletes the scoped Workspace's caps and windows and writes caps and windows in their
// place, on ts, the transaction of the replacement.
func replaceRows(ctx context.Context, ts *ent.Scoped, caps []FrequencyCap, windows []SendingWindow) error {
	if _, err := ts.FrequencyCap().Delete().Exec(ctx); err != nil {
		return fmt.Errorf("delete the frequency caps: %w", err)
	}
	if _, err := ts.SendingWindow().Delete().Exec(ctx); err != nil {
		return fmt.Errorf("delete the sending windows: %w", err)
	}
	for _, c := range caps {
		err := ts.FrequencyCap().Create().SetChannel(c.Channel).SetNillableCountry(c.Country).
			SetNillableMaxMessages(c.MaxMessages).SetNillablePeriodMinutes(c.PeriodMinutes).Exec(ctx)
		if err != nil {
			return fmt.Errorf("write a frequency cap: %w", err)
		}
	}
	for _, w := range windows {
		err := withHours(ts.SendingWindow().Create().SetChannel(w.Channel).SetNillableCountry(w.Country), w.Hours).Exec(ctx)
		if err != nil {
			return fmt.Errorf("write a sending window: %w", err)
		}
	}
	return nil
}

// sendingRulesOf reads the caps and the windows of the scoped Workspace, in their order.
func sendingRulesOf(ctx context.Context, s *ent.Scoped) (SendingRules, error) {
	capRows, err := s.FrequencyCap().Query().
		Order(frequencycap.ByChannel(), frequencycap.ByCountry(entsql.OrderNullsFirst())).All(ctx)
	if err != nil {
		return SendingRules{}, err
	}
	windowRows, err := s.SendingWindow().Query().
		Order(sendingwindow.ByChannel(), sendingwindow.ByCountry(entsql.OrderNullsFirst())).All(ctx)
	if err != nil {
		return SendingRules{}, err
	}
	rules := SendingRules{FrequencyCaps: make([]FrequencyCap, 0, len(capRows)), SendingWindows: make([]SendingWindow, 0, len(windowRows))}
	for _, r := range capRows {
		rules.FrequencyCaps = append(rules.FrequencyCaps,
			FrequencyCap{Channel: r.Channel, Country: r.Country, MaxMessages: r.MaxMessages, PeriodMinutes: r.PeriodMinutes})
	}
	for _, r := range windowRows {
		rules.SendingWindows = append(rules.SendingWindows, SendingWindow{Channel: r.Channel, Country: r.Country, Hours: WindowHours(r)})
	}
	return rules, nil
}

// checkFrequencyCaps checks every cap and answers them in the order the rows are read in.
func checkFrequencyCaps(caps []FrequencyCap) ([]FrequencyCap, error) {
	if err := validation.Items(fieldname.FrequencyCaps, len(caps), 0, frequencycapbounds.FrequencyCapsMaxItems); err != nil {
		return nil, err
	}
	out := make([]FrequencyCap, 0, len(caps))
	seen := map[ruleKey]bool{}
	for i, c := range caps {
		at := fieldpath.Index(fieldname.FrequencyCaps, i)
		key, err := checkRuleKey(at, c.Channel, c.Country)
		if err != nil {
			return nil, err
		}
		if seen[key] {
			return nil, ErrSendingRuleRepeated.On(key.field(at))
		}
		seen[key] = true
		if (c.MaxMessages == nil) != (c.PeriodMinutes == nil) {
			missing := fieldname.PeriodMinutes
			if c.MaxMessages == nil {
				missing = fieldname.MaxMessages
			}
			return nil, ErrFrequencyCapPeriod.On(validation.Nested(at, missing))
		}
		if c.MaxMessages != nil {
			if err := validation.Range(validation.Nested(at, fieldname.MaxMessages), *c.MaxMessages,
				frequencycapbounds.MaxMessagesMin, frequencycapbounds.MaxMessagesMax); err != nil {
				return nil, err
			}
			if err := validation.Range(validation.Nested(at, fieldname.PeriodMinutes), *c.PeriodMinutes,
				frequencycapbounds.PeriodMinutesMin, frequencycapbounds.PeriodMinutesMax); err != nil {
				return nil, err
			}
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b FrequencyCap) int { return compareRuleKeys(a.Channel, a.Country, b.Channel, b.Country) })
	return out, nil
}

// checkSendingWindows checks every window and answers them in the order the rows are read in,
// each one's hours Monday first.
func checkSendingWindows(windows []SendingWindowInput) ([]SendingWindow, error) {
	if err := validation.Items(fieldname.SendingWindows, len(windows), 0, sendingwindowbounds.SendingWindowsMaxItems); err != nil {
		return nil, err
	}
	out := make([]SendingWindow, 0, len(windows))
	seen := map[ruleKey]bool{}
	for i := range windows {
		w := &windows[i]
		at := fieldpath.Index(fieldname.SendingWindows, i)
		key, err := checkRuleKey(at, w.Channel, w.Country)
		if err != nil {
			return nil, err
		}
		if !HasSendingWindow(w.Channel) {
			return nil, ErrSendingWindowChannel.On(validation.Nested(at, fieldname.Channel))
		}
		if seen[key] {
			return nil, ErrSendingRuleRepeated.On(key.field(at))
		}
		seen[key] = true
		hours, err := checkWeek(validation.Nested(at, fieldname.Days), w.Days)
		if err != nil {
			return nil, err
		}
		out = append(out, SendingWindow{Channel: w.Channel, Country: w.Country, Hours: hours})
	}
	slices.SortFunc(out, func(a, b SendingWindow) int { return compareRuleKeys(a.Channel, a.Country, b.Channel, b.Country) })
	return out, nil
}

// checkWeek checks the week of the window whose days are at, and answers the hours of the days it
// opens on, Monday first. A closed day's hours are not read.
func checkWeek(at string, week WindowWeek) ([]OpenHours, error) {
	hours := make([]OpenHours, 0, len(localcalendar.Weekdays))
	for _, d := range week.days() {
		if !d.hours.Open {
			continue
		}
		day := validation.Nested(at, string(d.day))
		start, err := minuteOf(validation.Nested(day, fieldname.Opens), d.hours.Opens)
		if err != nil {
			return nil, err
		}
		closes := validation.Nested(day, fieldname.Closes)
		end, err := minuteOf(closes, d.hours.Closes)
		if err != nil {
			return nil, err
		}
		if end == 0 {
			end = minutesPerDay
		}
		if end <= start {
			return nil, ErrSendingWindowHours.On(closes)
		}
		hours = append(hours, OpenHours{Day: d.day, StartMinute: start, EndMinute: end})
	}
	if len(hours) == 0 {
		return nil, ErrSendingWindowNeverOpens.On(at)
	}
	return hours, nil
}

// minuteOf is the minute of the day of the local time s (HH:MM), refused on field when it is not
// one.
func minuteOf(field, s string) (int, error) {
	if err := validation.Pattern(field, s, localcalendarbounds.LocalTimePattern); err != nil {
		return 0, err
	}
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, fmt.Errorf("local time %q: %w", s, err)
	}
	return t.Hour()*60 + t.Minute(), nil
}

// ruleKey is what a Workspace has one cap and one window per: a Channel and a country, "" for the
// Channel's own.
type ruleKey struct {
	channel channels.Channel
	country string
}

// field is the field of the cap or window at that names its key: its country, or its Channel for
// the Channel's own rule.
func (k ruleKey) field(at string) string {
	if k.country == "" {
		return validation.Nested(at, fieldname.Channel)
	}
	return validation.Nested(at, fieldname.Country)
}

// checkRuleKey checks the Channel and the country of the cap or window at.
func checkRuleKey(at string, ch channels.Channel, country *string) (ruleKey, error) {
	if !ch.Valid() {
		return ruleKey{}, ErrSendingRuleChannel.On(validation.Nested(at, fieldname.Channel))
	}
	if country == nil {
		return ruleKey{channel: ch}, nil
	}
	if err := validation.Pattern(validation.Nested(at, fieldname.Country), *country, contactbounds.CountryCodePattern); err != nil {
		return ruleKey{}, err
	}
	if !TakesCountry(ch) {
		return ruleKey{}, ErrSendingRuleCountry.On(validation.Nested(at, fieldname.Country))
	}
	return ruleKey{channel: ch, country: *country}, nil
}

// compareRuleKeys orders rules as the rows are read: by Channel, then the Channel's own row before
// a country's, the countries in order.
func compareRuleKeys(aCh channels.Channel, aCountry *string, bCh channels.Channel, bCountry *string) int {
	if c := cmp.Compare(aCh, bCh); c != 0 {
		return c
	}
	switch {
	case aCountry == nil && bCountry == nil:
		return 0
	case aCountry == nil:
		return -1
	case bCountry == nil:
		return 1
	}
	return cmp.Compare(*aCountry, *bCountry)
}

func sameCap(a, b FrequencyCap) bool {
	return a.Channel == b.Channel && optional.Equal(a.Country, b.Country) &&
		optional.Equal(a.MaxMessages, b.MaxMessages) && optional.Equal(a.PeriodMinutes, b.PeriodMinutes)
}

func sameWindow(a, b SendingWindow) bool {
	return a.Channel == b.Channel && optional.Equal(a.Country, b.Country) && slices.Equal(a.Hours, b.Hours)
}

// WindowHours is the hours of the days a Sending window row is open on, Monday first: the one
// reading of its columns.
func WindowHours(r *ent.SendingWindow) []OpenHours {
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
	hours := make([]OpenHours, 0, len(days))
	for _, d := range days {
		if d.opens != nil && d.closes != nil {
			hours = append(hours, OpenHours{Day: d.day, StartMinute: *d.opens, EndMinute: *d.closes})
		}
	}
	return hours
}

// windowCreate is a create of a Sending window row, through the raw client or the scope: what sets
// the hours of each day.
type windowCreate[T any] interface {
	SetMondayOpens(minute int) T
	SetMondayCloses(minute int) T
	SetTuesdayOpens(minute int) T
	SetTuesdayCloses(minute int) T
	SetWednesdayOpens(minute int) T
	SetWednesdayCloses(minute int) T
	SetThursdayOpens(minute int) T
	SetThursdayCloses(minute int) T
	SetFridayOpens(minute int) T
	SetFridayCloses(minute int) T
	SetSaturdayOpens(minute int) T
	SetSaturdayCloses(minute int) T
	SetSundayOpens(minute int) T
	SetSundayCloses(minute int) T
}

// withHours is the create c with the hours of each day the window is open on; a day hours do not
// list stays closed (its columns null).
func withHours[T windowCreate[T]](c T, hours []OpenHours) T {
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
