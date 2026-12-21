package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/usecase/topicreading"
)

func (h *Handlers) SiteTopicsList(ctx context.Context, params siteapi.SiteTopicsListParams) (*siteapi.SiteTopicsListOK, error) {
	page, err := h.TopicReading.List(ctx, workspaceScope(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.TopicsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.TopicsListPage(page), nil
}

func (h *Handlers) SiteTopicsCreate(ctx context.Context, req *siteapi.CreateTopicInput, _ siteapi.SiteTopicsCreateParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.Topics.Create(ctx, workspaceScope(ctx), inputs.TopicCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(topicreading.Listed{Topic: t})), nil
}

func (h *Handlers) SiteTopicsGet(ctx context.Context, params siteapi.SiteTopicsGetParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.TopicReading.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.TopicID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(t)), nil
}

func (h *Handlers) SiteTopicsUpdate(ctx context.Context, req *siteapi.SiteUpdateTopicInput, params siteapi.SiteTopicsUpdateParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.Topics.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.TopicID), inputs.TopicUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(topicreading.Listed{Topic: t})), nil
}

// SiteTopicsArchive archives a topic (ADR 0276): it takes no new sender and leaves the Preference
// page, and its opt-outs go on stopping messages.
func (h *Handlers) SiteTopicsArchive(ctx context.Context, params siteapi.SiteTopicsArchiveParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.TopicArchiving.Archive(ctx, workspaceScope(ctx), resources.EntityKey(params.TopicID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(topicreading.Listed{Topic: t})), nil
}

// SiteTopicsUnarchive restores an archived topic to the list; a name taken since refuses it with 409.
func (h *Handlers) SiteTopicsUnarchive(ctx context.Context, params siteapi.SiteTopicsUnarchiveParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.Topics.Unarchive(ctx, workspaceScope(ctx), resources.EntityKey(params.TopicID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(topicreading.Listed{Topic: t})), nil
}
