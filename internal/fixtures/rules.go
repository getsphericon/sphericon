package fixtures

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/ent/sendingwindow"
)

// ReadsDefaultRules are the Workspaces that hold no SMS Sending window or Frequency cap row on
// purpose, so they send under the defaults of ADR 0134 and ADR 0137. Every other Workspace of the
// fixtures is unlimited by default (unlimitedByDefault): a new fixture Workspace writes no row for it.
// To read the defaults, a Workspace is listed here by its catalog constant; to have rules of its own,
// it holds a row of its own for the Channel in sending_windows.yml or frequency_caps.yml.
var ReadsDefaultRules = []int{DomNoSendingRulesID}

// unlimitedByDefault gives every Workspace of the fixtures that holds no row of its own for the
// SMS Channel, and is not in ReadsDefaultRules, an SMS and a WhatsApp Sending window open all day every day and
// an SMS Frequency cap with no maximum: a test that sends a text is then never held by the hour it
// runs at or by a cap it did not ask for. A row of a fixture file for the whole Channel (a country's row does
// not count) takes the Workspace out of this, so the rules a test names stay its own. A window's
// id is 10000000000 + twice the Workspace id, and one more for WhatsApp: no two Workspaces share one, whatever
// their ids. A cap's is 3000000 + the Workspace id. Both are clear of every fixture file's.
func unlimitedByDefault(ctx context.Context, sqlDB *sql.DB) error {
	skip := make([]string, len(ReadsDefaultRules))
	for i, id := range ReadsDefaultRules {
		skip[i] = strconv.Itoa(id)
	}
	// 0 keeps the list valid when it is empty.
	notIn := "0," + strings.Join(skip, ",")

	cols := []string{
		sendingwindow.FieldMondayOpens, sendingwindow.FieldMondayCloses,
		sendingwindow.FieldTuesdayOpens, sendingwindow.FieldTuesdayCloses,
		sendingwindow.FieldWednesdayOpens, sendingwindow.FieldWednesdayCloses,
		sendingwindow.FieldThursdayOpens, sendingwindow.FieldThursdayCloses,
		sendingwindow.FieldFridayOpens, sendingwindow.FieldFridayCloses,
		sendingwindow.FieldSaturdayOpens, sendingwindow.FieldSaturdayCloses,
		sendingwindow.FieldSundayOpens, sendingwindow.FieldSundayCloses,
	}
	// Each day opens at minute 0 and closes at 1440, its end.
	vals := make([]string, 0, len(cols))
	for range len(cols) / 2 {
		vals = append(vals, "0", "1440")
	}
	// raw sql: the rows the fixture files leave out, derived from the Workspaces the same load wrote.
	windows := fmt.Sprintf(`INSERT INTO sending_windows (id, workspace_id, channel, %s, created_at, updated_at)
SELECT 10000000000 + 2 * w.id AS id, w.id AS workspace_id, 'sms', %s, '2026-01-01 00:00:00', '2026-01-01 00:00:00'
FROM workspaces w
WHERE w.id NOT IN (%s)
AND NOT EXISTS (SELECT 1 FROM sending_windows s WHERE s.workspace_id = w.id AND s.channel = 'sms' AND s.country IS NULL)`,
		strings.Join(cols, ", "), strings.Join(vals, ", "), notIn)
	// raw sql: WhatsApp's window open all day too, as SMS's.
	whatsAppWindows := fmt.Sprintf(`INSERT INTO sending_windows (id, workspace_id, channel, %s, created_at, updated_at)
SELECT 10000000001 + 2 * w.id AS id, w.id AS workspace_id, 'whatsapp', %s, '2026-01-01 00:00:00', '2026-01-01 00:00:00'
FROM workspaces w
WHERE w.id NOT IN (%s)
AND NOT EXISTS (SELECT 1 FROM sending_windows s WHERE s.workspace_id = w.id AND s.channel = 'whatsapp' AND s.country IS NULL)`,
		strings.Join(cols, ", "), strings.Join(vals, ", "), notIn)
	// raw sql: as above; a row with no maximum removes the cap.
	caps := fmt.Sprintf(`INSERT INTO frequency_caps (id, workspace_id, channel, created_at, updated_at)
SELECT 3000000 + w.id AS id, w.id AS workspace_id, 'sms', '2026-01-01 00:00:00', '2026-01-01 00:00:00'
FROM workspaces w
WHERE w.id NOT IN (%s)
AND NOT EXISTS (SELECT 1 FROM frequency_caps c WHERE c.workspace_id = w.id AND c.channel = 'sms' AND c.country IS NULL)`, notIn)
	for _, q := range []string{windows, whatsAppWindows, caps} {
		// raw sql: the INSERT ... SELECT statements above, which ent has no builder for.
		if _, err := sqlDB.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
