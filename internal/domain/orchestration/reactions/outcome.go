package reactions

import (
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// NonreactiveOutcome reports whether an Enrollment result is only for history, counts and webhooks
// (ADRs 0301 and 0302): a failed Enrollment, and one exited because its Automation was deactivated,
// start no Automation and fire no Rule.
func NonreactiveOutcome(action string, properties map[string]any) bool {
	return action == systemevent.AutomationFailed ||
		(action == systemevent.AutomationExited && properties["reason"] == "deactivated")
}

// ReactiveOutcome is NonreactiveOutcome's other side as a query: it excludes the nonreactive
// Enrollment outcomes, and the Events whose reaction is suppressed, when a reaction looks up an
// occurrence in history. They remain live so webhooks still receive them.
func ReactiveOutcome() predicate.Event {
	return event.And(event.ReactionSuppressed(false), event.ActionNEQ(systemevent.AutomationFailed), event.Or(
		event.ActionNEQ(systemevent.AutomationExited),
		func(s *sql.Selector) {
			column := s.C(event.FieldProperties)
			s.Where(sql.Or(
				sql.Not(sqljson.HasKey(column, sqljson.Path("reason"))),
				sqljson.ValueNEQ(column, "deactivated", sqljson.Path("reason")),
			))
		},
	))
}

// LiveOccurrence narrows the Events an Automation reacts to among those its matchers match: human,
// live Events linked to their Contact when first recorded.
func LiveOccurrence() predicate.Event {
	return event.And(events.Live(), events.HumanOnly(), event.LinkedOnRecording(true), ReactiveOutcome())
}
