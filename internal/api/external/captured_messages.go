package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// The Captured message operations are thin adapters over internal/domain/sending/capturedmessages,
// the module /site shares. Reading needs captured_messages:read, deleting captured_messages:write.

// CapturedMessagesList returns the Workspace's Captured messages, newest first, without content.
func (h *Handlers) CapturedMessagesList(ctx context.Context, params externalapi.CapturedMessagesListParams) (externalapi.CapturedMessagesListRes, error) {
	page, err := h.CapturedMessages.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), "")
	if err != nil {
		return nil, err
	}
	return mapper.CapturedMessagePage(page), nil
}

// CapturedMessagesGet returns one Captured message in full.
func (h *Handlers) CapturedMessagesGet(ctx context.Context, params externalapi.CapturedMessagesGetParams) (externalapi.CapturedMessagesGetRes, error) {
	row, err := h.CapturedMessages.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.CapturedMessageID))
	if err != nil {
		return nil, err
	}
	res := mapper.CapturedMessageToResource(row)
	return &res, nil
}

// CapturedMessagesDelete deletes one Captured message.
func (h *Handlers) CapturedMessagesDelete(ctx context.Context, params externalapi.CapturedMessagesDeleteParams) (externalapi.CapturedMessagesDeleteRes, error) {
	err := h.CapturedMessages.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.CapturedMessageID))
	if err != nil {
		return nil, err
	}
	return &externalapi.CapturedMessagesDeleteNoContent{}, nil
}

// CapturedMessagesDeleteAll deletes every Captured message of the Workspace: a DELETE of the
// collection.
func (h *Handlers) CapturedMessagesDeleteAll(ctx context.Context) (externalapi.CapturedMessagesDeleteAllRes, error) {
	if err := h.CapturedMessages.DeleteAll(ctx, auth.TokenScoped(ctx)); err != nil {
		return nil, err
	}
	return &externalapi.CapturedMessagesDeleteAllNoContent{}, nil
}
