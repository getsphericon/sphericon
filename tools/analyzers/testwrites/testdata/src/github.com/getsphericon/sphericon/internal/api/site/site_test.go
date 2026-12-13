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
