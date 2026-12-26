package eetest

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	serviceBase = "http://local/service"
	staffBase   = "http://local/ui-staff"
)

// ServiceClient is a client of the service endpoints presenting value as its bearer credential,
// served by the internal listener's handler (env.Internal), the only place they exist. The value of
// a fixture credential is credentials.ServiceCredential.Value(fixtures.ServiceCredentialPrimaryPrefix,
// fixtures.ServiceCredentialPrimarySecret), say.
func ServiceClient(t *testing.T, env *testhelper.TestEnv, value string) *serviceapi.Client {
	t.Helper()
	require.NotNil(t, env.Internal, "the instance serves no service endpoints (no staff license)")
	c, err := serviceapi.NewClient(serviceBase, serviceBearer{value}, serviceapi.WithClient(env.InternalTransport()))
	require.NoError(t, err)
	return c
}

type serviceBearer struct{ value string }

func (s serviceBearer) BearerAuth(context.Context, serviceapi.OperationName) (serviceapi.BearerAuth, error) {
	return serviceapi.BearerAuth{Token: s.value}, nil
}

// StaffWithToken is a client of the Staff console's Enterprise sections carrying the given raw
// session token in the Staff member cookie.
func StaffWithToken(t *testing.T, env *testhelper.TestEnv, token string) *staffeeapi.Client {
	t.Helper()
	c, err := staffeeapi.NewClient(staffBase, staffCookie{token}, staffeeapi.WithClient(env.Transport(nil)))
	require.NoError(t, err)
	return c
}

type staffCookie struct{ token string }

func (s staffCookie) APIKeyAuth(context.Context, staffeeapi.OperationName) (staffeeapi.APIKeyAuth, error) {
	return staffeeapi.APIKeyAuth{APIKey: s.token}, nil
}

// StaffRefusal is the problem a call of the Staff console's Enterprise sections was refused with,
// checked to have come with status.
func StaffRefusal(tb testing.TB, err error, status int, msgAndArgs ...any) staffeeapi.ProblemDetails {
	tb.Helper()
	return testhelper.Refusal[staffeeapi.ProblemDetails, *staffeeapi.ProblemDetailsStatusCodeWithHeaders](tb, err, status, msgAndArgs...)
}

// ServiceRefusal is the problem a service endpoint call was refused with, checked to have come with
// status.
func ServiceRefusal(tb testing.TB, err error, status int, msgAndArgs ...any) serviceapi.ProblemDetails {
	tb.Helper()
	return testhelper.Refusal[serviceapi.ProblemDetails, *serviceapi.ProblemDetailsStatusCodeWithHeaders](tb, err, status, msgAndArgs...)
}
