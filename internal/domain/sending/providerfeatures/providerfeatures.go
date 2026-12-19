// Package providerfeatures classifies capabilities offered by installed adapters.
package providerfeatures

import (
	"slices"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
)

// StoreAccount reports whether the adapter has a store capability that uses a shared account.
func StoreAccount(capabilities []integrationv1.Capability) bool {
	return slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_COMMERCE_SYNC) ||
		slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_BUSINESS_EVENTS)
}
