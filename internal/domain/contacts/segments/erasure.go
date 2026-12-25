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
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/erasureprogress"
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

// ErasurePage is a page of the Workspace's erasures of many Contacts, newest first.
func (s *Module) ErasurePage(ctx context.Context, ws *ent.Scoped, p pagination.Params) (pagination.Page[*ent.SegmentErasure], error) {
	return pagination.List(ctx, p, ws.SegmentErasure().Query().Order(segmenterasure.ByID(entsql.OrderDesc())))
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

// UnsettledErasure selects the Erasures still running or stopping.
func UnsettledErasure() predicate.SegmentErasure {
	return segmenterasure.ProgressStateIn(erasureprogress.Running, erasureprogress.Stopping)
}

// HasActiveErasure reports whether the Workspace has reserved its Erasure slot.
func (s *Module) HasActiveErasure(ctx context.Context, ws *ent.Scoped) (bool, error) {
	return ws.SegmentErasure().Query().Where(UnsettledErasure()).Exist(ctx)
}

// ErasureCapture carries the confirmed Contact IDs and the Segment they matched, nil for a selection.
type ErasureCapture struct {
	Segment      *ent.Segment
	Actor        ErasureActor
	CandidateIDs []int64
}

// CaptureErasure stores the identities from a confirmed snapshot and, for a Segment, its version current
// in the locked Workspace, which every candidate is re-checked against (ADR 0316).
func (s *Module) CaptureErasure(ctx context.Context, locked *ent.WorkspaceLocked, in ErasureCapture) (*ent.SegmentErasure, error) {
	ws := locked.Scope()
	create := ws.SegmentErasure().Create().
		SetMemberID(in.Actor.MemberID).SetUserID(in.Actor.UserID).SetActorName(ws.Actor().Name).
		SetTotal(len(in.CandidateIDs)).SetBatch(0).SetErased(0).SetKept(0).
		SetProgressState(erasureprogress.Running)
	if in.Segment != nil {
		create.SetSegmentID(in.Segment.ID).SetSegmentVersion(in.Segment.Version)
	}
	job, err := create.Save(ctx)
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
	query := ws.SegmentErasure().Query().Where(segmenterasure.ID(id))
	query.Modify(func(sel *entsql.Selector) { sel.For(entsql.LockNoKeyUpdate) })
	return query.Only(ctx)
}

// LockStoppableErasure takes the same lock for a Stop the caller asked for: an unknown id is ErrNotFound.
func (s *Module) LockStoppableErasure(ctx context.Context, ws *ent.Scoped, id int64) (*ent.SegmentErasure, error) {
	job, err := s.LockErasure(ctx, ws, id)
	return job, db.NotFoundAs(err, ErrNotFound)
}

// Erasure reads one Erasure by its id.
func (s *Module) Erasure(ctx context.Context, ws *ent.Scoped, id int64) (*ent.SegmentErasure, error) {
	job, err := ws.SegmentErasure().Query().Where(segmenterasure.ID(id)).Only(ctx)
	return job, db.NotFoundAs(err, ErrNotFound)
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
	return moveErasure(ctx, ws, job, erasureprogress.Stopped, job.Total-job.Erased)
}

// RequestErasureStop leaves the admitted batch in place and prevents admission of another.
func (s *Module) RequestErasureStop(ctx context.Context, ws *ent.Scoped, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	return moveErasure(ctx, ws, job, erasureprogress.Stopping, job.Kept)
}

// CompleteErasure records that the job processed every candidate.
func (s *Module) CompleteErasure(ctx context.Context, ws *ent.Scoped, job *ent.SegmentErasure) (*ent.SegmentErasure, error) {
	return moveErasure(ctx, ws, job, erasureprogress.Completed, job.Kept)
}

// moveErasure performs a transition and stores its counts under the state the caller read.
func moveErasure(ctx context.Context, s *ent.Scoped, job *ent.SegmentErasure, target erasureprogress.State, kept int) (*ent.SegmentErasure, error) {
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

// ActiveErasures lists every Workspace's unsettled jobs for the recovery sweep.
func (s *Module) ActiveErasures(ctx context.Context, unscoped *ent.Unscoped) ([]*ent.SegmentErasure, error) {
	return unscoped.SegmentErasure.Query().Where(UnsettledErasure()).Select(segmenterasure.FieldID, segmenterasure.FieldWorkspaceID).All(ctx)
}

// CountErasureRecovery records a replacement for the current batch's discarded River job.
func (s *Module) CountErasureRecovery(ctx context.Context, ws *ent.Scoped, id int64) error {
	return ws.SegmentErasure().UpdateOneID(id).AddRecoveries(1).Exec(ctx)
}
