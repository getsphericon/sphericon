package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// ExportRemovals serves the Removals stream (ADR 0246): NDJSON rows, the next cursor in the
// X-Next-Cursor header, behind the same gate as every Export stream.
func (h *Handlers) ExportRemovals(ctx context.Context, params externalapi.ExportRemovalsParams) (*externalapi.ExportRemovalsOKHeaders, error) {
	limit := int(params.Limit.Value)
	page, err := h.Export.Removals(ctx, auth.TokenScoped(ctx), params.Cursor.Or(""), limit)
	if err != nil {
		return nil, err
	}
	return &externalapi.ExportRemovalsOKHeaders{
		XNextCursor: page.Cursor,
		Response:    externalapi.ExportRemovalsOK{Data: page.Body},
	}, nil
}
