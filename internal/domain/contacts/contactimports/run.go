package contactimports

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactimport"
	"github.com/getsphericon/sphericon/ent/contactimportchunk"
	"github.com/getsphericon/sphericon/ent/contactimportreportrow"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
)

// ReportKept is how long the refused rows' report is kept after its run ends when no one
// downloads it (ADR 0138).
const ReportKept = 7 * 24 * time.Hour

// RunAttempts is how many times an import's job is tried before the import fails: each attempt
// resumes from the checkpoint the one before it kept.
const RunAttempts = 5

// Refusals of a run.
var (
	// ErrAlreadyRunning means another import of the Workspace is running: one runs at a time.
	ErrAlreadyRunning = validation.Conflict("contactimports: another import of the workspace is running", i18n.ErrorsContactImportRunning)
	// ErrNotRunning means a cancel of an import that is not running, or that was asked to stop
	// already.
	ErrNotRunning = validation.Conflict("contactimports: the import is not running", i18n.ErrorsContactImportNotRunning)
	// ErrNoMapping means a run of an import whose mapping was never saved.
	ErrNoMapping = validation.Conflict("contactimports: save the mapping before the run", i18n.ErrorsContactImportNoMapping)
	// ErrStarted means a mapping or a run of an import that runs or ran: an import runs once,
	// with the mapping it started with.
	ErrStarted = validation.Conflict("contactimports: the import has started", i18n.ErrorsContactImportStarted)
)

// RunRecoveries is how many times a run whose job is gone is queued again (Recover) before it
// fails.
const RunRecoveries = 3

// RunArgs is the job of an import's run.
type RunArgs struct {
	jobkind.Workspace

	ImportID int64 `json:"import_id"`
}

func (RunArgs) Kind() string { return "run_contact_import" }

// InsertOpts tries an import's job RunAttempts times: a try that fails is resumed from the
// import's checkpoint by the next, and the last one's failure fails the import. An import has one
// job that has not ended at a time: a second is not inserted beside it (jobkind.QueuedOnce).
func (RunArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: RunAttempts, UniqueOpts: jobkind.QueuedOnce()}
}

// Run runs the ready import id as the Member by, whom the import names from then on whoever uploaded
// its file: it is `running`, its start stamped and the
// Workspace's newest Contact kept as its checkpoint's floor, the Custom fields its mapping creates
// created (which needs custom_fields:manage of their Role, and keys the Workspace has not taken since the
// mapping was saved), and its job queued, in one transaction that reads the import under its row's
// lock: a mapping saved meanwhile is either the one the run uses whole or refused (ErrStarted), and
// the job reads the mapping this transaction read. An import with no mapping saved is
// ErrNoMapping, one running or ended ErrStarted; another import of the Workspace running is
// ErrAlreadyRunning; one whose mapping records a Suppression needs their Role to hold
// suppressions:manage (ADR 0138). The saved mapping must still pass the checks of a complete
// mapping (ADR 0288).
func (m *Module) Run(ctx context.Context, s *scoped.Scoped, id int64, by *ent.Membership) (View, error) {
	floor, err := m.contacts.Newest(ctx, s)
	if err != nil {
		return View{}, err
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		imp, err := locked(ctx, ts, id)
		if err != nil {
			return err
		}
		if err := mayRecord(imp.Mapping, by.Role); err != nil {
			return err
		}
		if imp.ProgressState == csvimport.ProgressStateReady {
			if _, err := m.checkedMapping(ctx, ts, imp, imp.Mapping); err != nil {
				return err
			}
		}
		err = constraints.Write(ctx, ts, func() error {
			return m.machine(ts, imp.ID, func(u *scoped.ContactImportScopedUpdate) {
				u.SetStartedAt(m.now()).SetCheckpointContactFloor(floor).
					SetMembershipID(by.ID).SetMemberName(by.Edges.User.Name)
			}).FireCtx(ctx, triggerRun)
		})
		if err != nil {
			return err
		}
		if err := m.createNewCustomFields(ctx, ts, by.Role, imp.Mapping); err != nil {
			return err
		}
		return m.bus.EnqueueIn(ctx, ts, RunArgs{WorkspaceID: ts.WorkspaceID(), ImportID: imp.ID}, nil)
	})
	if err != nil {
		return View{}, err
	}
	return m.Get(ctx, s, id)
}

// Recover queues again the run of the running import id whose job is gone (a process killed on
// the job's last try, which river gives up on without its worker): the run resumes from its
// checkpoint. A run whose job still waits or works is left to it: RunArgs is unique while its job
// has not ended, so none is queued beside it. After RunRecoveries the run fails instead, keeping
// what it wrote and its report, so it no longer holds the Workspace's one run. An import no
// longer running is left as it is.
func (m *Module) Recover(ctx context.Context, s *scoped.Scoped, id int64) error {
	imp, err := load(ctx, s, id)
	if err != nil || imp.ProgressState != csvimport.ProgressStateRunning {
		return err
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		queued, err := m.bus.EnqueueNewIn(ctx, ts, RunArgs{WorkspaceID: ts.WorkspaceID(), ImportID: id}, nil)
		if err != nil || !queued {
			return err
		}
		if imp.Recoveries >= RunRecoveries {
			return errRecoveriesSpent
		}
		n, err := ts.ContactImport().Update().
			Where(contactimport.ID(id), contactimport.ProgressStateEQ(csvimport.ProgressStateRunning), contactimport.Recoveries(imp.Recoveries)).
			AddRecoveries(1).
			Save(ctx)
		if err == nil && n == 0 {
			return errRecoveredElsewhere
		}
		return err
	})
	if errors.Is(err, errRecoveriesSpent) {
		return m.fail(ctx, s, id)
	}
	if errors.Is(err, errRecoveredElsewhere) {
		return nil
	}
	return err
}

// Rollbacks of Recover's transaction, which take back the job it queued: the run's recoveries are
// spent, or another check recovered it first.
var (
	errRecoveriesSpent    = errors.New("contactimports: the run's recoveries are spent")
	errRecoveredElsewhere = errors.New("contactimports: the run was recovered by another check")
)

// Cancel asks the running import id to stop: its job stops after the batch it is writing, and the
// import ends `cancelled`, keeping what it wrote and its report. An import not running, or asked
// to stop already, is ErrNotRunning.
func (m *Module) Cancel(ctx context.Context, s *scoped.Scoped, id int64) (View, error) {
	imp, err := load(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	err = lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.ContactImport().Update().
			Where(contactimport.ID(imp.ID), contactimport.ProgressStateEQ(csvimport.ProgressStateRunning), contactimport.CancelRequestedAtIsNil()).
			SetCancelRequestedAt(m.now()).
			Save(ctx)
		return n == 1, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return View{}, ErrNotRunning
	}
	if err != nil {
		return View{}, err
	}
	return m.Get(ctx, s, id)
}

// WorkInput is one try of an import's job: the import, the job's attempt (the failure of its last
// fails the import) and when the try yields (zero: never), so that no try outlives its job's
// timeout.
type WorkInput struct {
	ImportID int64
	Attempt  jobrun.Attempt
	Until    time.Time
}

// Work is a try of the run of the import, its job: it reads the file from its checkpoint, a row
// at a time, into Contact intake rows (reading.row) and writes them in batches of the intake's
// size through the intake's entry for an import (contacts.Intake.Import), acting as the Member who
// runs it, under the job's history mark (events.Import, ADR 0138). Before each batch it reads the
// import again: a Member asked it to stop, or its Member left the Workspace or lost
// contacts:import, and it ends `cancelled`. After each batch it keeps the rows it did not write
// whole, or wrote with a warning of its keys or of a typo, as its report, and its checkpoint and counts; past in.Until it pauses. At the end it is
// `done`. An ending deletes the file and, while its Member is in the Workspace, records the one
// contact.import Audit entry, in one transaction. An import not running (a job queued twice) is
// left as it is. A row the intake refuses is reported; any other error of a row ends the try with
// it, and on the last try, or at once for a refusal, which no try passes, the import ends `failed`
// with what it wrote kept; a try interrupted (jobrun.Interrupted) is no failure, and the next run
// of its job resumes it. A try that paused yields: its job runs again at once, spending no attempt.
func (m *Module) Work(ctx context.Context, s *scoped.Scoped, in WorkInput) jobrun.Outcome {
	paused, err := m.work(ctx, s, in)
	if interrupted, cause := jobrun.Interrupted(ctx, err); interrupted {
		return jobrun.Outcome{Err: cause}
	}
	if err == nil {
		return jobrun.Outcome{Yield: paused}
	}
	// A refusal is not tried again (the job runner ends a refused job), so it is as final as the
	// last try's failure.
	if !in.Attempt.Final(err) {
		return jobrun.Outcome{Err: err}
	}
	// A try that ran out of time fails the import as any other error does. A shutdown that lands
	// while it fails interrupts the job all the same, and the next run finds the import ended.
	_, err = jobrun.Interrupted(ctx, errors.Join(err, m.fail(context.WithoutCancel(ctx), s, in.ImportID)))
	return jobrun.Outcome{Err: err}
}

// work is Work's try, without the failure of the last. paused: the try reached its Until with rows
// left; the next try resumes from the checkpoint.
func (m *Module) work(ctx context.Context, s *scoped.Scoped, in WorkInput) (paused bool, err error) {
	imp, err := load(ctx, s, in.ImportID)
	if err != nil || imp.ProgressState != csvimport.ProgressStateRunning {
		return false, err
	}
	rd, err := m.readingOf(ctx, s, imp.Header, imp.Mapping)
	if err != nil {
		return false, err
	}
	cause := events.Import(imp.ID)
	if imp.AsNewSignUps {
		cause = events.ImportAsNew(imp.ID)
	}
	var pending []record
	// flush writes the pending records as a batch, unless the import is to stop first.
	flush := func() (bool, error) {
		run, stop, err := m.gate(ctx, s, imp.ID)
		if err != nil || stop {
			return stop, err
		}
		run.rd, run.cause = rd, cause
		return false, run.write(ctx, pending)
	}
	for rec, err := range recordsFrom(ctx, s, imp, imp.CheckpointRow, imp.CheckpointOffset) {
		if err != nil {
			return false, fmt.Errorf("read the file of import %d: %w", imp.ID, err)
		}
		pending = append(pending, rec)
		if len(pending) < contactbounds.BatchMaxItems {
			continue
		}
		if stop, err := flush(); err != nil || stop {
			return false, err
		}
		pending = pending[:0]
		if !in.Until.IsZero() && !m.now().Before(in.Until) {
			return true, nil
		}
	}
	if len(pending) > 0 {
		if stop, err := flush(); err != nil || stop {
			return false, err
		}
	}
	run, stop, err := m.gate(ctx, s, imp.ID)
	if err != nil || stop {
		return false, err
	}
	return false, m.end(ctx, s, run.imp, triggerFinish, run.member)
}

// gate reads the running import id again before a batch: the batch's run, as its Member, from the
// import's checkpoint. When the import is to stop instead (it is not running, a Member asked it to
// stop, its Member left the Workspace, was Deactivated or lost contacts:import) it is ended `cancelled` and stop
// is true.
func (m *Module) gate(ctx context.Context, s *scoped.Scoped, id int64) (batchRun, bool, error) {
	imp, err := load(ctx, s, id)
	if err != nil || imp.ProgressState != csvimport.ProgressStateRunning {
		return batchRun{}, true, err
	}
	ms, member, err := m.membership(ctx, s, imp)
	if err != nil {
		return batchRun{}, true, err
	}
	if ms == nil || imp.CancelRequestedAt != nil || !memberships.Allows(ms.Role, memberships.PermContactsImport) {
		return batchRun{}, true, m.end(ctx, s, imp, triggerCancel, member)
	}
	return batchRun{m: m, s: s, member: member, imp: imp}, false, nil
}

// fail ends the import id `failed` after its job's last try, as its Member while the Member is in
// the Workspace; an import no longer running is left as it is.
func (m *Module) fail(ctx context.Context, s *scoped.Scoped, id int64) error {
	imp, err := load(ctx, s, id)
	if err != nil || imp.ProgressState != csvimport.ProgressStateRunning {
		return err
	}
	_, member, err := m.membership(ctx, s, imp)
	if err != nil {
		return err
	}
	return m.end(ctx, s, imp, triggerFail, member)
}

// membership is the Membership of the Member who runs imp, with its User, and the Member's scope;
// both nil once the Member left the Workspace or was Deactivated (ADR 0318): a Deactivated member
// acts on nothing.
func (m *Module) membership(ctx context.Context, s *scoped.Scoped, imp *ent.ContactImport) (*ent.Membership, *scoped.Scoped, error) {
	if imp.MembershipID == nil {
		return nil, nil, nil
	}
	ms, err := s.Membership().Query().Where(membership.ID(*imp.MembershipID), access.Active()).WithUser().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return ms, m.members.ScopeOf(ms), nil
}

// end moves the running imp by t, stamping its end and its report's expiry, and deletes its
// file, in one transaction, and records its one contact.import Audit entry: as its Member while
// they are in the Workspace (member), else as the system; with the Member who ran it, how it
// ended, what it wrote, its mapping and its choices.
func (m *Module) end(ctx context.Context, s *scoped.Scoped, imp *ent.ContactImport, t trigger, member *scoped.Scoped) error {
	now := m.now()
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		err := m.machine(ts, imp.ID, func(u *scoped.ContactImportScopedUpdate) {
			u.SetEndedAt(now).SetReportExpiresAt(now.Add(ReportKept))
		}).FireCtx(ctx, t)
		if err != nil {
			return err
		}
		if _, err := ts.ContactImportChunk().Delete().Where(contactimportchunk.ContactImportID(imp.ID)).Exec(ctx); err != nil {
			return err
		}
		done, err := ts.ContactImport().Get(ctx, imp.ID)
		if err != nil {
			return err
		}
		// A Member who left no longer acts: the system ends the run, and the entry names them.
		actor := events.Actor{Kind: events.ActorSystem}
		if member != nil {
			actor = member.Actor()
		}
		diff := map[string]any{
			auditMember:                      done.MemberName,
			contactimport.FieldProgressState: done.ProgressState,
			contactimport.FieldCreated:       done.Created,
			contactimport.FieldUpdated:       done.Updated,
			contactimport.FieldRefused:       done.Refused,
			contactimport.FieldDropped:       done.Dropped,
			contactimport.FieldOptedOut:      done.OptedOut,
			contactimport.FieldSuppressed:    done.Suppressed,
			contactimport.FieldMapping:       mappingSummary(done.Header, done.Mapping),
			contactimport.FieldOnlyAddNew:    done.OnlyAddNew,
			contactimport.FieldAsNewSignUps:  done.AsNewSignUps,
		}
		if answer := done.Mapping.EmailVerified; answer != nil {
			diff[auditEmailVerified] = answer.Verified
			diff[auditEmailVerifiedAnsweredBy] = answer.By
		}
		return m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
			WorkspaceID: ts.WorkspaceID(),
			Actor:       actor,
			Action:      auditaction.ContactImport,
			TargetType:  contact.Label,
			Diff:        diff,
		})
	})
}

// auditMember is the key of the contact.import Audit entry's diff that names the Member who ran
// the import, as they were named at upload.
const auditMember = "member"

// The keys of the diff that keep the answer for the file and who gave it (ADR 0428).
const (
	auditEmailVerified           = "emailVerified"
	auditEmailVerifiedAnsweredBy = "emailVerifiedAnsweredBy"
)

// mappingSummary is what each column of a file wrote, for the Audit entry: "<header>: <target>",
// an ignored column left out.
func mappingSummary(header []string, mapping csvimport.Mapping) []string {
	return lo.FilterMap(mapping.Columns, func(c csvimport.Column, at int) (string, bool) {
		target := ""
		switch c.Kind {
		case csvimport.KindKey, csvimport.KindCustomField:
			target = string(c.Kind) + " " + c.Key
		case csvimport.KindAttribute:
			target = string(c.Kind) + " " + c.Attribute
		case csvimport.KindNewCustomField:
			target = string(c.Kind) + " " + c.Key + " (" + c.FieldType + ")"
		case csvimport.KindTags:
			target = string(c.Kind)
		case csvimport.KindRefusal, csvimport.KindConsent, csvimport.KindEngagementTracking:
			target = string(c.Kind) + " " + string(lo.FromPtr(c.Fact).Channel)
		case csvimport.KindTime:
			target = string(c.Kind) + " of " + lo.NthOrEmpty(header, lo.FromPtr(lo.FromPtr(c.Fact).Of))
		case csvimport.KindEmailVerified:
			target = string(c.Kind)
		case csvimport.KindIgnore, csvimport.KindUndecided:
			return "", false
		}
		return lo.NthOrEmpty(header, at) + ": " + target, true
	})
}

// batchRun writes the batches of one run.
type batchRun struct {
	m      *Module
	s      *scoped.Scoped
	member *scoped.Scoped
	rd     reading
	imp    *ent.ContactImport
	cause  events.Cause
}

// tally is what a batch wrote. newest is the newest Contact it wrote, the next batch's floor.
type tally struct {
	created, updated, refused, dropped int
	optedOut, suppressed               int
	report                             []*scoped.ContactImportReportRowScopedCreate
	newest                             int64
	seen                               map[int64]bool
}

// write writes the records of one batch: a row refused before the intake is reported, the others
// go through the intake, each refusal it gives reported and each row written without some of its
// values reported with them. Then, in one transaction, the report's rows (a row already reported
// by a batch run again stays as it was), the checkpoint after the last record and the counts.
func (b batchRun) write(ctx context.Context, recs []record) error {
	var (
		t       = tally{newest: b.imp.CheckpointContactFloor, seen: map[int64]bool{}}
		rows    []contacts.IntakeInput
		written []readRecord
	)
	for _, rec := range recs {
		rr := b.rd.row(rec.cells)
		if rr.refusal != nil {
			t.refused++
			t.report = append(t.report, b.reportRow(rec, append([]csvimport.Issue{*rr.refusal}, rr.dropped...)))
			continue
		}
		rows = append(rows, rr.in)
		written = append(written, readRecord{rec: rec, read: rr})
	}
	if len(rows) > 0 {
		out, err := b.m.contacts.Import(ctx, b.member, contacts.ImportInput{Rows: rows, Cause: b.cause, OnlyAddNew: b.imp.OnlyAddNew})
		if err != nil {
			return err
		}
		users, err := b.telegramUsers(ctx, written, out.Items)
		if err != nil {
			return err
		}
		for i, item := range out.Items {
			notRecorded, err := b.refuse(ctx, &t, written[i], item, users)
			if err != nil {
				return err
			}
			written[i].read.dropped = append(written[i].read.dropped, notRecorded...)
			if err := t.add(b, written[i], item); err != nil {
				return err
			}
		}
	}
	last := recs[len(recs)-1]
	return b.m.bus.WithinScopedTx(ctx, b.s, func(ts *scoped.Scoped) error {
		if len(t.report) > 0 {
			err := ts.ContactImportReportRow().CreateBulk(t.report...).
				OnConflictColumns(contactimportreportrow.FieldWorkspaceID, contactimportreportrow.FieldContactImportID, contactimportreportrow.FieldRow).
				DoNothing().
				Exec(ctx)
			if err != nil {
				return err
			}
		}
		return ts.ContactImport().Update().
			Where(contactimport.ID(b.imp.ID), contactimport.ProgressStateEQ(csvimport.ProgressStateRunning)).
			SetCheckpointRow(last.row).
			SetCheckpointOffset(last.next).
			SetCheckpointContactFloor(t.newest).
			AddProcessed(len(recs)).
			AddCreated(t.created).
			AddUpdated(t.updated).
			AddRefused(t.refused).
			AddDropped(t.dropped).
			AddOptedOut(t.optedOut).
			AddSuppressed(t.suppressed).
			Exec(ctx)
	})
}

// readRecord is a record and the row read from it.
type readRecord struct {
	rec  record
	read readRow
}

// add counts the outcome of a row the intake was given: a refusal reports the row, a written row
// counts as created (by the intake, or by a try of this batch cut short) or updated (left as it was
// when only new Contacts are added) and is reported when it dropped values, its keys named two
// Contacts or, when it was not left as it was, its address looks like a typo (ADR 0238). A Contact created via import above the checkpoint's floor was made by this batch, on
// this try or on one cut short before its checkpoint, and counts as created the first time the
// batch names it. An error that is no refusal is returned.
func (t *tally) add(b batchRun, r readRecord, item batch.Item[contacts.Result]) error {
	if item.Err != nil {
		shown, ok := validation.Shown(item.Err)
		if !ok {
			return fmt.Errorf("import row %d: %w", r.rec.row, item.Err)
		}
		t.refused++
		t.report = append(t.report, b.reportRow(r.rec, append([]csvimport.Issue{refusedIssue(shown)}, r.read.dropped...)))
		return nil
	}
	res := item.Value
	id := res.Contact.ID
	if res.Created || (res.Contact.CreatedVia == createdvia.Import && id > b.imp.CheckpointContactFloor && !t.seen[id]) {
		t.created++
	} else {
		t.updated++
	}
	t.seen[id] = true
	t.newest = max(t.newest, id)
	t.dropped += len(r.read.dropped)
	issues := r.read.dropped
	if lo.Contains(res.Warnings, contacts.WarningKeysNameTwoContacts) {
		issues = append(issues, issue(nil, csvimport.ReasonKeysNameTwoContacts, b.rd.header))
	}
	if res.SuggestedEmail != "" && !res.Kept {
		issues = append(issues, detailedIssue(nil, csvimport.ReasonEmailTypo, nil, res.SuggestedEmail))
	}
	if len(issues) > 0 {
		t.report = append(t.report, b.reportRow(r.rec, issues))
	}
	return nil
}

// reportRow is the report's row of a record and its issues.
func (b batchRun) reportRow(rec record, issues []csvimport.Issue) *scoped.ContactImportReportRowScopedCreate {
	return b.s.ContactImportReportRow().Create().
		SetContactImportID(b.imp.ID).
		SetRow(rec.row).
		SetCells(rec.cells).
		SetIssues(issues)
}
