package applink_test

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/applink"
)

// routeTree is the SPA's generated route tree, whose FileRoutesByTo lists every route a link may
// lead to.
const routeTree = "../../../src/routeTree.gen.ts"

// spaRoutes are the keys of FileRoutesByTo in the route tree.
func spaRoutes(t *testing.T) []string {
	t.Helper()
	src, err := os.ReadFile(routeTree)
	require.NoError(t, err)
	block := regexp.MustCompile(`(?s)export interface FileRoutesByTo \{(.*?)\n\}`).FindSubmatch(src)
	require.NotNil(t, block, "FileRoutesByTo is in the route tree")
	matches := regexp.MustCompile(`(?m)^\s*'([^']+)':`).FindAllSubmatch(block[1], -1)
	routes := make([]string, 0, len(matches))
	for _, m := range matches {
		routes = append(routes, string(m[1]))
	}
	require.NotEmpty(t, routes)
	return routes
}

func TestEveryPageIsARouteOfTheSPA(t *testing.T) {
	routes := spaRoutes(t)
	pages := applink.Pages()

	require.NotEmpty(t, pages)
	for _, p := range pages {
		assert.Contains(t, routes, p.Route(), "src/routes has no route %s", p.Route())
	}
}

func TestPageWithAWrongParameterCountPanics(t *testing.T) {
	assert.Panics(t, func() { applink.Invitation.Link() })
	assert.Panics(t, func() { applink.Login.Link("extra") })
}
