package broadcasts

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/localcalendar"
)

// onWorkspaceClock is the moment a local date and time (YYYY-MM-DDTHH:MM) names on the clock of the
// Workspace of s: in its time zone (ADR 0057), UTC while it has set none. The console names a
// Broadcast's moment so, whatever its browser's zone (ADR 0206); /api and MCP name an instant. A
// value that names no moment (a day its month does not have) is refused at scheduledAt.
func onWorkspaceClock(ctx context.Context, s *ent.Scoped, local string) (time.Time, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return time.Time{}, err
	}
	zone, err := localcalendar.Zone(nil, ws.Timezone)
	if err != nil {
		return time.Time{}, err
	}
	return localcalendar.Moment(fieldname.ScheduledAt, local, zone)
}
