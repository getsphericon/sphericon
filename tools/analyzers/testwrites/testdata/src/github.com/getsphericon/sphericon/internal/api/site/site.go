// Package site stands in for the handler that serves the site API.
package site

import siteapi "github.com/getsphericon/sphericon/gen/site"

// Handlers serve the API.
type Handlers struct{ client *siteapi.Client }
