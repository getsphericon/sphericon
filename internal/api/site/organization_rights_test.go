package site_test

import (
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

func mintOrganizationToken(t *testing.T, c *siteapi.Client, name string) (*siteapi.SiteCreateOrganizationTokenResponse, error) {
	t.Helper()
	// test writes: the token is made as a person makes it: every caller asserts its outcome
	return c.SiteOrganizationTokensCreate(t.Context(), &siteapi.SiteCreateOrganizationTokenInput{
		Name: siteapi.Name(name), Scopes: []siteapi.OrganizationTokenScope{siteapi.OrganizationTokenScopeWorkspacesRead},
	}, siteapi.SiteOrganizationTokensCreateParams{OrganizationID: harborOrganization})
}
