package automations

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/entry"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationindex"
)

// The entry checks (ADR 0127): before an Enrollment is made, under the Contact's lock it already
// holds, the entry is judged against the Contact's other Enrollments in the Automation, and a
// refused entry is recorded as a skipped entry with the reason of the first check that refused it.
// The rule, its order and what each check looks at are the stateless package entry's (ADR 0312),
// which the path preview judges by too; a Trigger filter miss is no entry at all and is
// enrollOnTrigger's admission (matchesEvent), before the rule is asked. This file reads the
// Contact's Enrollments, hands the rule their values and records a skipped entry.
//
// The "other" Enrollments leave out the one the entry's own Event or Firing made: an Event handled
// again finds the Enrollment it began, which is no reason to skip it, and the insert's ON CONFLICT
// makes nothing (one Enrollment per Automation and Event, or Firing). An Enrollment made already
// ended, by an exit or goal Event recorded before it, counts like any other, for the checks and for
// the ordinal.

// entryVerdict is what the entry checks made of an entry: the reason of the first that refused it, when
// skipped, and the ordinal the Enrollment it makes takes otherwise.
type entryVerdict struct {
	reason  automationstep.SkipReason
	skipped bool
	ordinal int
}

// judgeEntry runs the entry checks on the Contact's entry, for the origin o, into the Automation
// whose live version v the Enrollment would begin on, o's key value read for v's Enrollment key. An
// entry whose Event or Firing made an Enrollment already is handled again: no check judges it, and
// the insert makes nothing, so a redelivery records no skip whatever came after its Enrollment. The
// ordinal counts every Enrollment of the Contact in the Automation, whatever its key value.
func judgeEntry(ctx context.Context, s *ent.Scoped, v *ent.AutomationVersion, contactID int64, o origin) (entryVerdict, error) {
	runs, err := s.AutomationRun().Query().
		Where(automationrun.AutomationID(v.AutomationID), automationrun.ContactID(contactID)).
		// What the checks, the ordinal and cause.made read: not the kept Event or the chain, which a
		// Contact's every Enrollment in the Automation would bring along.
		Select(
			automationrun.FieldOrdinal, automationrun.FieldProgressState, automationrun.FieldBeganAt, automationrun.FieldEndedAt,
			automationrun.FieldKeyValue, automationrun.FieldTriggerSourceID, automationrun.FieldFiringID, automationrun.FieldOccurrence,
			automationrun.FieldEnrollingRunID, automationrun.FieldEnrollingStepID,
		).
		All(ctx)
	if err != nil {
		return entryVerdict{}, err
	}
	all := lo.Reject(runs, func(run *ent.AutomationRun, _ int) bool { return o.Cause.made(run) })
	next := entryVerdict{ordinal: 1}
	if len(runs) > 0 {
		next.ordinal = lo.MaxBy(runs, func(a, b *ent.AutomationRun) bool { return a.Ordinal > b.Ordinal }).Ordinal + 1
	}
	if len(all) < len(runs) {
		// The entry's Event or Firing made an Enrollment already: handled again, it is no new
		// entry to judge, and the insert makes nothing.
		return next, nil
	}
	attempt := entry.Attempt{At: o.OccurredAt, KeyValue: o.KeyValue, Chain: o.Chain}
	if reason := attempt.SkipReason(entryVersion(v), entryRuns(all)); reason != "" {
		return entryVerdict{reason: reason, skipped: true}, nil
	}
	return next, nil
}

// entryVersion is what the entry rule reads of the live version v.
func entryVersion(v *ent.AutomationVersion) entry.Version {
	return entry.Version{
		AutomationID: v.AutomationID,
		Policy:       v.EntryPolicy,
		Cooldown:     time.Duration(v.CooldownSeconds) * time.Second,
		Keyed:        v.EnrollmentKey != nil,
		DateTrigger:  v.TriggerDate != nil,
	}
}

// entryRuns is what the entry rule reads of the Enrollments runs.
func entryRuns(runs []*ent.AutomationRun) []entry.Run {
	return lo.Map(runs, func(run *ent.AutomationRun, _ int) entry.Run {
		return entry.Run{Progress: run.ProgressState, BeganAt: run.BeganAt, EndedAt: run.EndedAt, KeyValue: run.KeyValue}
	})
}

// recordSkip records the Contact's entry into the Automation of the origin o as skipped for the
// reason, once per Automation and Event (or Firing): an entry handled again records nothing new. A
// Firing the cause names belongs to the Contact (ADR 0250: the skipped entry's Contact and Firing are
// two references no key compares, so this write does), and an entry on another Contact's Firing is
// refused with errFiringOfAnotherContact. An Event or an occurrence names no Firing.
func recordSkip(ctx context.Context, s *ent.Scoped, automationID, contactID int64, o origin, reason automationstep.SkipReason) error {
	if f, ok := o.Cause.(byFiring); ok {
		firing, err := s.RuleFiring().Get(ctx, f.firingID)
		if err != nil {
			return err
		}
		if firing.ContactID != contactID {
			return errFiringOfAnotherContact
		}
	}
	create := s.AutomationSkippedEntry().Create().
		SetAutomationID(automationID).
		SetNillableTriggerVersionID(o.TriggerVersionID).
		SetContactID(contactID).
		SetReason(reason).
		SetOccurredAt(o.OccurredAt)
	err := o.Cause.insertSkip(ctx, create, reason)
	_, err = db.Inserted(err)
	return err
}

// The unique constraints of the entry identities (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("automation_runs_workspace_automation_trigger_source",
		"an Enrollment on an Event is written with ON CONFLICT DO NOTHING on this index: an Event handled again makes nothing"),
	db.Fault("automation_runs_workspace_automation_firing",
		"an Enrollment on a Firing is written with ON CONFLICT DO NOTHING on this index: a Firing run again makes nothing"),
	db.Fault("automation_skipped_entries_workspace_automation_source",
		"a skipped entry of an Event is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault("automation_skipped_entries_workspace_automation_firing",
		"a skipped entry of a Firing is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault("automation_runs_workspace_automation_enrolling_step",
		"an Enrollment an Enroll step makes is written with ON CONFLICT DO NOTHING on this index: a Step job delivered again makes nothing"),
	db.Fault("automation_skipped_entries_workspace_automation_enrolling_step",
		"a skipped entry of an Enroll step is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault(automationindex.OccurrenceEnrollment,
		"an Enrollment on an occurrence of a date Trigger is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault(automationindex.OccurrenceSkip,
		"a skipped entry deciding an occurrence is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault(automationindex.OccurrenceSendLocked,
		"a skipped entry of a send-locked occurrence is written with ON CONFLICT DO NOTHING on this index"),
)

// SkippedEntriesFilter names the Automation whose skipped entries are listed and, optionally, the
// one Contact they are of (0 for all).
type SkippedEntriesFilter struct {
	AutomationID int64
	ContactID    int64
}

// SkippedEntries returns one page of an Automation's skipped entries, newest first, optionally only
// those of one Contact. ErrNotFound when the Workspace has no such Automation.
func (m *Module) SkippedEntries(ctx context.Context, s *ent.Scoped, p pagination.Params, f SkippedEntriesFilter) (pagination.Page[*ent.AutomationSkippedEntry], error) {
	q, err := m.skippedEntriesQuery(ctx, s, f)
	if err != nil {
		return pagination.Page[*ent.AutomationSkippedEntry]{}, err
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(automationskippedentry.FieldOccurredAt), ent.Desc(automationskippedentry.FieldID)))
}

// SkippedEntriesPage is SkippedEntries read by cursor (ADR 0222): one page of an Automation's
// skipped entries, newest first by the instant each was recorded, with the id as the tiebreaker. A
// cursor no page handed out is pagination.ErrBadCursor.
func (m *Module) SkippedEntriesPage(ctx context.Context, s *ent.Scoped, p pagination.NewestParams, f SkippedEntriesFilter) (pagination.NewestPage[*ent.AutomationSkippedEntry], error) {
	q, err := m.skippedEntriesQuery(ctx, s, f)
	if err != nil {
		return pagination.NewestPage[*ent.AutomationSkippedEntry]{}, err
	}
	return pagination.ReadNewest(ctx, q, p, func(r *ent.AutomationSkippedEntry) pagination.Newest {
		return pagination.NewestOf(r.CreatedAt, r.ID)
	})
}

// skippedEntriesQuery is the skipped entries f lets through. ErrNotFound when the Workspace has no
// such Automation.
func (m *Module) skippedEntriesQuery(ctx context.Context, s *ent.Scoped, f SkippedEntriesFilter) (*ent.AutomationSkippedEntryQuery, error) {
	_, err := s.Automation().Get(ctx, f.AutomationID)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	q := s.AutomationSkippedEntry().Query().Where(automationskippedentry.AutomationID(f.AutomationID))
	if f.ContactID != 0 {
		q = q.Where(automationskippedentry.ContactID(f.ContactID))
	}
	return q, nil
}
