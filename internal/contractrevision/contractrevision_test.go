package contractrevision_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/contractrevision"
)

func check(t *testing.T, path string) contractrevision.Report {
	t.Helper()
	doc, err := os.ReadFile(path)
	require.NoError(t, err)
	r, err := contractrevision.Check(doc)
	require.NoError(t, err)
	return r
}

// Every update of a resource with a revision requires it in its body, on every surface but /site,
// where the console's write may leave it out and the last write wins (ADR 0205).
func TestEveryUpdateOfAResourceWithARevisionRequiresIt(t *testing.T) {
	all, err := filepath.Glob("../../openapi/*.openapi.json")
	require.NoError(t, err)
	docs := slices.DeleteFunc(all, func(path string) bool {
		return filepath.Base(path) == "site.openapi.json"
	})
	require.NotEmpty(t, docs)
	for _, path := range docs {
		result := check(t, path)
		assert.Empty(t, result.Missing, path)
	}
}

// The check sees the Template update on both surfaces that have one, so it cannot pass by reading
// nothing (a resource schema it could not resolve).
func TestTheCheckExaminesTheTemplateUpdateOfEachSurface(t *testing.T) {
	site := check(t, "../../openapi/site.openapi.json")
	assert.Contains(t, site.Examined, "PUT /workspaces/{workspaceId}/templates/{id}")
	external := check(t, "../../openapi/external.openapi.json")
	assert.Contains(t, external.Examined, "PUT /templates/{id}")
}

// The check names an update whose body leaves the revision optional, and only that one.
func TestTheCheckNamesAnUpdateWhoseBodyLeavesTheRevisionOut(t *testing.T) {
	r := check(t, "testdata/missing.openapi.json")

	assert.Equal(t, []string{"PUT /kept/{id}", "PUT /things/{id}"}, r.Examined)
	assert.Equal(t, []string{"PUT /things/{id}"}, r.Missing)
}
