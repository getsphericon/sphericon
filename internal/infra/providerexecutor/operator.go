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
	email   providerexec.EmailExecutor
	checker providerexec.ConnectionChecker
	guard   guard
}

// NewOperatorAccount is over the executor that sends, and the one that checks the account, nil
// where the executor checks none.
func NewOperatorAccount(email providerexec.EmailExecutor, checker providerexec.ConnectionChecker, now func() time.Time) *OperatorAccount {
	return &OperatorAccount{email: email, checker: checker, guard: newGuard(now, 100, maxRequestsPerProvider)}
}

func (a *OperatorAccount) SendEmail(ctx context.Context, request *integrationv1.SendEmailRequest) (*integrationv1.SendEmailResponse, error) {
	return sendEmail(ctx, &a.guard, a.email, request)
}

func (a *OperatorAccount) CheckConnection(ctx context.Context, request *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if a.checker == nil {
		return nil, errUnavailable
	}
	return checkConnection(ctx, &a.guard, a.checker, request)
}
