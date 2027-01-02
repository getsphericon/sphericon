// Package seriescheck is which definition of a Broadcast series is refused as it is written (ADR 0135,
// ADR 0312): a schedule that never comes, an address that is no feed's, an issue of no item. A refusal
// names its field as the definition holds it.
package seriescheck

import (
	"errors"
	"net/url"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/seriescheckbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

var (
	errFeedURL  = validation.RefuseField(fieldname.FeedURL, "seriescheck: the feed is no https address", i18n.ErrorsBroadcastSeriesFeedUrlInvalid)
	errWeekdays = validation.RefuseField(validation.Nested(fieldname.Schedule, fieldname.Weekdays), "seriescheck: no weekday, or one twice", i18n.ErrorsBroadcastSeriesWeekdays)
)

// Schedule refuses a schedule that never comes, and is the schedule without what its recurrence does not
// read.
func Schedule(in seriesdef.Schedule) (seriesdef.Schedule, error) {
	if _, err := validation.ParseTimeOfDay(in.LocalTime, nil); err != nil {
		if refused, ok := errors.AsType[*validation.RefusalError](err); ok {
			return seriesdef.Schedule{}, refused.On(validation.Nested(fieldname.Schedule, refused.Field()))
		}
		return seriesdef.Schedule{}, err
	}
	switch in.Recurrence {
	case seriesdef.Weekly:
		if _, err := localcalendar.NewTimeOfDay(in.LocalTime, in.Weekdays); err != nil || len(in.Weekdays) == 0 {
			return seriesdef.Schedule{}, errWeekdays
		}
		in.DayOfMonth = 0
	case seriesdef.Monthly:
		at := validation.Nested(fieldname.Schedule, fieldname.DayOfMonth)
		if err := validation.Range(at, in.DayOfMonth, seriescheckbounds.DayOfMonthMin, seriescheckbounds.DayOfMonthMax); err != nil {
			return seriesdef.Schedule{}, err
		}
		in.Weekdays = nil
	}
	return in, nil
}

// FeedURL refuses an address that is not an absolute https one, or that holds a password; a blank one is
// none yet.
func FeedURL(raw *string) (*string, error) {
	address := strings.TrimSpace(lo.FromPtr(raw))
	if address == "" {
		return nil, nil
	}
	if err := validation.MaxLength(fieldname.FeedURL, address, seriescheckbounds.FeedURLMaxLength); err != nil {
		return nil, err
	}
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return nil, errFeedURL
	}
	return &address, nil
}

// MaxItems refuses a limit of items that no issue may have.
func MaxItems(n int) error {
	return validation.Range(fieldname.MaxItems, n, seriescheckbounds.IssueItemsMin, seriescheckbounds.IssueItemsMax)
}
