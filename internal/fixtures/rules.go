package fixtures

import (
	"database/sql"
	"fmt"
	"strings"
)

// ReadsDefaultRules are the Workspaces that hold no SMS Sending window or Frequency cap row on
// purpose, so they send under the defaults of ADR 0134 and ADR 0137. Every other Workspace of the
// fixtures is unlimited by default (unlimitedByDefault): a new fixture Workspace writes no row for it.
// To read the defaults, a Workspace is listed here by its catalog constant; to have rules of its own,
// it holds a row of its own for the Channel in sending_windows.yml or frequency_caps.yml.
var ReadsDefaultRules = []int{DomNoSendingRulesID}

// unlimitedByDefault gives every Workspace of the fixtures that holds no row of its own for the
// SMS Channel, and is not in ReadsDefaultRules, an SMS Sending window open all day every day and
// an SMS Frequency cap with no maximum: a test that sends a text is then never held by the hour it
// runs at or by a cap it did not ask for. A row of a fixture file for the whole Channel (a country's row does
// not count) takes the Workspace out of this, so the rules a test names stay its own. The ids are
// 3000000 + the Workspace id, clear of every fixture file's.
func unlimitedByDefault(sqlDB *sql.DB) error {
	skip := make([]string, len(ReadsDefaultRules))
	for i, id := range ReadsDefaultRules {
		skip[i] = fmt.Sprint(id)
	}
	// 0 keeps the list valid when it is empty.
	notIn := "0," + strings.Join(skip, ",")

	var cols, vals []string
	for _, day := range []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"} {
		cols = append(cols, day+"_opens", day+"_closes")
		vals = append(vals, "0", "1440")
	}
	// raw sql: the rows the fixture files leave out, derived from the Workspaces the same load wrote.
	windows := fmt.Sprintf(`INSERT INTO sending_windows (id, workspace_id, channel, %s, created_at, updated_at)
SELECT 3000000 + w.id, w.id, 'sms', %s, '2026-01-01 00:00:00', '2026-01-01 00:00:00'
FROM workspaces w
WHERE w.id NOT IN (%s)
AND NOT EXISTS (SELECT 1 FROM sending_windows s WHERE s.workspace_id = w.id AND s.channel = 'sms' AND s.country IS NULL)`,
		strings.Join(cols, ", "), strings.Join(vals, ", "), notIn)
	// raw sql: as above; a row with no maximum removes the cap.
	caps := fmt.Sprintf(`INSERT INTO frequency_caps (id, workspace_id, channel, created_at, updated_at)
SELECT 3000000 + w.id, w.id, 'sms', '2026-01-01 00:00:00', '2026-01-01 00:00:00'
FROM workspaces w
WHERE w.id NOT IN (%s)
AND NOT EXISTS (SELECT 1 FROM frequency_caps c WHERE c.workspace_id = w.id AND c.channel = 'sms' AND c.country IS NULL)`, notIn)
	for _, q := range []string{windows, caps} {
		if _, err := sqlDB.Exec(q); err != nil {
			return err
		}
	}
	return nil
}
