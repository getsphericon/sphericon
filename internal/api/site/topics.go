package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteTopicsList(ctx context.Context, params siteapi.SiteTopicsListParams) (*siteapi.SiteTopicsListOK, error) {
	page, err := h.Topics.List(ctx, workspaceScope(ctx), pagination.ParamsOf(params.Page, params.PageSize), inputs.TopicsListFilter(params))
	if err != nil {
		return nil, err
	}
	out := mapper.TopicsListPage(page)
	if err := h.listAutomationsOfTopics(ctx, out.Items); err != nil {
		return nil, err
	}
	return out, nil
}

// listAutomationsOfTopics fills the Automations of the Topics a read answers: what the Topic's page
// lists (ADR 0276), in one query for the page.
func (h *Handlers) listAutomationsOfTopics(ctx context.Context, items []siteapi.SiteTopicResource) error {
	ids := make([]int64, len(items))
	for i, t := range items {
		ids[i] = resources.EntityKey(t.ID)
	}
	byTopic, err := h.Automations.InTopics(ctx, workspaceScope(ctx), ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].Automations = mapper.TopicAutomations(byTopic[ids[i]])
	}
	return nil
}

func (h *Handlers) SiteTopicsCreate(ctx context.Context, req *siteapi.CreateTopicInput, _ siteapi.SiteTopicsCreateParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.Topics.Create(ctx, workspaceScope(ctx), inputs.TopicCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(t)), nil
}

func (h *Handlers) SiteTopicsGet(ctx context.Context, params siteapi.SiteTopicsGetParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.Topics.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	out := []siteapi.SiteTopicResource{mapper.TopicToResource(t)}
	if err := h.listAutomationsOfTopics(ctx, out); err != nil {
		return nil, err
	}
	return &out[0], nil
}

func (h *Handlers) SiteTopicsUpdate(ctx context.Context, req *siteapi.SiteUpdateTopicInput, params siteapi.SiteTopicsUpdateParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.Topics.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), inputs.TopicUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(t)), nil
}

// SiteTopicsArchive archives a topic (ADR 0276): it takes no new sender and leaves the Preference
// page, and its opt-outs go on stopping messages.
func (h *Handlers) SiteTopicsArchive(ctx context.Context, params siteapi.SiteTopicsArchiveParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.TopicArchiving.Archive(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(t)), nil
}

// SiteTopicsUnarchive restores an archived topic to the list; a name taken since refuses it with 409.
func (h *Handlers) SiteTopicsUnarchive(ctx context.Context, params siteapi.SiteTopicsUnarchiveParams) (*siteapi.SiteTopicResource, error) {
	t, err := h.Topics.Unarchive(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicToResource(t)), nil
}
