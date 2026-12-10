package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// TelegramStartLinksIssue issues the Contact's start link on the named bot or the default one.
func (h *Handlers) TelegramStartLinksIssue(ctx context.Context, req *externalapi.IssueTelegramStartLinkInput, params externalapi.TelegramStartLinksIssueParams) (*externalapi.TelegramStartLinkResourceHeaders, error) {
	link, err := h.integrations.IssueStartLink(ctx, auth.TokenScoped(ctx), int64(params.ContactId), (*int64)(req.IntegrationId.Ptr()))
	if err != nil {
		return nil, err
	}
	resource := mapper.StartLinkToResource(link)
	return &externalapi.TelegramStartLinkResourceHeaders{Response: resource}, nil
}
