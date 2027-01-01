package bulkerasure

import (
	"context"
	"slices"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/segmenterasure"
	"github.com/getsphericon/sphericon/ent/segmenterasurecandidate"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/erasureprogress"
)

var _ = db.Declare(
	db.Fault("segmenterasure_workspace_id", "confirmations are serialized under the Workspace lock and refuse an active job"),
	db.Fault("segment_erasure_candidates_by_job", "confirmation inserts each matching Contact ID once"),
)

// unsettledStates are the states of a Bulk erasure that has not ended.
var unsettledStates = []erasureprogress.State{erasureprogress.Running, erasureprogress.Stopping}

// Unsettled selects the Bulk erasures still running or stopping.
func Unsettled() predicate.SegmentErasure {
	return segmenterasure.ProgressStateIn(unsettledStates...)
}

// Page is a page of the Workspace's Bulk erasures, newest first.
func (m *Module) Page(ctx context.Context, s *scoped.Scoped, p pagination.Params) (pagination.Page[*ent.SegmentErasure], error) {
	return pagination.List(ctx, p, s.SegmentErasure().Query().Order(segmenterasure.ByID(entsql.OrderDesc())))
}

// Get reads one Bulk erasure, ErrNotFound for one the Workspace does not have.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.SegmentErasure, error) {
	job, err := s.SegmentErasure().Query().Where(segmenterasure.ID(id)).Only(ctx)
	return job, db.NotFoundAs(err, ErrNotFound)
}

// Active reports whether a Bulk erasure runs in the Workspace, a stopping one included.
func (m *Module) Active(ctx context.Context, s *scoped.Scoped) (bool, error) {
	return s.SegmentErasure().Query().Where(Unsettled()).Exist(ctx)
}

// ActiveEverywhere lists the unsettled Bulk erasures of every Workspace, for the recovery sweep.
func (m *Module) ActiveEverywhere(ctx context.Context, unscoped *scoped.Unscoped) ([]*ent.SegmentErasure, error) {
	return unscoped.SegmentErasure.Query().Where(Unsettled()).Select(segmenterasure.FieldID, segmenterasure.FieldWorkspaceID).All(ctx)
}

// latestOf is the latest Bulk erasure of the Segment, nil for none.
func latestOf(ctx context.Context, s *scoped.Scoped, segmentID int64) (*ent.SegmentErasure, error) {
	job, err := s.SegmentErasure().Query().Where(segmenterasure.SegmentID(segmentID)).
		Order(segmenterasure.ByID(entsql.OrderDesc())).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return job, err
}

// capture stores the Contacts of a confirmation and, for a Segment, its version current in the locked
// Workspace, which every candidate is checked against again (ADR 0316).
func capture(ctx context.Context, locked *scoped.WorkspaceLocked, of *ent.Segment, by Actor, contactIDs []int64) (*ent.SegmentErasure, error) {
	s := locked.Scope()
	create := s.SegmentErasure().Create().
		SetMemberID(by.MemberID).SetUserID(by.UserID).SetActorName(s.Actor().Name).
		SetTotal(len(contactIDs)).SetBatch(0).SetErased(0).SetKept(0).
		SetProgressState(erasureprogress.Running)
	if of != nil {
		create.SetSegmentID(of.ID).SetSegmentVersion(of.Version)
	}
	job, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	for chunk := range slices.Chunk(contactIDs, 1000) {
		rows := make([]*scoped.SegmentErasureCandidateScopedCreate, 0, len(chunk))
		for _, id := range chunk {
			rows = append(rows, s.SegmentErasureCandidate().Create().SetSegmentErasureID(job.ID).SetCandidateID(id))
		}
		if err := s.SegmentErasureCandidate().CreateBulk(rows...).Exec(ctx); err != nil {
			return nil, err
		}
	}
	return job, nil
}

// lock takes the row lock that serializes the admission of a batch, its progress and the stop.
func lock(ctx context.Context, s *scoped.Scoped, id int64) (*ent.SegmentErasure, error) {
	query := s.SegmentErasure().Query().Where(segmenterasure.ID(id))
	query.Modify(func(sel *entsql.Selector) { sel.For(entsql.LockNoKeyUpdate) })
	return query.Only(ctx)
}

// admitBatch resumes the admitted batch or records the upper bound of the next one.
func admitBatch(ctx context.Context, s *scoped.Scoped, job *ent.SegmentErasure, size int) ([]*ent.SegmentErasureCandidate, error) {
	query := s.SegmentErasureCandidate().Query().
		Where(segmenterasurecandidate.SegmentErasureID(job.ID)).
		Order(segmenterasurecandidate.ByCandidateID())
	if job.BatchUpperCandidateID != nil {
		return query.Where(segmenterasurecandidate.CandidateIDLTE(*job.BatchUpperCandidateID)).All(ctx)
	}
	pending, err := query.Limit(size).All(ctx)
	if err != nil || len(pending) == 0 {
		return pending, err
	}
	// The upper candidate ID survives a retry after some members of the batch have been processed.
	err = s.SegmentErasure().UpdateOneID(job.ID).SetBatchUpperCandidateID(pending[len(pending)-1].CandidateID).Exec(ctx)
	return pending, err
}

// advance releases the admitted bound and moves the job to its next batch.
func advance(ctx context.Context, s *scoped.Scoped, id int64) error {
	return s.SegmentErasure().UpdateOneID(id).AddBatch(1).SetRecoveries(0).ClearBatchUpperCandidateID().Exec(ctx)
}

// take claims a candidate in the transaction that decides its outcome.
func take(ctx context.Context, s *scoped.Scoped, jobID, id int64) (bool, error) {
	deleted, err := s.SegmentErasureCandidate().Delete().
		Where(segmenterasurecandidate.SegmentErasureID(jobID), segmenterasurecandidate.ID(id)).Exec(ctx)
	return deleted == 1, err
}

// record counts the outcome of a candidate, erased or kept.
func record(ctx context.Context, s *scoped.Scoped, id int64, erased bool) error {
	progress := s.SegmentErasure().UpdateOneID(id)
	if erased {
		return progress.AddErased(1).Exec(ctx)
	}
	return progress.AddKept(1).Exec(ctx)
}

func dropCandidates(ctx context.Context, s *scoped.Scoped, jobID int64) error {
	_, err := s.SegmentErasureCandidate().Delete().Where(segmenterasurecandidate.SegmentErasureID(jobID)).Exec(ctx)
	return err
}

// countRecovery records that the lost job of the current batch was queued again.
func countRecovery(ctx context.Context, s *scoped.Scoped, id int64) error {
	return s.SegmentErasure().UpdateOneID(id).AddRecoveries(1).Exec(ctx)
}

// move performs a transition and stores its counts under the state the caller read.
func move(ctx context.Context, s *scoped.Scoped, job *ent.SegmentErasure, target erasureprogress.State, kept int) (*ent.SegmentErasure, error) {
	var result *ent.SegmentErasure
	machine := lifecycle.New(lifecycle.Storage[erasureprogress.State]{
		Read: func(context.Context) (erasureprogress.State, error) { return job.ProgressState, nil },
		Write: func(ctx context.Context, before, after erasureprogress.State) (bool, error) {
			update := s.SegmentErasure().UpdateOneID(job.ID).Where(segmenterasure.ProgressStateEQ(before)).SetProgressState(after)
			if after != erasureprogress.Stopping {
				update.SetKept(kept).ClearBatchUpperCandidateID()
			}
			var err error
			result, err = update.Save(ctx)
			if ent.IsNotFound(err) {
				return false, nil
			}
			return err == nil, err
		},
	})
	machine.Configure(erasureprogress.Running).
		Permit(erasureprogress.Stopping, erasureprogress.Stopping).
		Permit(erasureprogress.Stopped, erasureprogress.Stopped).
		Permit(erasureprogress.Completed, erasureprogress.Completed)
	machine.Configure(erasureprogress.Stopping).
		Permit(erasureprogress.Stopped, erasureprogress.Stopped)
	err := machine.FireCtx(ctx, target)
	return result, err
}
