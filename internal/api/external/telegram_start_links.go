package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/convert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// TelegramStartLinksIssue issues the Contact's start link on the named bot or the default one.
func (h *Handlers) TelegramStartLinksIssue(ctx context.Context, req *externalapi.IssueTelegramStartLinkInput, params externalapi.TelegramStartLinksIssueParams) (*externalapi.TelegramStartLinkResourceHeaders, error) {
	link, err := h.integrations.IssueStartLink(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ContactId), convert.KeyPtr[externalapi.EntityId](req.IntegrationId))
	if err != nil {
		return nil, err
	}
	resource := mapper.StartLinkToResource(link)
	return &externalapi.TelegramStartLinkResourceHeaders{Response: resource}, nil
}
