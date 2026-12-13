// Package site stands in for a generated API client: an operation's method is the request it builds.
package site

import (
	"context"

	ht "github.com/ogen-go/ogen/http"
)

type Client struct{}

// SiteTagsCreate is a POST.
func (c *Client) SiteTagsCreate(ctx context.Context) error { return c.sendSiteTagsCreate(ctx) }

func (c *Client) sendSiteTagsCreate(ctx context.Context) error {
	return ht.NewRequest(ctx, "POST", "/tags")
}

// SiteTagsList is a GET.
func (c *Client) SiteTagsList(ctx context.Context) error { return ht.NewRequest(ctx, "GET", "/tags") }
