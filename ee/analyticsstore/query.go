package analyticsstore

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// errUnsupported is a test the store does not answer yet; the app answers the read from Postgres.
var errUnsupported = errors.New("the store does not answer this test yet")

// supported is whether the store answers t: an Event test or an Order test. A line filter it cannot
// read is refused as the test is answered.
func supported(t condition.SetTest) bool {
	return (t.Event != nil) != (t.Order != nil)
}

// answer is the sorted Contact ids that pass t over the Workspace's file. The Events are the file's;
// a test that holds for a Contact with no Event at all (at most n, or at least none) is the
// Workspace's Contacts, read from Postgres as they are now, less those that fail it.
func (s *Store) answer(ctx context.Context, ws int64, t condition.SetTest, contacts contactIDs) ([]int64, error) {
	if !supported(t) {
		return nil, errUnsupported
	}
	if t.Order != nil {
		return s.answerOrder(ctx, ws, *t.Order, contacts)
	}
	e := t.Event
	atMost := e.Operator == conditiontree.AtMost
	if !atMost && e.Times <= 0 {
		return contacts()
	}
	where := []string{"contact_id IS NOT NULL", "action = ?"}
	args := []any{e.Action}
	// A multi-channel action counts the Events of the selected channels only, as the compiler does.
	capability, _ := systemevent.ForAction(e.Action)
	if len(capability.ChannelUses) > 1 {
		marks := make([]string, len(e.Channels))
		for i, c := range e.Channels {
			marks[i] = "?"
			args = append(args, string(c))
		}
		if len(marks) == 0 {
			marks = []string{"NULL"}
		}
		where = append(where, "json_extract_string(properties, '$.channel') IN ("+strings.Join(marks, ",")+")")
	}
	if events.IsEngagement(e.Action) {
		// A machine open or click is in the log and in no count (ADR 0053).
		where = append(where, "NOT machine")
	}
	if e.InstanceActivity {
		// The Instance's natural ids are always in its own namespace.
		where = append(where, "starts_with(source_id, ?)")
		args = append(args, events.InstanceSourceIDPrefix(ws))
	}
	if e.Since != nil {
		where = append(where, "occurred_at >= ?")
		args = append(args, *e.Since)
	}
	if e.Filter != nil {
		path, err := condition.CompileSelectedEventFilter(e.Action, e.Channels, *e.Filter)
		if err != nil {
			return nil, fmt.Errorf("filter: %w", err)
		}
		holds, filterArgs := path.JSONSQL("CAST(COALESCE(properties, '{}') AS JSON)")
		where = append(where, holds)
		args = append(args, filterArgs...)
	}
	op := ">="
	if atMost {
		// Those that fail "at most n" have more than n.
		op = ">"
	}
	args = append(args, e.Times)
	ids, err := s.ids(ctx, fmt.Sprintf("SELECT contact_id FROM %s.events WHERE %s GROUP BY contact_id HAVING count(*) %s ? ORDER BY contact_id",
		alias(ws), strings.Join(where, " AND "), op), args...)
	if err != nil || !atMost {
		return ids, err
	}
	return allWithout(contacts, ids)
}

func (s *Store) ids(ctx context.Context, query string, args ...any) ([]int64, error) {
	rows, err := s.files.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("answer from the file: %w", err)
	}
	defer func() { _ = rows.Close() }()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// contactIDs is the Workspace's Contact ids, ascending, read at the first call for all the tests of a
// request.
type contactIDs func() ([]int64, error)

// contacts reads the Workspace's Contact ids from Postgres, ascending.
func (s *Store) contacts(ctx context.Context, ws int64) ([]int64, error) {
	ids, err := s.unscoped.Contact.Query().Where(contact.WorkspaceID(ws)).Order(ent.Asc(contact.FieldID)).IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the Contacts of Workspace %d: %w", ws, err)
	}
	return ids, nil
}

// allWithout is the Workspace's Contact ids, ascending, less drop.
func allWithout(contacts contactIDs, drop []int64) ([]int64, error) {
	all, err := contacts()
	if err != nil {
		return nil, err
	}
	return without(all, drop), nil
}

// without is the ascending ids of all that are not in drop, which is ascending too.
func without(all, drop []int64) []int64 {
	out := make([]int64, 0, len(all))
	for _, id := range all {
		if _, found := slices.BinarySearch(drop, id); !found {
			out = append(out, id)
		}
	}
	return out
}
