package providerexecutor

import (
	"context"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
)

// OperatorAccount calls the executor of the operator's own account, which no route or catalog of the
// Router chooses. A series of failures pauses its calls, and one no copy of the executor took is held
// back (ADR 0351). It is one account of one Provider, so it is held to no share: a burst of mail may
// take every worker while the service answers.
type OperatorAccount struct {
	executor EmailExecutor
	guard    guard
}

// EmailExecutor sends through a Provider's account and checks it.
type EmailExecutor interface {
	providerexec.EmailExecutor
	providerexec.ConnectionChecker
}

func NewOperatorAccount(executor EmailExecutor, now func() time.Time) *OperatorAccount {
	return &OperatorAccount{executor: executor, guard: newGuard(now, 100, maxRequestsPerProvider)}
}

func (a *OperatorAccount) SendEmail(ctx context.Context, request *integrationv1.SendEmailRequest) (*integrationv1.SendEmailResponse, error) {
	return execute(ctx, &a.guard, sending(request.GetProviderId(), request.GetCredentials()), a.executor.SendEmail, request)
}

func (a *OperatorAccount) CheckConnection(ctx context.Context, request *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	return execute(ctx, &a.guard, checking(request), a.executor.CheckConnection, request)
}
