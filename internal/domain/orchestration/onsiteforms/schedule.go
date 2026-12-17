package onsiteforms

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/localcalendar"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

func formScheduleZone(ctx context.Context, s *ent.Scoped) (*time.Location, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	return localcalendar.Zone(nil, ws.Timezone)
}

func formScheduleTimes(schedule onsiteformdef.Schedule, zone *time.Location) (start, end time.Time, err error) {
	const field = fieldname.Definition + "." + fieldname.Schedule
	start, err = validation.ParseISOMoment(field, schedule.StartsAt, zone)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err = validation.ParseISOMoment(field, schedule.EndsAt, zone)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if !start.Before(end) {
		return time.Time{}, time.Time{}, validation.RefuseField(field, "onsiteforms: schedule ends before it starts", i18n.ErrorsOnsiteFormScheduleInvalid)
	}
	return start, end, nil
}
