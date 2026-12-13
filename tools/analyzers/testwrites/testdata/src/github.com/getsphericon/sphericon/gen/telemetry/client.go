// Package telemetry stands in for the generated client of an API served outside the repository.
package telemetry

import (
	"context"

	ht "github.com/ogen-go/ogen/http"
)

type Client struct{}

// TelemetryReportsSubmit is a POST to a server this repository does not hold.
func (c *Client) TelemetryReportsSubmit(ctx context.Context) error {
	return ht.NewRequest(ctx, "POST", "/reports")
}
