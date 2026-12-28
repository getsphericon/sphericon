// Package bulkerasure is the Bulk erasure (GLOSSARY; ADR 0283): a Member erases by hand every Contact of
// a Segment, or the ones selected in the Contacts list, in one job that runs in batches and that a Member
// may stop. The module owns the job whole: the Contacts fixed at the confirmation, the one job a Workspace
// runs, the batches, the counts, the stop, the recovery of a lost batch and the job's one Audit entry.
//
// What erasing one Contact removes spans the modules of every context, so the use case above this module
// (internal/usecase/contacterasure) works a batch: it claims each Contact here, erases it and settles it here.
//
// The rows are the tables segment_erasures and segment_erasure_candidates, named before a selection could
// be erased.
package bulkerasure

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/segmenterasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/bulkerasurebounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/erasureprogress"
)

var (
	// ErrNotFound: no such Bulk erasure in this Workspace.
	ErrNotFound = validation.NotFound("bulkerasure: not found", i18n.ErrorsBulkErasureNotFound)
	// ErrActive: a Bulk erasure already runs in the Workspace.
	ErrActive = validation.Conflict("bulkerasure: one is already running", i18n.ErrorsBulkErasureActive)
)

const (
	batchSize = 25
	// recoveries is how many times the job of one batch is queued again (Recover) before the Bulk
	// erasure stops.
	recoveries = 2
)

// Module is the Bulk erasure. Every call receives the Workspace-scoped client (ADR 0017) built by the
// entry point.
type Module struct {
	bus      *events.Bus
	segments *segments.Module
}

// New builds the module over the bus, whose transactions and jobs it runs in, and the Segments, whose
// Contacts it erases.
func New(bus *events.Bus, segs *segments.Module) *Module {
	return &Module{bus: bus, segments: segs}
}

// Actor is the Member and User who confirmed the Bulk erasure.
type Actor struct {
	MemberID int64
	UserID   int64
}

// Population is whose Contacts are erased: a Segment's (OfSegment) or the selected ones (OfSelection).
//
//sumtype:decl
type Population interface{ isPopulation() }

// OfSegment is every Contact of the Segment. Each is checked against the version current at the
// confirmation again before it goes (ADR 0316).
type OfSegment struct{ SegmentID int64 }

// OfSelection is the Contacts selected in the Contacts list: the chosen ContactIDs, nil for no choice, that
// Filter keeps. They are people chosen, not a rule, so the filter is not checked again.
type OfSelection struct {
	ContactIDs []int64
	Filter     contacts.Filter
}

func (OfSegment) isPopulation()   {}
func (OfSelection) isPopulation() {}

// Confirmation is what the Member confirmed: whose Contacts, and the count of them they typed.
type Confirmation struct {
	Of    Population
	Count int
	Actor Actor
}

// Start is how many Contacts a confirmation found and the Bulk erasure it started, nil when that is none
// or not the confirmed count.
type Start struct {
	Count   int
	Erasure *ent.SegmentErasure
}

// population is a Population as read under the Workspace's lock: the Contacts where matches, of the Segment
// when it is a Segment's.
type population struct {
	segment *ent.Segment
	where   []predicate.Contact
}

// Start fixes the Contacts of the confirmation in one statement's snapshot, whose length is the exact count
// compared with the confirmed one, and queues their erasure. A mismatch or an empty population persists
// nothing. A selection that chooses no Contact is refused, never read as every Contact, and so is a
// confirmation while another Bulk erasure runs in the Workspace (ErrActive).
func (m *Module) Start(ctx context.Context, s *ent.Scoped, in Confirmation) (Start, error) {
	if of, ok := in.Of.(OfSelection); ok && of.ContactIDs != nil {
		if err := validation.Items(fieldname.ContactIDs, len(of.ContactIDs), bulkerasurebounds.ContactsMinItems, bulkerasurebounds.ContactsMaxItems); err != nil {
			return Start{}, err
		}
	}
	var start Start
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(locked *ent.WorkspaceLocked) error {
		ts := locked.Scope()
		of, err := m.population(ctx, ts, in.Of)
		if err != nil {
			return err
		}
		active, err := m.Active(ctx, ts)
		if err != nil {
			return err
		}
		if active {
			return ErrActive
		}
		ids, err := ts.Contact().Query().Where(of.where...).IDs(ctx)
		if err != nil {
			return err
		}
		start.Count = len(ids)
		if len(ids) == 0 || len(ids) != in.Count {
			return nil
		}
		start.Erasure, err = capture(ctx, locked, of.segment, in.Actor, ids)
		if err != nil {
			return err
		}
		return m.bus.EnqueueIn(ctx, locked, RunArgs{WorkspaceID: ts.WorkspaceID(), ErasureID: start.Erasure.ID}, nil)
	})
	return start, err
}

func (m *Module) population(ctx context.Context, s *ent.Scoped, of Population) (population, error) {
	switch of := of.(type) {
	case OfSegment:
		seg, err := m.segments.Get(ctx, s, of.SegmentID)
		if err != nil {
			return population{}, err
		}
		if err := segments.RefuseArchived(seg); err != nil {
			return population{}, err
		}
		pred, err := m.segments.MatchingCondition(ctx, s, seg.Condition)
		return population{segment: seg, where: []predicate.Contact{pred}}, err
	case OfSelection:
		where := of.Filter.Where()
		if of.ContactIDs != nil {
			where = append(where, contact.IDIn(of.ContactIDs...))
		}
		return population{where: where}, nil
	}
	return population{}, errors.New("bulkerasure: a confirmation names no population")
}

// SegmentStatus is what the page of a Segment shows before a Bulk erasure: how many Contacts it would
// erase, nil when the Segment's Condition does not compile, whether one runs in the Workspace, and the
// latest one of this Segment.
type SegmentStatus struct {
	Count  *int
	Active bool
	Job    *ent.SegmentErasure
}

// SegmentStatus reads the SegmentStatus of the Segment.
func (m *Module) SegmentStatus(ctx context.Context, s *ent.Scoped, segmentID int64) (SegmentStatus, error) {
	var status SegmentStatus
	count, err := m.segments.CountMembers(ctx, s, segments.MembersInput{SegmentID: &segmentID})
	switch {
	case err == nil:
		status.Count = &count
	case !errors.Is(err, segments.ErrInvalidCondition):
		return status, err
	}
	if status.Job, err = latestOf(ctx, s, segmentID); err != nil {
		return status, err
	}
	status.Active, err = m.Active(ctx, s)
	return status, err
}

// RunArgs locates the batch of a Bulk erasure. No Contact identity belongs in River's arguments.
type RunArgs struct {
	jobkind.Workspace

	ErasureID int64 `json:"erasure_id"`
	Batch     int   `json:"batch"`
}

func (RunArgs) Kind() string { return "segment_erasure_run" }

func (RunArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

// The batch of a Bulk erasure, which the use case contacterasure works: Admit, then for each of its
// Contacts, in one transaction, Claim, the Erasure when StillOf holds, and Settle; then Finish. An
// interrupted try works the same admitted batch again, and a job of a batch already behind does nothing.

// Admit is the candidates of the batch args names, none when the Bulk erasure is no longer at it. It runs
// with the access of the Member who confirmed it: once they may no longer erase, it stops.
func (m *Module) Admit(ctx context.Context, s *ent.Scoped, args RunArgs) ([]*ent.SegmentErasureCandidate, error) {
	var pending []*ent.SegmentErasureCandidate
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		job, err := lockAt(ctx, ts, args)
		if err != nil || job == nil {
			return err
		}
		allowed, err := mayStillErase(ctx, ts, job)
		if err != nil {
			return err
		}
		if !allowed {
			_, err := m.stop(ctx, ts, job)
			return err
		}
		pending, err = admitBatch(ctx, ts, job, batchSize)
		return err
	})
	return pending, err
}

// Claim is a candidate taken in the transaction that settles it: the Contact to erase, and the User who
// asked for it.
type Claim struct {
	ContactID int64
	UserID    int64
	job       *ent.SegmentErasure
}

// Claim takes the candidate in the transaction ts is bound to, and holds the job's row until it ends. It is
// nil when there is nothing to settle: the job is no longer at the batch, or another try took the candidate.
// The caller settles what it claimed in the same transaction.
func (m *Module) Claim(ctx context.Context, ts *ent.Scoped, args RunArgs, candidate *ent.SegmentErasureCandidate) (*Claim, error) {
	job, err := lockAt(ctx, ts, args)
	if err != nil || job == nil {
		return nil, err
	}
	taken, err := take(ctx, ts, job.ID, candidate.ID)
	if err != nil || !taken {
		return nil, err
	}
	return &Claim{ContactID: candidate.CandidateID, UserID: job.UserID, job: job}, nil
}

// StillOf reports whether the claimed Contact is in the version of the Segment the job pinned (ADR 0316).
// The caller holds the Contact's locks, so the answer cannot change before the Contact goes. A selection is
// of Contacts, not of what its filter matched, so nothing is checked.
func (m *Module) StillOf(ctx context.Context, ts *ent.Scoped, claim *Claim) (bool, error) {
	job := claim.job
	if job.SegmentID == nil {
		return true, nil
	}
	pinned, err := m.segments.Version(ctx, ts, *job.SegmentID, *job.SegmentVersion)
	if err != nil {
		return false, err
	}
	pred, err := m.segments.MatchingCondition(ctx, ts, pinned.Condition)
	if errors.Is(err, segments.ErrInvalidCondition) {
		// The schema may have changed after confirmation. An uncheckable Condition authorizes no Erasure.
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return ts.Contact().Query().Where(contact.ID(claim.ContactID), pred).Exist(ctx)
}

// Settle counts the claimed Contact as erased or as kept.
func (m *Module) Settle(ctx context.Context, ts *ent.Scoped, claim *Claim, erased bool) error {
	return record(ctx, ts, claim.job.ID, erased)
}

// Finish ends the batch args names once its candidates are settled: it ends the Bulk erasure, or queues the
// next batch.
func (m *Module) Finish(ctx context.Context, s *ent.Scoped, args RunArgs) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		job, err := lockAt(ctx, ts, args)
		if err != nil || job == nil {
			return err
		}
		if job.ProgressState == erasureprogress.Stopping {
			_, err := m.stop(ctx, ts, job)
			return err
		}
		if job.Erased+job.Kept == job.Total {
			finished, err := move(ctx, ts, job, erasureprogress.Completed, job.Kept)
			if err != nil {
				return err
			}
			return m.recordAudit(ctx, ts, finished)
		}
		if err := advance(ctx, ts, job.ID); err != nil {
			return err
		}
		args.Batch++
		return m.bus.EnqueueIn(ctx, ts, args, nil)
	})
}

// lockAt locks the job of args, nil when it is no longer at that batch.
func lockAt(ctx context.Context, ts *ent.Scoped, args RunArgs) (*ent.SegmentErasure, error) {
	job, err := lock(ctx, ts, args.ErasureID)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil || job.Batch != args.Batch || !unsettled(job) {
		return nil, err
	}
	return job, nil
}

// mayStillErase reports whether the Member who confirmed job still has the access the confirmation
// took: in the Workspace, not Deactivated (ADR 0318) and holding contacts:erase.
func mayStillErase(ctx context.Context, s *ent.Scoped, job *ent.SegmentErasure) (bool, error) {
	ms, err := s.Membership().Query().Where(membership.ID(job.MemberID), access.Active()).Only(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return memberships.Allows(ms.Role, memberships.PermContactsErase), nil
}

// Stop asks the Bulk erasure to stop. One with no batch admitted stops at once; else the admitted batch is
// settled first. One that ended keeps its outcome, and an unknown one is ErrNotFound.
func (m *Module) Stop(ctx context.Context, s *ent.Scoped, id int64) (*ent.SegmentErasure, error) {
	var job *ent.SegmentErasure
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		var err error
		job, err = lock(ctx, ts, id)
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		switch job.ProgressState {
		case erasureprogress.Running:
			if job.BatchUpperCandidateID == nil {
				job, err = m.stop(ctx, ts, job)
				return err
			}
			// The admitted batch stays in place, and no other is admitted.
			job, err = move(ctx, ts, job, erasureprogress.Stopping, job.Kept)
			if err != nil {
				return err
			}
		case erasureprogress.Stopping:
			// The same batch still needs to settle.
		case erasureprogress.Stopped, erasureprogress.Completed:
			return nil
		}
		job, err = m.resume(ctx, ts, job)
		return err
	})
	return job, err
}

// Recover queues again the batch whose River job is gone, or stops the Bulk erasure once its recoveries are
// spent. The row lock keeps it from replacing the job of a batch already behind.
func (m *Module) Recover(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		job, err := lock(ctx, ts, id)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil || !unsettled(job) {
			return err
		}
		_, err = m.resume(ctx, ts, job)
		return err
	})
}

// resume queues the job of the batch job is at, unless it stands already.
func (m *Module) resume(ctx context.Context, s *ent.Scoped, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	queued, err := m.bus.EnqueueNewIn(ctx, s, RunArgs{WorkspaceID: s.WorkspaceID(), ErasureID: job.ID, Batch: job.Batch}, nil)
	if err != nil || !queued {
		return job, err
	}
	if job.Recoveries >= recoveries {
		// The replacement sees a job that ended and returns without erasing anyone.
		return m.stop(ctx, s, job)
	}
	return job, countRecovery(ctx, s, job.ID)
}

// stop ends the job, its remaining candidates kept, and records it.
func (m *Module) stop(ctx context.Context, s *ent.Scoped, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	if err := dropCandidates(ctx, s, job.ID); err != nil {
		return nil, err
	}
	finished, err := move(ctx, s, job, erasureprogress.Stopped, job.Total-job.Erased)
	if err != nil {
		return nil, err
	}
	return finished, m.recordAudit(ctx, s, finished)
}

// recordAudit publishes the job's one Audit entry, as the User who confirmed it.
func (m *Module) recordAudit(ctx context.Context, s *ent.Scoped, job *ent.SegmentErasure) error {
	entry := &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(),
		Actor:       events.SessionActor(job.UserID, job.ActorName),
		Action:      events.ActionContactErasure,
		TargetType:  contact.Label,
		Diff: map[string]any{
			segmenterasure.FieldMemberID:      events.Became(job.MemberID),
			segmenterasure.FieldErased:        events.Became(job.Erased),
			segmenterasure.FieldKept:          events.Became(job.Kept),
			segmenterasure.FieldProgressState: events.Became(job.ProgressState),
		},
	}
	if job.SegmentID != nil {
		entry.Action, entry.TargetType, entry.TargetID = events.ActionSegmentErasure, segment.Label, strconv.FormatInt(*job.SegmentID, 10)
		entry.Diff[segmenterasure.FieldSegmentVersion] = events.Became(*job.SegmentVersion)
	}
	return m.bus.RecordAuditIn(ctx, s, entry)
}

// unsettled reports whether job still runs or stops, as Unsettled selects it.
func unsettled(job *ent.SegmentErasure) bool {
	return slices.Contains(unsettledStates, job.ProgressState)
}
