// Package service stands in for a generated client of an Enterprise API.
package service

import (
	"context"

	ht "github.com/ogen-go/ogen/http"
)

type Client struct{}

// ServiceHoldsSet is a PUT.
func (c *Client) ServiceHoldsSet(ctx context.Context) error {
	return ht.NewRequest(ctx, "PUT", "/holds")
}
