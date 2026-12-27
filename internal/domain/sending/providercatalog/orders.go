package providercatalog

import (
	"context"
	"errors"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

func (m *Module) SetTopicSubscription(ctx context.Context, request *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	result, err := m.executor.SetTopicSubscription(ctx, request)
	if _, held := providerexecutor.Postponed(err); held {
		return nil, errors.Join(errCatalogUnavailable, err)
	}
	if errors.Is(err, providerexec.ErrInvalidRequest) {
		// No service calls an address without HTTPS, the address of an Instance that has none, however
		// often it is asked.
		return &v1.TopicSubscriptionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_UNSUPPORTED}}, nil
	}
	if err != nil || result == nil {
		return nil, errCatalogUnavailable
	}
	return result, nil
}
