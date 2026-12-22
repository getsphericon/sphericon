package broadcasts

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
)

// The operations below are the ones a Channel's own address runs on a Broadcast (ADR 0344): each
// finds the Broadcast on its Channel first (Module.GetOn), so one of another Channel is ErrNotFound
// as one that does not exist (ADR 0210), then does what its flat counterpart does. A surface makes
// one call (ADR 0111).

// idOn is the id of the Broadcast on its Channel; ErrNotFound for another Channel's.
func (m *Module) idOn(ctx context.Context, s *ent.Scoped, on OnChannel) (int64, error) {
	b, err := m.GetOn(ctx, s, on)
	if err != nil {
		return 0, err
	}
	return b.ID, nil
}

// runOn runs op on the id of the Broadcast on its Channel; ErrNotFound for another Channel's.
func runOn[T any](ctx context.Context, m *Module, s *ent.Scoped, on OnChannel, op func(id int64) (T, error)) (T, error) {
	id, err := m.idOn(ctx, s, on)
	if err != nil {
		var none T
		return none, err
	}
	return op(id)
}

// ReviewOn is Review of the Broadcast on its Channel.
func (m *Module) ReviewOn(ctx context.Context, s *ent.Scoped, on OnChannel) (Review, error) {
	return runOn(ctx, m, s, on, func(id int64) (Review, error) { return m.Review(ctx, s, id) })
}

// ClearSegmentOn is ClearSegment of the Broadcast on its Channel.
func (m *Module) ClearSegmentOn(ctx context.Context, s *ent.Scoped, on OnChannel, revision int64) (*ent.Broadcast, error) {
	return runOn(ctx, m, s, on, func(id int64) (*ent.Broadcast, error) { return m.ClearSegment(ctx, s, id, revision) })
}

// SummaryOn is Get of the Broadcast on its Channel: its view as a list shows it.
func (v *Views) SummaryOn(ctx context.Context, s *ent.Scoped, on OnChannel) (View, error) {
	return runOn(ctx, v.m, s, on, func(id int64) (View, error) { return v.Get(ctx, s, id) })
}

// ReportOn is Report of the Broadcast on its Channel.
func (v *Views) ReportOn(ctx context.Context, s *ent.Scoped, on OnChannel) (Report, error) {
	return runOn(ctx, v.m, s, on, func(id int64) (Report, error) { return v.Report(ctx, s, id) })
}

// SetSegmentOn is SetSegment of the Broadcast on its Channel.
func (v *Views) SetSegmentOn(ctx context.Context, s *ent.Scoped, on OnChannel, in SetSegmentInput) (View, error) {
	return runOn(ctx, v.m, s, on, func(id int64) (View, error) { return v.SetSegment(ctx, s, id, in) })
}

// ArchiveOn is Archive of the Broadcast on its Channel.
func (v *Views) ArchiveOn(ctx context.Context, s *ent.Scoped, on OnChannel) (View, error) {
	return runOn(ctx, v.m, s, on, func(id int64) (View, error) { return v.Archive(ctx, s, id) })
}

// UnarchiveOn is Unarchive of the Broadcast on its Channel.
func (v *Views) UnarchiveOn(ctx context.Context, s *ent.Scoped, on OnChannel) (View, error) {
	return runOn(ctx, v.m, s, on, func(id int64) (View, error) { return v.Unarchive(ctx, s, id) })
}

// ScheduleAtOn is ScheduleAt of the Broadcast on its Channel.
func (v *Views) ScheduleAtOn(ctx context.Context, s *ent.Scoped, on OnChannel, in ScheduleInput) (View, error) {
	return runOn(ctx, v.m, s, on, func(id int64) (View, error) { return v.ScheduleAt(ctx, s, id, in) })
}

// UnscheduleOn is Unschedule of the Broadcast on its Channel.
func (v *Views) UnscheduleOn(ctx context.Context, s *ent.Scoped, on OnChannel) (View, error) {
	return runOn(ctx, v.m, s, on, func(id int64) (View, error) { return v.Unschedule(ctx, s, id) })
}

// CancelOn is Cancel of the Broadcast on its Channel.
func (v *Views) CancelOn(ctx context.Context, s *ent.Scoped, on OnChannel) (View, error) {
	return runOn(ctx, v.m, s, on, func(id int64) (View, error) { return v.Cancel(ctx, s, id) })
}
