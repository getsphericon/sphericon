package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/convert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteTelegramListBindings lists the Telegram chats a Contact is reached through.
func (h *Handlers) SiteTelegramListBindings(ctx context.Context, params siteapi.SiteTelegramListBindingsParams) ([]siteapi.SiteBindingResource, error) {
	chats, err := h.Integrations.ChatsForContact(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactID))
	if err != nil {
		return nil, err
	}
	return mapper.BindingsToResources(chats), nil
}

// SiteTelegramCreateStartLink issues the Contact's start link on the named bot or the default one.
func (h *Handlers) SiteTelegramCreateStartLink(ctx context.Context, req *siteapi.IssueTelegramStartLinkInput, params siteapi.SiteTelegramCreateStartLinkParams) (*siteapi.TelegramStartLinkResource, error) {
	link, err := h.Integrations.IssueStartLink(ctx, workspaceScope(ctx), resources.EntityKey(params.ContactID), convert.KeyPtr[siteapi.EntityID](req.IntegrationID))
	if err != nil {
		return nil, err
	}
	return new(mapper.StartLinkToResource(link)), nil
}
