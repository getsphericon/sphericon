package providercatalog

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
)

// SetOrderSubscription calls only the executor selected for the account's Provider.
func (m *Module) SetOrderSubscription(ctx context.Context, request *v1.OrderSubscriptionRequest) (*v1.OrderSubscriptionResponse, error) {
	executor, ok := m.executor.(providerexec.OrderSubscriber)
	if !ok {
		return nil, errSetupUnsupported
	}
	result, err := executor.SetOrderSubscription(ctx, request)
	if err != nil || result == nil {
		return nil, errCatalogUnavailable
	}
	return result, nil
}
