// Package sphericon creates clients for the Sphericon external API.
package sphericon

import (
	"context"
	"net/http"
	"slices"

	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/getsphericon/sphericon/sdks/go/generated"
)

type workspaceToken string

func (token workspaceToken) BearerAuth(context.Context, generated.OperationName) (generated.BearerAuth, error) {
	return generated.BearerAuth{Token: string(token)}, nil
}

// BootstrapTokenAuth sends nothing: the client acts with a Workspace API token, and the first
// token's bootstrap token belongs to no Workspace yet.
func (workspaceToken) BootstrapTokenAuth(context.Context, generated.OperationName) (generated.BootstrapTokenAuth, error) {
	return generated.BootstrapTokenAuth{}, ogenerrors.ErrSkipClientSecurity
}

// nameVersion names in Sphericon-Version the API version this SDK was generated against, the
// contract's latest. The header's name is the contract's `x-version-header`; this module cannot
// import the server's constant.
func nameVersion(_ context.Context, req *http.Request) error {
	versions := generated.APIVersion("").AllValues()
	req.Header.Set("Sphericon-Version", string(versions[len(versions)-1]))
	return nil
}

// NewClient connects to the external API at baseURL (including /api) with a workspace token. The
// options are the generated client's: an HTTP client of your own (generated.WithClient), a tracer,
// a meter, request and response editors. Every request names the API version the SDK was generated
// against in Sphericon-Version, whatever the options set: its editor runs after theirs.
func NewClient(baseURL, token string, options ...generated.ClientOption) (*generated.Client, error) {
	options = append(slices.Clip(options), generated.WithRequestEditor(nameVersion))
	return generated.NewClient(baseURL, workspaceToken(token), options...)
}
