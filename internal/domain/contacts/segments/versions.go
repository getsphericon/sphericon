package segments

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/segmentversion"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrVersionNotFound is the refusal of a version number the Segment has none of.
var ErrVersionNotFound = validation.NotFound("segments: segment version not found", i18n.ErrorsSegmentVersionNotFound)

// Versions returns one page of a Segment's versions, newest first (ADR 0316): archived Segment's
// included, since an archive does not touch its versions. An unknown Segment is ErrNotFound. The one
// list /ui and /api both read (ADR 0342).
func (s *Module) Versions(ctx context.Context, ws *scoped.Scoped, segmentID int64, p pagination.Params) (pagination.Page[*ent.SegmentVersion], error) {
	if err := exists(ctx, ws, segmentID); err != nil {
		return pagination.Page[*ent.SegmentVersion]{}, err
	}
	q := ws.SegmentVersion().Query().Where(segmentversion.SegmentID(segmentID)).
		Order(ent.Desc(segmentversion.FieldNumber))
	return pagination.List(ctx, p, q)
}

// Version returns the version of a Segment by its number. An unknown Segment is ErrNotFound and an
// unknown number ErrVersionNotFound.
func (s *Module) Version(ctx context.Context, ws *scoped.Scoped, segmentID, number int64) (*ent.SegmentVersion, error) {
	if err := exists(ctx, ws, segmentID); err != nil {
		return nil, err
	}
	v, err := ws.SegmentVersion().Query().Where(segmentversion.SegmentID(segmentID), segmentversion.Number(number)).Only(ctx)
	return v, db.NotFoundAs(err, ErrVersionNotFound)
}

// exists is ErrNotFound for a Segment the Workspace does not have, archived ones included.
func exists(ctx context.Context, ws *scoped.Scoped, id int64) error {
	_, err := ws.Segment().QueryWithArchived().Where(segment.ID(id)).OnlyID(ctx)
	return db.NotFoundAs(err, ErrNotFound)
}
