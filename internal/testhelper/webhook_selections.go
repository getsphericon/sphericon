package testhelper

import (
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteSystemWebhook selects a system action on /site.
func SiteSystemWebhook(action siteapi.SystemEventAction) siteapi.WebhookEventSelectionInput {
	return siteapi.WebhookEventSelectionInput{OneOf: siteapi.NewSystemWebhookSelectionInputWebhookEventSelectionInputSum(siteapi.SystemWebhookSelectionInput{
		Kind: siteapi.SystemWebhookSelectionInputKindSystem, Action: action,
	})}
}

// SiteOperationalWebhook selects a operational action on /site.
func SiteOperationalWebhook(action siteapi.WebhookOperationalAction) siteapi.WebhookEventSelectionInput {
	return siteapi.WebhookEventSelectionInput{OneOf: siteapi.NewOperationalWebhookSelectionInputWebhookEventSelectionInputSum(siteapi.OperationalWebhookSelectionInput{
		Kind: siteapi.OperationalWebhookSelectionInputKindOperational, Action: action,
	})}
}

// SiteCustomerWebhook selects a customer action on /site.
func SiteCustomerWebhook(action string) siteapi.WebhookEventSelectionInput {
	return siteapi.WebhookEventSelectionInput{OneOf: siteapi.NewCustomerWebhookSelectionInputWebhookEventSelectionInputSum(siteapi.CustomerWebhookSelectionInput{
		Kind: siteapi.CustomerWebhookSelectionInputKindCustomer, Action: action,
	})}
}

// ExternalSystemWebhook selects a system action on /api.
func ExternalSystemWebhook(action externalapi.SystemEventAction) externalapi.WebhookEventSelectionInput {
	return externalapi.WebhookEventSelectionInput{OneOf: externalapi.NewSystemWebhookSelectionInputWebhookEventSelectionInputSum(externalapi.SystemWebhookSelectionInput{
		Kind: externalapi.SystemWebhookSelectionInputKindSystem, Action: action,
	})}
}

// ExternalOperationalWebhook selects a operational action on /api.
func ExternalOperationalWebhook(action externalapi.WebhookOperationalAction) externalapi.WebhookEventSelectionInput {
	return externalapi.WebhookEventSelectionInput{OneOf: externalapi.NewOperationalWebhookSelectionInputWebhookEventSelectionInputSum(externalapi.OperationalWebhookSelectionInput{
		Kind: externalapi.OperationalWebhookSelectionInputKindOperational, Action: action,
	})}
}

// ExternalCustomerWebhook selects a customer action on /api.
func ExternalCustomerWebhook(action string) externalapi.WebhookEventSelectionInput {
	return externalapi.WebhookEventSelectionInput{OneOf: externalapi.NewCustomerWebhookSelectionInputWebhookEventSelectionInputSum(externalapi.CustomerWebhookSelectionInput{
		Kind: externalapi.CustomerWebhookSelectionInputKindCustomer, Action: action,
	})}
}
