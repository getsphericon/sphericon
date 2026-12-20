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

// HTTPClient sends a request: *http.Client is one.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

// versioned sends the Sphericon-Version header on every request of the client it wraps.
type versioned struct{ next HTTPClient }

func (v versioned) Do(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	// The API version this SDK was generated against, the contract's latest. The header's name is the
	// contract's `x-version-header`; this module cannot import the server's constant.
	versions := generated.ApiVersion("").AllValues()
	req.Header.Set("Sphericon-Version", string(versions[len(versions)-1]))
	return v.next.Do(req)
}

type settings struct {
	client  HTTPClient
	options []generated.ClientOption
}

// Option configures NewClient.
type Option func(*settings)

// WithHTTPClient sends the requests through client, which still carries Sphericon-Version: the
// SDK wraps it. generated.WithClient is not an option of NewClient, because it would replace the
// wrapper and drop the header.
func WithHTTPClient(client HTTPClient) Option {
	return func(s *settings) { s.client = client }
}

// WithGeneratedOptions passes options of the generated client (a tracer, a meter, attributes) on.
// An option that sets the HTTP client (generated.WithClient) is replaced by the one of NewClient.
func WithGeneratedOptions(options ...generated.ClientOption) Option {
	return func(s *settings) { s.options = append(s.options, options...) }
}

// NewClient connects to the external API at baseURL (including /api) with a workspace token. Every
// request names the API version the SDK was generated against in Sphericon-Version, through
// http.DefaultClient or the client WithHTTPClient gives.
func NewClient(baseURL, token string, options ...Option) (*generated.Client, error) {
	s := settings{client: http.DefaultClient}
	for _, option := range options {
		option(&s)
	}
	// Last, so that no option of the generated client replaces the wrapper.
	generatedOptions := append(s.options, generated.WithClient(versioned{next: s.client}))
	return generated.NewClient(baseURL, workspaceToken(token), generatedOptions...)
}
