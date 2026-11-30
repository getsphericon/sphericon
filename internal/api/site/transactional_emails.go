package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteTransactionalEmailsList returns the workspace's transactional send history
// (the Outbound messages the /api/emails surface wrote), most recent first.
func (h *Handlers) SiteTransactionalEmailsList(ctx context.Context, params siteapi.SiteTransactionalEmailsListParams) (*siteapi.SiteTransactionalEmailsListOK, error) {
	s := workspaceScope(ctx)

	filter := outboundmessages.TransactionalListFilter{
		Destination: params.Destination.Or(""),
		Status:      convert.PtrVia(params.Status, inputs.TransactionalStatus),
	}
	page, err := h.outbound.ListTransactional(ctx, s, pagination.ParamsOf(params.Page, params.PageSize), filter)
	if err != nil {
		return nil, err
	}

	return mapper.TransactionalEmailsListPage(page), nil
}
