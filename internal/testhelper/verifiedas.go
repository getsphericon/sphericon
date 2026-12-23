package testhelper

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
)

// VerifiedAs is a provider registry whose verified callback carries the response the test sets, as an
// adapter would read it from a service (WithProviderExecutor).
type VerifiedAs struct {
	*providerexec.Registry

	Response *integrationv1.VerifyCallbackResponse
}

// VerifyCallback answers with the test's response, whatever the request.
func (v VerifiedAs) VerifyCallback(context.Context, *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	return v.Response, nil
}
