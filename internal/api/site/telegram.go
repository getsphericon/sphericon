package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/convert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteTelegramListBindings lists the Telegram chats a Contact is reached through.
func (h *Handlers) SiteTelegramListBindings(ctx context.Context, params siteapi.SiteTelegramListBindingsParams) ([]siteapi.SiteBindingResource, error) {
	chats, err := h.Integrations.ChatsForContact(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactId))
	if err != nil {
		return nil, err
	}
	return mapper.BindingsToResources(chats), nil
}

// SiteTelegramIssueStartLink issues the Contact's start link on the named bot or the default one.
func (h *Handlers) SiteTelegramIssueStartLink(ctx context.Context, req *siteapi.IssueTelegramStartLinkInput, params siteapi.SiteTelegramIssueStartLinkParams) (*siteapi.TelegramStartLinkResource, error) {
	link, err := h.Integrations.IssueStartLink(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactId), convert.KeyPtr[siteapi.EntityId](req.IntegrationId))
	if err != nil {
		return nil, err
	}
	resource := mapper.StartLinkToResource(link)
	return &resource, nil
}
