package coupling_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/txtar"

	"github.com/getsphericon/sphericon/tools/analyzers/coupling"
)

const (
	connections    = coupling.Module("internal/domain/sending/connections")
	integrations   = coupling.Module("internal/domain/sending/integrations")
	providerlimit  = coupling.Module("internal/domain/sending/providerlimit")
	interpretation = coupling.Module("internal/domain/sending/callbackinterpretation")
)

// owners is the ownership map of the repository in testdata/repo.txtar.
var owners = map[string]string{"Connection": string(connections), "Integration": string(integrations)}

func TestModuleOf(t *testing.T) {
	for dir, want := range map[string]coupling.Module{
		"internal/domain/sending/connections":                      connections,
		"internal/domain/sending/connections/connectionsunchecked": connections,
		"internal/domain/sending/stateless/sendpolicy":             "internal/domain/sending/stateless/sendpolicy",
		"internal/usecase/tagdeletion":                             "internal/usecase/tagdeletion",
		"ee/domain/insights/usages":                                "ee/domain/insights/usages",
		"internal/domain/sending":                                  "",
		"internal/infra/events":                                    "",
	} {
		assert.Equal(t, want, coupling.ModuleOf(dir), dir)
	}
}

// TestHiddenCycles reads a repository where integrations imports connections, which imports
// providerlimit: each reads a table from above, by a query, a predicate or an edge. Its reads down
// the imports, the fields of a row, the writes and the generated files are no cycle.
func TestHiddenCycles(t *testing.T) {
	code, err := coupling.Load(t.Context(), repository(t), "./internal/domain/...")
	require.NoError(t, err)

	assert.Equal(t, []coupling.Cycle{
		{
			Owner: connections, Reader: providerlimit, Direct: true, Entities: []string{"Connection"},
			Places: []string{"internal/domain/sending/providerlimit/providerlimit.go:9", "internal/domain/sending/providerlimit/providerlimit.go:10"},
		},
		{
			Owner: integrations, Reader: connections, Direct: true, Entities: []string{"Integration"},
			Places: []string{"internal/domain/sending/connections/connections.go:14"},
		},
		{
			Owner: integrations, Reader: providerlimit, Entities: []string{"Integration"},
			Places: []string{"internal/domain/sending/providerlimit/providerlimit.go:10"},
		},
	}, coupling.HiddenCycles(code, owners))
}

func TestLoadFailsOnCodeThatDoesNotCompile(t *testing.T) {
	root := repository(t)
	require.NoError(t, os.WriteFile(filepath.Join(root, string(connections), "broken.go"), []byte("package connections\n\nvar x = missing\n"), 0o600))

	_, err := coupling.Load(t.Context(), root, "./internal/domain/...")

	require.ErrorContains(t, err, "missing")
}

func TestChangedTogether(t *testing.T) {
	code, err := coupling.Load(t.Context(), repository(t), "./internal/domain/...")
	require.NoError(t, err)
	both := "commit:a\n\ninternal/domain/sending/connections/connections.go\ninternal/domain/sending/integrations/integrations.go\n"
	// Neither a test, nor a generated file, nor a module that is gone counts as a change.
	alone := "commit:b\n\ninternal/domain/sending/connections/connections.go\ninternal/domain/sending/integrations/integrations_test.go\n" +
		"internal/domain/sending/providerlimit/row_gen.go\ninternal/domain/sending/gone/gone.go\n"

	assert.Empty(t, coupling.ChangedTogether(both+both+both, code), "three shared commits are chance")
	assert.Equal(t, []coupling.Pair{{A: connections, B: integrations, Together: 4, Rarer: 4}},
		coupling.ChangedTogether(both+both+both+both+alone, code))
}

func TestReadRefusesAnUnknownContext(t *testing.T) {
	_, err := coupling.Read(t.Context(), t.TempDir(), "billing", "1 month ago")

	require.ErrorContains(t, err, `unknown context "billing"`)
}

func TestReportText(t *testing.T) {
	report := coupling.Report{
		Since: "2026-11-08",
		Cycles: []coupling.Cycle{{
			Owner: interpretation, Reader: connections, Direct: true, Entities: []string{"BusinessEventDelivery"}, Places: []string{"order.go:7"},
		}},
		Pairs: []coupling.Pair{{A: interpretation, B: connections, Together: 14, Rarer: 23}},
	}

	assert.Equal(t, `Hidden cycles: 1

internal/domain/sending/callbackinterpretation imports internal/domain/sending/connections, which reads its BusinessEventDelivery
  order.go:7

Changed together since 2026-11-08: the commits of both, of those of the one that changed less

 14 of 23   internal/domain/sending/callbackinterpretation  internal/domain/sending/connections
`, report.String())
}

// repository writes the repository of testdata/repo.txtar to a directory of the test.
func repository(t *testing.T) string {
	t.Helper()
	archive, err := txtar.ParseFile("testdata/repo.txtar")
	require.NoError(t, err)
	root := t.TempDir()
	for _, f := range archive.Files {
		path := filepath.Join(root, f.Name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, f.Data, 0o600))
	}
	return root
}
