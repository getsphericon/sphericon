package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) TopicsList(ctx context.Context, params externalapi.TopicsListParams) (externalapi.TopicsListRes, error) {
	page, err := h.Topics.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.TopicsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.TopicPage(page), nil
}

func (h *Handlers) TopicsCreate(ctx context.Context, req *externalapi.CreateTopicInput, _ externalapi.TopicsCreateParams) (externalapi.TopicsCreateRes, error) {
	t, err := h.Topics.Create(ctx, auth.TokenScoped(ctx), inputs.TopicCreate(req))
	if err != nil {
		return nil, err
	}
	return answered(mapper.TopicCreated(t))
}

func (h *Handlers) TopicsGet(ctx context.Context, params externalapi.TopicsGetParams) (externalapi.TopicsGetRes, error) {
	t, err := h.Topics.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TopicID))
	if err != nil {
		return nil, err
	}
	return answered(mapper.TopicETagged(t))
}

func (h *Handlers) TopicsUpdate(ctx context.Context, req *externalapi.UpdateTopicInput, params externalapi.TopicsUpdateParams) (externalapi.TopicsUpdateRes, error) {
	in, err := inputs.TopicUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	t, err := h.Topics.Update(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TopicID), in)
	if err != nil {
		return nil, err
	}
	return answered(mapper.TopicETagged(t))
}

// TopicsArchive archives a topic (ADR 0276).
func (h *Handlers) TopicsArchive(ctx context.Context, params externalapi.TopicsArchiveParams) (externalapi.TopicsArchiveRes, error) {
	t, err := h.TopicArchiving.Archive(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TopicID))
	if err != nil {
		return nil, err
	}
	return answered(mapper.TopicETagged(t))
}

// TopicsUnarchive restores an archived topic to the list; a name taken since refuses it with 409.
func (h *Handlers) TopicsUnarchive(ctx context.Context, params externalapi.TopicsUnarchiveParams) (externalapi.TopicsUnarchiveRes, error) {
	t, err := h.Topics.Unarchive(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TopicID))
	if err != nil {
		return nil, err
	}
	return answered(mapper.TopicETagged(t))
}
