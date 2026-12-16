package segments

import (
	"context"
	"slices"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/segmenterasure"
	"github.com/getsphericon/sphericon/ent/segmenterasurecandidate"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

var _ = db.Declare(
	db.Fault("segmenterasure_workspace_id", "confirmations are serialized under the Workspace lock and refuse an active job"),
	db.Fault("segment_erasure_candidates_by_job", "confirmation inserts each matching Contact ID once"),
)

// ErasureActor is the Member and User who confirmed the Erasure.
type ErasureActor struct {
	MemberID int64
	UserID   int64
}

// LatestErasure returns the most recent Erasure of the Segment.
func (s *Module) LatestErasure(ctx context.Context, ws *ent.Scoped, segmentID int64) (*ent.SegmentErasure, error) {
	job, err := ws.SegmentErasure().Query().Where(segmenterasure.SegmentID(segmentID)).
		Order(segmenterasure.ByID(entsql.OrderDesc())).First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return job, err
}

// HasActiveErasure reports whether the Workspace has reserved its Erasure slot.
func (s *Module) HasActiveErasure(ctx context.Context, ws *ent.Scoped) (bool, error) {
	return ws.SegmentErasure().Query().Where(segmenterasure.ProgressStateIn(
		segmenterasure.ProgressStateRunning, segmenterasure.ProgressStateStopping,
	)).Exist(ctx)
}

// ErasureCapture carries the confirmed Segment and its matching Contact IDs.
type ErasureCapture struct {
	Segment      *ent.Segment
	Actor        ErasureActor
	CandidateIDs []int64
}

// CaptureErasure stores the Condition and matching identities from a confirmed snapshot.
func (s *Module) CaptureErasure(ctx context.Context, locked *ent.WorkspaceLocked, in ErasureCapture) (*ent.SegmentErasure, error) {
	ws := locked.Scope()
	job, err := ws.SegmentErasure().Create().SetSegmentID(in.Segment.ID).
		SetMemberID(in.Actor.MemberID).SetUserID(in.Actor.UserID).SetActorName(ws.Actor().Name).
		SetCondition(in.Segment.Condition).SetTotal(len(in.CandidateIDs)).SetBatch(0).SetErased(0).SetKept(0).
		SetProgressState(segmenterasure.ProgressStateRunning).Save(ctx)
	if err != nil {
		return nil, err
	}
	for chunk := range slices.Chunk(in.CandidateIDs, 1000) {
		rows := make([]*ent.SegmentErasureCandidateScopedCreate, 0, len(chunk))
		for _, id := range chunk {
			rows = append(rows, ws.SegmentErasureCandidate().Create().SetSegmentErasureID(job.ID).SetCandidateID(id))
		}
		if err := ws.SegmentErasureCandidate().CreateBulk(rows...).Exec(ctx); err != nil {
			return nil, err
		}
	}
	return job, nil
}

// LockErasure takes the row lock that serializes batch admission, progress and Stop.
func (s *Module) LockErasure(ctx context.Context, ws *ent.Scoped, id int64) (*ent.SegmentErasure, error) {
	return lockErasure(ctx, ws, segmenterasure.ID(id))
}

// LockSegmentErasure takes the same lock only when the job belongs to the named Segment.
func (s *Module) LockSegmentErasure(ctx context.Context, ws *ent.Scoped, segmentID, id int64) (*ent.SegmentErasure, error) {
	job, err := lockErasure(ctx, ws, segmenterasure.ID(id), segmenterasure.SegmentID(segmentID))
	return job, db.NotFoundAs(err, ErrNotFound)
}

func lockErasure(ctx context.Context, s *ent.Scoped, where ...predicate.SegmentErasure) (*ent.SegmentErasure, error) {
	query := s.SegmentErasure().Query().Where(where...)
	query.Modify(func(sel *entsql.Selector) { sel.For(entsql.LockNoKeyUpdate) })
	return query.Only(ctx)
}

// AdmitErasureBatch resumes an admitted batch or records the upper bound of the next one.
func (s *Module) AdmitErasureBatch(ctx context.Context, ws *ent.Scoped, job *ent.SegmentErasure, size int) ([]*ent.SegmentErasureCandidate, error) {
	query := ws.SegmentErasureCandidate().Query().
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
	err = ws.SegmentErasure().UpdateOneID(job.ID).SetBatchUpperCandidateID(pending[len(pending)-1].CandidateID).Exec(ctx)
	return pending, err
}

// AdvanceErasureBatch releases the admitted boundary and advances the durable batch number.
func (s *Module) AdvanceErasureBatch(ctx context.Context, ws *ent.Scoped, id int64) error {
	return ws.SegmentErasure().UpdateOneID(id).AddBatch(1).SetRecoveries(0).ClearBatchUpperCandidateID().Exec(ctx)
}

// TakeErasureCandidate claims an identity in the transaction that decides its outcome.
func (s *Module) TakeErasureCandidate(ctx context.Context, ws *ent.Scoped, jobID, id int64) (bool, error) {
	deleted, err := ws.SegmentErasureCandidate().Delete().
		Where(segmenterasurecandidate.SegmentErasureID(jobID), segmenterasurecandidate.ID(id)).Exec(ctx)
	return deleted == 1, err
}

// RecordErasureCandidate increments the outcome of an identity once its Erasure or retention succeeds.
func (s *Module) RecordErasureCandidate(ctx context.Context, ws *ent.Scoped, id int64, erased bool) error {
	progress := ws.SegmentErasure().UpdateOneID(id)
	if erased {
		return progress.AddErased(1).Exec(ctx)
	}
	return progress.AddKept(1).Exec(ctx)
}

// StopErasure settles the job and drops its remaining candidates.
func (s *Module) StopErasure(ctx context.Context, ws *ent.Scoped, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	if _, err := ws.SegmentErasureCandidate().Delete().Where(segmenterasurecandidate.SegmentErasureID(job.ID)).Exec(ctx); err != nil {
		return nil, err
	}
	return moveErasure(ctx, ws, job, segmenterasure.ProgressStateStopped, job.Total-job.Erased)
}

// RequestErasureStop leaves the admitted batch in place and prevents admission of another.
func (s *Module) RequestErasureStop(ctx context.Context, ws *ent.Scoped, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	return moveErasure(ctx, ws, job, segmenterasure.ProgressStateStopping, job.Kept)
}

// CompleteErasure records that the job processed every candidate.
func (s *Module) CompleteErasure(ctx context.Context, ws *ent.Scoped, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	return moveErasure(ctx, ws, job, segmenterasure.ProgressStateCompleted, job.Kept)
}

// moveErasure performs a transition and stores its counts under the state the caller read.
func moveErasure(ctx context.Context, s *ent.Scoped, job *ent.SegmentErasure, target segmenterasure.ProgressState, kept int) (*ent.SegmentErasure, error) {
	var result *ent.SegmentErasure
	machine := lifecycle.New(lifecycle.Storage[segmenterasure.ProgressState]{
		Read: func(context.Context) (segmenterasure.ProgressState, error) { return job.ProgressState, nil },
		Write: func(ctx context.Context, before, after segmenterasure.ProgressState) (bool, error) {
			update := s.SegmentErasure().UpdateOneID(job.ID).Where(segmenterasure.ProgressStateEQ(before)).SetProgressState(after)
			if after != segmenterasure.ProgressStateStopping {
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
	machine.Configure(segmenterasure.ProgressStateRunning).
		Permit(segmenterasure.ProgressStateStopping, segmenterasure.ProgressStateStopping).
		Permit(segmenterasure.ProgressStateStopped, segmenterasure.ProgressStateStopped).
		Permit(segmenterasure.ProgressStateCompleted, segmenterasure.ProgressStateCompleted)
	machine.Configure(segmenterasure.ProgressStateStopping).
		Permit(segmenterasure.ProgressStateStopped, segmenterasure.ProgressStateStopped)
	err := machine.FireCtx(ctx, target)
	return result, err
}

// ActiveErasures lists every Workspace's unsettled jobs for the recovery sweep.
func (s *Module) ActiveErasures(ctx context.Context, unscoped *ent.Unscoped) ([]*ent.SegmentErasure, error) {
	return unscoped.SegmentErasure.Query().Where(segmenterasure.ProgressStateIn(
		segmenterasure.ProgressStateRunning, segmenterasure.ProgressStateStopping,
	)).Select(segmenterasure.FieldID, segmenterasure.FieldWorkspaceID).All(ctx)
}

// CountErasureRecovery records a replacement for the current batch's discarded River job.
func (s *Module) CountErasureRecovery(ctx context.Context, ws *ent.Scoped, id int64) error {
	return ws.SegmentErasure().UpdateOneID(id).AddRecoveries(1).Exec(ctx)
}
