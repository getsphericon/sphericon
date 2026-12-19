package frequencycap

import (
	"context"
	"fmt"
	"slices"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	entcap "github.com/getsphericon/sphericon/ent/frequencycap"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/frequencycapbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/sendingrulekey"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
)

// The unique constraint of the caps (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault("frequency_caps_workspace_channel_country",
		"ReplaceIn is given caps Check has passed, which refuses two caps for one Channel and country (ErrRepeated), and deletes the old rows first"),
)

// ErrPeriod refuses a cap with a maximum and no period, or a period and no maximum.
var ErrPeriod = validation.RefuseField(fieldname.FrequencyCaps,
	"frequencycap: a cap has both a maximum and a period or neither", i18n.ErrorsFrequencyCapPeriod)

// Setting is one of the Workspace's Frequency caps (ADR 0137): at most MaxMessages marketing
// messages to one Destination on Channel per rolling PeriodMinutes, for the numbers of Country or,
// with none, for every Destination on the Channel. A cap with no maximum (and so no period) removes
// the cap there.
type Setting struct {
	Channel       channels.Channel `json:"channel"`
	Country       *string          `json:"country"`
	MaxMessages   *int             `json:"maxMessages"`
	PeriodMinutes *int             `json:"periodMinutes"`
}

// Key is the Channel and the country the setting is for.
func (s Setting) Key() sendingrulekey.Key { return sendingrulekey.Of(s.Channel, s.Country) }

// Same reports whether two settings are one cap.
func Same(a, b Setting) bool {
	return a.Channel == b.Channel && optional.Equal(a.Country, b.Country) &&
		optional.Equal(a.MaxMessages, b.MaxMessages) && optional.Equal(a.PeriodMinutes, b.PeriodMinutes)
}

// Default is the Channel's own cap a Workspace has while it holds no row of its own on the Channel
// (ADR 0137), nil for none: three marketing texts per 24 hours on SMS, stricter than the strictest
// caps on marketing texts since it counts every subject, and none on email and Telegram. A new
// Workspace writes no row, so a read of its caps and the send both see this one.
func Default(ch channels.Channel) *Setting {
	switch ch {
	case channels.SMS:
		return &Setting{Channel: ch, MaxMessages: new(3), PeriodMinutes: new(24 * 60)}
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
// own row with no cap: a replacement that leaves such a Channel out lifts the cap there rather than
// leaving the Default to apply.
func WithoutFallback(rows []Setting) []Setting {
	rows = slices.Clone(rows)
	for _, ch := range channels.All() {
		if Default(ch) == nil || slices.ContainsFunc(rows, func(r Setting) bool { return r.Channel == ch && r.Country == nil }) {
			continue
		}
		rows = append(rows, Setting{Channel: ch})
	}
	slices.SortFunc(rows, func(a, b Setting) int { return sendingrulekey.Compare(a.Key(), b.Key()) })
	return rows
}

// settingOf is the setting a cap row holds.
func settingOf(r *ent.FrequencyCap) Setting {
	return Setting{Channel: r.Channel, Country: r.Country, MaxMessages: r.MaxMessages, PeriodMinutes: r.PeriodMinutes}
}

// Settings reads the caps of the scoped Workspace in the order Channel then country (the Channel's
// own row first): its rows, and the Default of each Channel it holds no own row on.
func (m *Module) Settings(ctx context.Context, s *ent.Scoped) ([]Setting, error) {
	rows, err := s.FrequencyCap().Query().
		Order(entcap.ByChannel(), entcap.ByCountry(entsql.OrderNullsFirst())).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("frequencycap: read the caps: %w", err)
	}
	out := make([]Setting, 0, len(rows))
	for _, r := range rows {
		out = append(out, settingOf(r))
	}
	return WithDefaults(out), nil
}

// ReplaceIn deletes the scoped Workspace's caps and writes caps in their place, on ts, the
// transaction of the replacement. caps are those Check answered.
func (m *Module) ReplaceIn(ctx context.Context, ts *ent.Scoped, caps []Setting) error {
	if _, err := ts.FrequencyCap().Delete().Exec(ctx); err != nil {
		return fmt.Errorf("delete the frequency caps: %w", err)
	}
	for _, c := range caps {
		err := ts.FrequencyCap().Create().SetChannel(c.Channel).SetNillableCountry(c.Country).
			SetNillableMaxMessages(c.MaxMessages).SetNillablePeriodMinutes(c.PeriodMinutes).Exec(ctx)
		if err != nil {
			return fmt.Errorf("write a frequency cap: %w", err)
		}
	}
	return nil
}

// Check checks every cap and answers them in the order the rows are read in: a Channel that is none
// (sendingrulekey.ErrChannel), a country on a Channel other than a phone's
// (sendingrulekey.ErrCountry) or outside the contract's form, two caps for one Channel and country
// (sendingrulekey.ErrRepeated), a cap with a maximum and no period or the reverse (ErrPeriod) or
// either outside its bounds.
func Check(caps []Setting) ([]Setting, error) {
	if err := validation.Items(fieldname.FrequencyCaps, len(caps), 0, frequencycapbounds.FrequencyCapsMaxItems); err != nil {
		return nil, err
	}
	out := make([]Setting, 0, len(caps))
	seen := map[sendingrulekey.Key]bool{}
	for i, c := range caps {
		at := fieldpath.Index(fieldname.FrequencyCaps, i)
		key, err := sendingrulekey.Check(at, c.Channel, c.Country, contactbounds.CountryCodePattern)
		if err != nil {
			return nil, err
		}
		if seen[key] {
			return nil, sendingrulekey.ErrRepeated.On(key.Field(at))
		}
		seen[key] = true
		if (c.MaxMessages == nil) != (c.PeriodMinutes == nil) {
			missing := fieldname.PeriodMinutes
			if c.MaxMessages == nil {
				missing = fieldname.MaxMessages
			}
			return nil, ErrPeriod.On(validation.Nested(at, missing))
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
	slices.SortFunc(out, func(a, b Setting) int { return sendingrulekey.Compare(a.Key(), b.Key()) })
	return out, nil
}
