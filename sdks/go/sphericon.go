// Package sphericon creates clients for the Sphericon external API.
package sphericon

import (
	"context"
	"net/http"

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

// productionURL is the contract's production server, what a client calls unless WithBaseURL names
// another instance.
const productionURL = "https://api.sphericon.app"

type settings struct {
	baseURL string
	client  []generated.ClientOption
}

// Option changes how NewClient builds a client.
type Option func(*settings)

// WithBaseURL connects to an instance you host yourself: its external API's URL, such as
// "https://crm.example.com/api".
func WithBaseURL(url string) Option {
	return func(s *settings) { s.baseURL = url }
}

// WithClientOptions passes options of the generated client: an HTTP client of your own
// (generated.WithClient), a tracer, a meter, request and response editors.
func WithClientOptions(options ...generated.ClientOption) Option {
	return func(s *settings) { s.client = append(s.client, options...) }
}

// NewClient connects to the external API with a workspace token: to https://api.sphericon.app, or to
// the instance WithBaseURL names. Every request names the API version the SDK was generated against
// in Sphericon-Version, whatever the options set: its editor runs after theirs.
func NewClient(token string, options ...Option) (*generated.Client, error) {
	s := settings{baseURL: productionURL}
	for _, option := range options {
		option(&s)
	}
	return generated.NewClient(s.baseURL, workspaceToken(token), append(s.client, generated.WithRequestEditor(nameVersion))...)
}
