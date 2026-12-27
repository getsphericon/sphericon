package contacterasure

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
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contacterasurebounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/erasureprogress"
)

// ErrSegmentErasureActive means an erasure of many Contacts already runs in the Workspace.
var ErrSegmentErasureActive = validation.Conflict("segment erasure: one is already running", i18n.ErrorsSegmentErasureActive)

// SegmentErasureView reports the current count, workspace activity and latest job for this Segment.
type SegmentErasureView struct {
	Count  *int
	Active bool
	Job    *ent.SegmentErasure
}

func (u *UseCase) SegmentErasureStatus(ctx context.Context, s *ent.Scoped, segmentID int64) (SegmentErasureView, error) {
	count, err := u.segments.CountMembers(ctx, s, segments.MembersInput{SegmentID: &segmentID})
	view := SegmentErasureView{}
	switch {
	case err == nil:
		view.Count = &count
	case !errors.Is(err, segments.ErrInvalidCondition):
		return view, err
	}
	view.Job, err = u.segments.LatestErasure(ctx, s, segmentID)
	if err != nil {
		return view, err
	}
	view.Active, err = u.segments.HasActiveErasure(ctx, s)
	return view, err
}

// SegmentErasureConfirmation names the Segment, the count typed by the Member, and the actor.
type SegmentErasureConfirmation struct {
	SegmentID int64
	Count     int
	Actor     segments.ErasureActor
}

// StartSegmentErasure takes one statement's snapshot of all matching Contact ids. Its length is the exact count
// compared with the Member's confirmation. A mismatch or empty population persists nothing.
func (u *UseCase) StartSegmentErasure(ctx context.Context, s *ent.Scoped, in SegmentErasureConfirmation) (SegmentErasureView, error) {
	var view SegmentErasureView
	err := u.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(locked *ent.WorkspaceLocked, _ events.Publisher, queue events.Enqueuer) error {
		ts := locked.Scope()
		seg, err := u.segments.Get(ctx, ts, in.SegmentID)
		if err != nil {
			return err
		}
		if err := segments.RefuseArchived(seg); err != nil {
			return err
		}
		pred, err := u.segments.MatchingCondition(ctx, ts, seg.Condition)
		if err != nil {
			return err
		}
		start, err := u.startErasure(ctx, locked, queue, newErasure{
			Segment: seg, Actor: in.Actor, Where: []predicate.Contact{pred}, Confirmed: in.Count,
		})
		view.Count, view.Job, view.Active = &start.Count, start.Erasure, start.Erasure != nil
		return err
	})
	return view, err
}

// SelectionErasureConfirmation names the Contacts selected in the Contacts list, the chosen ContactIDs
// (nil for no choice) that its Filter keeps, the count typed by the Member, and the actor.
type SelectionErasureConfirmation struct {
	ContactIDs []int64
	Filter     contacts.Filter
	Count      int
	Actor      segments.ErasureActor
}

// ErasureStart is how many Contacts a confirmation found and the erasure it started, nil when that is none
// or not the confirmed count.
type ErasureStart struct {
	Count   int
	Erasure *ent.SegmentErasure
}

// StartSelectionErasure is StartSegmentErasure for the Contacts selected in the Contacts list. A choice of
// no Contact is refused, never read as every Contact.
func (u *UseCase) StartSelectionErasure(ctx context.Context, s *ent.Scoped, in SelectionErasureConfirmation) (ErasureStart, error) {
	where := in.Filter.Where()
	if in.ContactIDs != nil {
		if err := validation.Items(fieldname.ContactIDs, len(in.ContactIDs), contacterasurebounds.ContactsMinItems, contacterasurebounds.ContactsMaxItems); err != nil {
			return ErasureStart{}, err
		}
		where = append(where, contact.IDIn(in.ContactIDs...))
	}
	var start ErasureStart
	err := u.bus.WithinWorkspaceLockEnqueueTx(ctx, s, func(locked *ent.WorkspaceLocked, _ events.Publisher, queue events.Enqueuer) error {
		var err error
		start, err = u.startErasure(ctx, locked, queue, newErasure{Actor: in.Actor, Where: where, Confirmed: in.Count})
		return err
	})
	return start, err
}

// newErasure is an erasure to start: the Contacts Where matches, of the Segment when there is one, and
// the count of them the Member confirmed.
type newErasure struct {
	Segment   *ent.Segment
	Actor     segments.ErasureActor
	Where     []predicate.Contact
	Confirmed int
}

// startErasure fixes the Contacts in.Where matches and queues their erasure, one a Workspace at a time.
func (u *UseCase) startErasure(ctx context.Context, locked *ent.WorkspaceLocked, queue events.Enqueuer, in newErasure) (ErasureStart, error) {
	ts := locked.Scope()
	active, err := u.segments.HasActiveErasure(ctx, ts)
	if err != nil {
		return ErasureStart{}, err
	}
	if active {
		return ErasureStart{}, ErrSegmentErasureActive
	}
	ids, err := ts.Contact().Query().Where(in.Where...).IDs(ctx)
	if err != nil {
		return ErasureStart{}, err
	}
	if len(ids) == 0 || len(ids) != in.Confirmed {
		return ErasureStart{Count: len(ids)}, nil
	}
	job, err := u.segments.CaptureErasure(ctx, locked, segments.ErasureCapture{Segment: in.Segment, Actor: in.Actor, CandidateIDs: ids})
	if err != nil {
		return ErasureStart{}, err
	}
	return ErasureStart{Count: len(ids), Erasure: job}, queue.Enqueue(ctx, RunSegmentErasureArgs{WorkspaceID: ts.WorkspaceID(), ErasureID: job.ID}, nil)
}

// RunSegmentErasureArgs locates the durable job. No Contact identity belongs in River's arguments.
type RunSegmentErasureArgs struct {
	jobkind.Workspace

	ErasureID int64 `json:"erasure_id"`
	Batch     int   `json:"batch"`
}

func (RunSegmentErasureArgs) Kind() string { return "segment_erasure_run" }

func (RunSegmentErasureArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

const (
	segmentErasureBatchSize  = 25
	segmentErasureRecoveries = 2
)

// Erasures is a page of the Workspace's erasures of many Contacts, newest first.
func (u *UseCase) Erasures(ctx context.Context, s *ent.Scoped, p pagination.Params) (pagination.Page[*ent.SegmentErasure], error) {
	return u.segments.ErasurePage(ctx, s, p)
}

// SegmentErasure reads one Erasure by its id.
func (u *UseCase) SegmentErasure(ctx context.Context, s *ent.Scoped, id int64) (*ent.SegmentErasure, error) {
	return u.segments.Erasure(ctx, s, id)
}

// StopSegmentErasure records a request for the named job. If no batch has been admitted, it can settle
// immediately. A request for a terminal job returns its existing outcome.
func (u *UseCase) StopSegmentErasure(ctx context.Context, s *ent.Scoped, jobID int64) (*ent.SegmentErasure, error) {
	var job *ent.SegmentErasure
	err := u.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher, queue events.Enqueuer) error {
		var err error
		job, err = u.segments.LockStoppableErasure(ctx, ts, jobID)
		if err != nil {
			return err
		}
		switch job.ProgressState {
		case erasureprogress.Running:
			if job.BatchUpperCandidateID == nil {
				job, err = u.stop(ctx, ts, pub, job)
				return err
			}
			job, err = u.segments.RequestErasureStop(ctx, ts, job)
			if err != nil {
				return err
			}
		case erasureprogress.Stopping:
			// The same batch still needs to settle.
		case erasureprogress.Stopped, erasureprogress.Completed:
			return nil
		}
		job, err = u.resumeSegmentErasure(ctx, ts, pub, queue, job)
		return err
	})
	return job, err
}

// RecoverSegmentErasure replaces an active batch's discarded River job or settles the Erasure
// when its recovery budget is spent. Its row lock prevents a replacement for a superseded batch.
func (u *UseCase) RecoverSegmentErasure(ctx context.Context, s *ent.Scoped, id int64) error {
	return u.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher, queue events.Enqueuer) error {
		job, err := u.segments.LockErasure(ctx, ts, id)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil || !segmentErasureActive(job) {
			return err
		}
		_, err = u.resumeSegmentErasure(ctx, ts, pub, queue, job)
		return err
	})
}

func (u *UseCase) resumeSegmentErasure(ctx context.Context, s *ent.Scoped, pub events.Publisher, queue events.Enqueuer, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	queued, err := queue.EnqueueNew(ctx, RunSegmentErasureArgs{
		WorkspaceID: s.WorkspaceID(), ErasureID: job.ID, Batch: job.Batch,
	}, nil)
	if err != nil || !queued {
		return job, err
	}
	if job.Recoveries >= segmentErasureRecoveries {
		// The replacement sees a terminal job and returns without erasing any candidates.
		return u.stop(ctx, s, pub, job)
	}
	return job, u.segments.CountErasureRecovery(ctx, s, job.ID)
}

// RunSegmentErasureBatch processes one bounded batch. Each Contact's Erasure, pending candidate removal and
// count commit together. An interrupted attempt resumes within the same admitted boundary.
func (u *UseCase) RunSegmentErasureBatch(ctx context.Context, s *ent.Scoped, args RunSegmentErasureArgs) error {
	pending, err := u.admitBatch(ctx, s, args)
	if err != nil {
		return err
	}
	for _, candidate := range pending {
		if err := u.processCandidate(ctx, s, args, candidate); err != nil {
			return err
		}
	}
	return u.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher, queue events.Enqueuer) error {
		job, err := u.segments.LockErasure(ctx, ts, args.ErasureID)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil || !isSegmentErasureBatch(job, args) {
			return err
		}
		if job.ProgressState == erasureprogress.Stopping {
			_, err := u.stop(ctx, ts, pub, job)
			return err
		}
		if job.Erased+job.Kept == job.Total {
			finished, err := u.segments.CompleteErasure(ctx, ts, job)
			if err != nil {
				return err
			}
			return recordSegmentErasureAudit(ctx, ts, pub, finished)
		}
		if err := u.segments.AdvanceErasureBatch(ctx, ts, job.ID); err != nil {
			return err
		}
		args.Batch++
		return queue.Enqueue(ctx, args, nil)
	})
}

func (u *UseCase) admitBatch(ctx context.Context, s *ent.Scoped, args RunSegmentErasureArgs) ([]*ent.SegmentErasureCandidate, error) {
	var pending []*ent.SegmentErasureCandidate
	err := u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		job, err := u.segments.LockErasure(ctx, ts, args.ErasureID)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil || !isSegmentErasureBatch(job, args) {
			return err
		}
		allowed, err := mayStillErase(ctx, ts, job)
		if err != nil {
			return err
		}
		if !allowed {
			_, err := u.stop(ctx, ts, pub, job)
			return err
		}
		pending, err = u.segments.AdmitErasureBatch(ctx, ts, job, segmentErasureBatchSize)
		return err
	})
	return pending, err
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

func isSegmentErasureBatch(job *ent.SegmentErasure, args RunSegmentErasureArgs) bool {
	return job.Batch == args.Batch && segmentErasureActive(job)
}

func segmentErasureActive(job *ent.SegmentErasure) bool {
	return job.ProgressState == erasureprogress.Running ||
		job.ProgressState == erasureprogress.Stopping
}

func (u *UseCase) processCandidate(ctx context.Context, s *ent.Scoped, args RunSegmentErasureArgs, candidate *ent.SegmentErasureCandidate) error {
	return u.bus.WithinScopedTx(ctx, events.Unaudited(s), func(ts *ent.Scoped, _ events.Publisher) error {
		job, err := u.segments.LockErasure(ctx, ts, args.ErasureID)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil || !isSegmentErasureBatch(job, args) {
			return err
		}
		claimed, err := u.segments.TakeErasureCandidate(ctx, ts, job.ID, candidate.ID)
		if err != nil || !claimed {
			return err
		}
		matches, err := u.matches(ctx, ts, job, candidate.CandidateID)
		if err != nil {
			return err
		}
		if !matches {
			return u.segments.RecordErasureCandidate(ctx, ts, job.ID, false)
		}
		by := Requester{Kind: contactevents.RequestedByUser, ID: job.UserID}
		if err := u.erase(ctx, ts, subject{ContactID: candidate.CandidateID}, by, contactsource.Manual); err != nil {
			return err
		}
		return u.segments.RecordErasureCandidate(ctx, ts, job.ID, true)
	})
}

// matches reports whether the candidate is still to be erased, under the locks its Erasure needs: it is
// there, and in the job's Segment when it has one. A selection is of Contacts, not of what its filter
// matched, so nothing else is checked.
func (u *UseCase) matches(ctx context.Context, s *ent.Scoped, job *ent.SegmentErasure, contactID int64) (bool, error) {
	before, err := s.Contact().Get(ctx, contactID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	keys, err := u.erasureDestinationKeys(ctx, s, before)
	if err != nil {
		return false, err
	}
	// As with a delivery callback, take destination locks before locking the Contact row.
	for _, key := range keys {
		if err := u.bus.LockIn(ctx, s, key); err != nil {
			return false, err
		}
	}
	locked, err := u.locks.LockForErasure(ctx, s, contactID)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	current, err := u.erasureDestinationKeys(ctx, s, locked.Contact())
	if err != nil {
		return false, err
	}
	if !slices.Equal(keys, current) {
		// Retry from an unlocked snapshot rather than taking newly discovered keys out of order.
		return false, errErasureDestinationsChanged
	}
	if job.SegmentID == nil {
		return true, nil
	}
	pinned, err := u.segments.Version(ctx, s, *job.SegmentID, *job.SegmentVersion)
	if err != nil {
		return false, err
	}
	pred, err := u.segments.MatchingCondition(ctx, s, pinned.Condition)
	if errors.Is(err, segments.ErrInvalidCondition) {
		// The schema may have changed after confirmation. An uncheckable Condition authorizes no Erasure.
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return s.Contact().Query().Where(contact.ID(contactID), pred).Exist(ctx)
}

var errErasureDestinationsChanged = errors.New("segment erasure: the candidate's destinations changed while acquiring locks")

func (u *UseCase) erasureDestinationKeys(ctx context.Context, s *ent.Scoped, candidate *ent.Contact) ([]int64, error) {
	recipients, err := u.chats.DestinationsOf(ctx, s, candidate.ID)
	if err != nil {
		return nil, err
	}
	keys := make([]int64, 0, len(recipients)+3)
	if candidate.Email != nil {
		keys = append(keys, suppressions.EmailLockKey(s, candidate.Email.String()))
	}
	if candidate.Phone != nil {
		keys = append(keys,
			suppressions.DestinationLockKey(s, channels.SMS, *candidate.Phone),
			suppressions.DestinationLockKey(s, channels.WhatsApp, *candidate.Phone))
	}
	for _, recipient := range recipients {
		keys = append(keys, suppressions.DestinationLockKey(s, channels.Telegram, recipient))
	}
	slices.Sort(keys)
	return slices.Compact(keys), nil
}

func (u *UseCase) stop(ctx context.Context, s *ent.Scoped, pub events.Publisher, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	finished, err := u.segments.StopErasure(ctx, s, job)
	if err != nil {
		return nil, err
	}
	return finished, recordSegmentErasureAudit(ctx, s, pub, finished)
}

func recordSegmentErasureAudit(ctx context.Context, s *ent.Scoped, pub events.Publisher, job *ent.SegmentErasure) error {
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
	return events.RecordAudit(ctx, pub, entry)
}
