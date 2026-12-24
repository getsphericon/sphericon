package messaging

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Quota is what a provider reports about the customer's account: its sending limits (ADR
// 0023) and its standing (ADR 0067). A nil limit is a window the provider does not bound or does
// not tell; the zero value of the rest is an account with nothing to flag. The zero Quota is an
// answer, not an error: a Provider that tells none of it.
type Quota struct {
	PerSecond *int
	PerDay    *int
	// Enforcement is what the provider is doing about the account's sending.
	Enforcement providers.Enforcement
	// Sandbox is set while the provider delivers only to the account's verified addresses.
	Sandbox bool
}

// ErrAccountUnavailable is a provider's answer that the account cannot be used: its credentials or
// permission are refused, or the provider cannot tell. It is the account's standing, which the
// Connection's own check reports to its owners, not a failure of the application.
var ErrAccountUnavailable = errors.New("the provider answers that the account is unavailable")

// QuotaReader is implemented by a sender whose provider can report its quota (SES
// GetAccount). Providers that cannot (SMTP) do not implement it and have no
// provider ceiling.
type QuotaReader interface {
	SendQuota(ctx context.Context) (Quota, error)
}

// AsQuotaReader reports the QuotaReader behind sender, looking through the metrics
// decorator Catalog.BuildEmail wraps every sender in (a type assertion on the
// decorator alone would never see the provider's own interface).
func AsQuotaReader(sender EmailSender) (QuotaReader, bool) {
	return providerAs[QuotaReader](sender)
}
