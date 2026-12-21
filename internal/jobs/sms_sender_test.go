package jobs_test

import siteapi "github.com/getsphericon/sphericon/gen/site"

// smsSender is an SMS sender of the Provider, sending through the Connection (ADR 0319): the
// values are the fields of the Provider's SMS use schema.
func smsSender(provider string, connection siteapi.EntityID, values siteapi.SiteSenderValues) siteapi.SiteGenericConfigInput {
	return siteapi.SiteGenericConfigInput{
		ProviderID: provider, ConnectionID: siteapi.NewOptEntityID(connection),
		Channel: siteapi.IntegrationChannelSMS, Values: values,
	}
}
