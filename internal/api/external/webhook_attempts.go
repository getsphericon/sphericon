package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) WebhookAttemptsList(ctx context.Context, params externalapi.WebhookAttemptsListParams) (*externalapi.WebhookAttemptPage, error) {
	var outcome *webhookendpoints.AttemptOutcome
	if filter, ok := params.Outcome.Get(); ok {
		outcome = new(webhookendpoints.AttemptOutcome(filter))
	}
	page, err := h.Webhooks.Attempts(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.WebhookID), outcome, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.WebhookAttemptPage(page), nil
}

func (h *Handlers) WebhookAttemptsGet(ctx context.Context, params externalapi.WebhookAttemptsGetParams) (*externalapi.WebhookAttemptResource, error) {
	attempt, err := h.Webhooks.Attempt(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.WebhookAttemptID))
	if err != nil {
		return nil, err
	}
	return new(mapper.WebhookAttemptToResource(attempt)), nil
}
