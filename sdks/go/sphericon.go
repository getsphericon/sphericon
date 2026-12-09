// Package sphericon creates clients for the Sphericon external API.
package sphericon

import (
	"context"

	"github.com/getsphericon/sphericon/sdks/go/generated"
)

type workspaceToken string

func (token workspaceToken) BearerAuth(context.Context, generated.OperationName) (generated.BearerAuth, error) {
	return generated.BearerAuth{Token: string(token)}, nil
}

// NewClient connects to the external API at baseURL (including /api) with a workspace token.
func NewClient(baseURL, token string, options ...generated.ClientOption) (*generated.Client, error) {
	return generated.NewClient(baseURL, workspaceToken(token), options...)
}
