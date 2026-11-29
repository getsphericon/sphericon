package testhelper

import (
	"context"
	"testing"

	ht "github.com/ogen-go/ogen/http"
	"github.com/stretchr/testify/require"

	serviceapi "github.com/getsphericon/sphericon/gen/service"
)

const serviceBase = "http://local/service"

// ServiceClient returns a service-endpoints client presenting value as its bearer
// credential, served by the internal listener's handler (env.Internal), the only place
// the service endpoints exist. The value of a fixture credential is
// credentials.ServiceCredential.Value(fixtures.ServiceCredentialPrimaryPrefix,
// fixtures.ServiceCredentialPrimarySecret), say.
func (env *TestEnv) ServiceClient(t *testing.T, value string) *serviceapi.Client {
	t.Helper()
	require.NotNil(t, env.Internal, "the instance serves no service endpoints (no staff license)")
	return env.serviceClientOn(t, injectClient{handler: env.Internal}, value)
}

// ServiceClientOnPublicPort is ServiceClient aimed at the public server instead, where
// the service endpoints must not exist.
func (env *TestEnv) ServiceClientOnPublicPort(t *testing.T, value string) *serviceapi.Client {
	t.Helper()
	return env.serviceClientOn(t, env.Transport(nil), value)
}

func (env *TestEnv) serviceClientOn(t *testing.T, transport ht.Client, value string) *serviceapi.Client {
	t.Helper()
	c, err := serviceapi.NewClient(serviceBase, serviceBearer{value}, serviceapi.WithClient(transport))
	require.NoError(t, err)
	return c
}

type serviceBearer struct{ value string }

func (s serviceBearer) BearerAuth(context.Context, serviceapi.OperationName) (serviceapi.BearerAuth, error) {
	return serviceapi.BearerAuth{Token: s.value}, nil
}
