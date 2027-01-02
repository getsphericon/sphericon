package testhelper

import (
	"github.com/samber/lo"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteAccess is the access to a Provider's account as a request of the Site API gives it: the plain
// settings and, apart, the secrets; nil for none of either.
func SiteAccess(values, secrets map[string]string) siteapi.ConnectionAuthorizationInput {
	return siteapi.ConnectionAuthorizationInput{
		Values: siteapi.NewOptConnectionSettings(values), Secrets: SiteSecrets(secrets),
	}
}

// SiteSecrets are the secrets of a Provider's fields as a request of the Site API gives them.
func SiteSecrets(secrets map[string]string) siteapi.OptProviderSecrets {
	return siteapi.NewOptProviderSecrets(lo.MapValues(secrets, func(secret, _ string) siteapi.ProviderSecret { return siteapi.ProviderSecret(secret) }))
}

// ExternalAccess is SiteAccess for the external API.
func ExternalAccess(values, secrets map[string]string) externalapi.ConnectionAuthorizationInput {
	return externalapi.ConnectionAuthorizationInput{
		Values: externalapi.NewOptConnectionSettings(values), Secrets: ExternalSecrets(secrets),
	}
}

// ExternalSecrets is SiteSecrets for the external API.
func ExternalSecrets(secrets map[string]string) externalapi.OptProviderSecrets {
	return externalapi.NewOptProviderSecrets(lo.MapValues(secrets, func(secret, _ string) externalapi.ProviderSecret { return externalapi.ProviderSecret(secret) }))
}
