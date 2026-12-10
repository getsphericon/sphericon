// Package sphericon creates clients for the Sphericon external API.
package sphericon

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/sdks/go/generated"
)

type workspaceToken string

func (token workspaceToken) BearerAuth(context.Context, generated.OperationName) (generated.BearerAuth, error) {
	return generated.BearerAuth{Token: string(token)}, nil
}

// versioned sends the Sphericon-Version header on every request.
type versioned struct{ next http.RoundTripper }

func (v versioned) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	// The API version this SDK was generated against, the contract's latest.
	versions := generated.ApiVersion("").AllValues()
	req.Header.Set("Sphericon-Version", string(versions[len(versions)-1]))
	return v.next.RoundTrip(req)
}

// NewClient connects to the external API at baseURL (including /api) with a workspace token. Every
// request names the API version the SDK was generated against in Sphericon-Version; an option
// that sets its own HTTP client (generated.WithClient) takes that over.
func NewClient(baseURL, token string, options ...generated.ClientOption) (*generated.Client, error) {
	client := &http.Client{Transport: versioned{next: http.DefaultTransport}}
	options = append([]generated.ClientOption{generated.WithClient(client)}, options...)
	return generated.NewClient(baseURL, workspaceToken(token), options...)
}
