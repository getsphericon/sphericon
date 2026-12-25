package providercatalog

import (
	"context"
	"errors"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

func (m *Module) SetTopicSubscription(ctx context.Context, request *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	executor, ok := m.executor.(providerexec.TopicSubscriber)
	if !ok {
		return nil, ErrSetupUnsupported
	}
	result, err := executor.SetTopicSubscription(ctx, request)
	if _, held := providerexecutor.Postponed(err); held {
		return nil, errors.Join(errCatalogUnavailable, err)
	}
	if err != nil || result == nil {
		return nil, errCatalogUnavailable
	}
	return result, nil
}
