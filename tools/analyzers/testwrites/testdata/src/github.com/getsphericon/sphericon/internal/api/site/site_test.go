package site_test

import (
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// A test of the handler exercises its API: an operation that writes is the operation under test.
func TestOwnAPI(t *testing.T) {
	c := &siteapi.Client{}
	_ = c.SiteTagsCreate(t.Context())
	_ = c.SiteTagsList(t.Context())
}

// A helper of the handler's test that writes through its API prepares state for its callers.
func created(t *testing.T, c *siteapi.Client) {
	t.Helper()
	_ = c.SiteTagsCreate(t.Context()) // want `^rule 10: a helper of the test file writes rows through the API under test`
	_ = c.SiteTagsList(t.Context())
}
