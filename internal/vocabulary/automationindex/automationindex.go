// Package automationindex names the unique indexes of an Automation's rows that a write conflicts
// on, and the predicates of the partial ones (ADR 0126). ent/schema declares the indexes from these,
// an insert names a predicate in its ON CONFLICT clause, and the Automation's modules declare each
// index a fault (ADR 0106), so none of them reads the schema.
package automationindex

// The unique indexes of an Automation's Enrollments and occurrences.
const (
	// OccurrenceEnrollment is the partial unique index of a Contact's Enrollment in an Automation per
	// occurrence of its date Trigger.
	OccurrenceEnrollment = "automation_runs_occurrence"
	// ActiveEnrollment is the partial unique index of a Contact's active Enrollment in an Automation
	// per key value.
	ActiveEnrollment = "automation_runs_active_enrollment"
	// OccurrenceCursor is the unique index of an Automation's occurrence cursor.
	OccurrenceCursor = "automation_occurrence_cursors_automation"
)

// The partial unique indexes of an occurrence's skipped entries: the one that decides it
// (`active_enrollment` or `missed`), and the one record of it held by the send lock.
const (
	OccurrenceSkip       = "automation_skipped_entries_occurrence"
	OccurrenceSendLocked = "automation_skipped_entries_occurrence_send_locked"
)

// The predicates of the two partial indexes, which an insert on one names in its ON CONFLICT
// clause: Postgres infers a partial index only from a predicate that implies the index's.
const (
	OccurrenceSkipWhere       = "occurrence IS NOT NULL AND reason <> 'send_locked'"
	OccurrenceSendLockedWhere = "occurrence IS NOT NULL AND reason = 'send_locked'"
)

// Backlog is the partial index of the Enrollments that wait for a job of a Step that sends (ADR 0419),
// and BacklogWhere its predicate, which the reads of the backlog name word for word.
const (
	Backlog      = "automation_runs_backlog"
	BacklogWhere = "queue_at IS NOT NULL AND progress_state = 'active'"
)
