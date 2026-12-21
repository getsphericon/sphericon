package providercatalog

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
)

func (m *Module) SetTopicSubscription(ctx context.Context, request *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	executor, ok := m.executor.(providerexec.TopicSubscriber)
	if !ok {
		return nil, ErrSetupUnsupported
	}
	result, err := executor.SetTopicSubscription(ctx, request)
	if err != nil || result == nil {
		return nil, errCatalogUnavailable
	}
	return result, nil
}
