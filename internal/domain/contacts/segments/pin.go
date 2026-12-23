package segments

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/segmentversion"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Pin is the version of a Segment a use pinned (ADR 0316): a Broadcast at Schedule, an On-site
// form's audience at Publish, an Erasure when it started.
type Pin struct{ SegmentID, Number int64 }

// PinOf is the Pin a row holds in two nillable columns, the zero Pin while either is absent.
func PinOf(segmentID, number *int64) Pin {
	if segmentID == nil || number == nil {
		return Pin{}
	}
	return Pin{SegmentID: *segmentID, Number: *number}
}

// Holding is the rows, in the order given, whose pinned version exists and has a Condition that
// satisfies holds. It reads the versions in one query.
func Holding[T any](ctx context.Context, ws *ent.Scoped, rows []T, pinOf func(T) Pin, holds func(conditiontree.Segment) bool) ([]T, error) {
	conditions, err := NewVersions().PinnedConditions(ctx, ws, lo.Uniq(lo.Map(rows, func(r T, _ int) Pin { return pinOf(r) })))
	if err != nil {
		return nil, err
	}
	return lo.Filter(rows, func(r T, _ int) bool {
		c, ok := conditions[pinOf(r)]
		return ok && holds(c)
	}), nil
}

// Versions reads the versions of Segments that uses pin. It holds nothing, so its zero value is
// ready: the readers of what a use pins build no Module, which needs the bus and the clock.
type Versions struct{}

// NewVersions is the reader; it takes no dependency.
func NewVersions() *Versions { return &Versions{} }

// PinnedConditions reads the Condition of each pinned version, in one query. A pin whose version
// does not exist is not a key of the result.
func (*Versions) PinnedConditions(ctx context.Context, ws *ent.Scoped, pins []Pin) (map[Pin]conditiontree.Segment, error) {
	out := map[Pin]conditiontree.Segment{}
	if len(pins) == 0 {
		return out, nil
	}
	asked := make([]predicate.SegmentVersion, len(pins))
	for i, p := range pins {
		asked[i] = segmentversion.And(segmentversion.SegmentID(p.SegmentID), segmentversion.Number(p.Number))
	}
	rows, err := ws.SegmentVersion().Query().Where(segmentversion.Or(asked...)).
		Select(segmentversion.FieldSegmentID, segmentversion.FieldNumber, segmentversion.FieldCondition).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read pinned segment versions: %w", err)
	}
	for _, r := range rows {
		out[Pin{r.SegmentID, r.Number}] = r.Condition
	}
	return out, nil
}

// ConditionOf is the Condition of the version of a Segment a use reads: the pinned one, or the
// Segment's latest while version is nil (a draft follows it), archived or not. A Segment the
// Workspace has none of is ErrNotFound and a number it has no version of ErrVersionNotFound.
func (*Versions) ConditionOf(ctx context.Context, ws *ent.Scoped, id int64, version *int64) (conditiontree.Segment, error) {
	if version == nil {
		seg, err := ws.Segment().QueryWithArchived().Where(segment.ID(id)).Select(segment.FieldCondition).Only(ctx)
		if err != nil {
			return conditiontree.Segment{}, db.NotFoundAs(err, ErrNotFound)
		}
		return seg.Condition, nil
	}
	v, err := ws.SegmentVersion().Query().Where(segmentversion.SegmentID(id), segmentversion.Number(*version)).
		Select(segmentversion.FieldCondition).Only(ctx)
	if ent.IsNotFound(err) {
		if err := exists(ctx, ws, id); err != nil {
			return conditiontree.Segment{}, err
		}
		return conditiontree.Segment{}, ErrVersionNotFound
	}
	if err != nil {
		return conditiontree.Segment{}, fmt.Errorf("read segment version: %w", err)
	}
	return v.Condition, nil
}

// Ref is a Segment as a use names it (ADR 0316): its id, its current name, when it was archived
// and the number of its latest version, read live, so a rename or a new version shows at once.
type Ref struct {
	ID         int64
	Name       string
	ArchivedAt *time.Time
	Version    int64
}

// SelectRef narrows a Segment query to the columns of a Ref.
func SelectRef(q *ent.SegmentQuery) {
	q.Select(segment.FieldID, segment.FieldName, segment.FieldArchivedAt, segment.FieldVersion)
}

// RefOf is the Ref of a Segment row read with SelectRef's columns at least.
func RefOf(seg *ent.Segment) Ref {
	return Ref{ID: seg.ID, Name: seg.Name, ArchivedAt: seg.ArchivedAt, Version: seg.Version}
}
