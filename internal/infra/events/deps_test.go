package events_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The bus reaches no catalogue, directly or through a package it imports, so a new message, field
// name or error code leaves it and its dependents as they were (ADR 0263). easement refuses a direct
// import; this catches a transitive one (a package of the kernel that imports validation).
func TestTheBusDependsOnNoCatalogue(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "github.com/getsphericon/sphericon/internal/infra/events").Output()
	require.NoError(t, err)
	for dep := range strings.FieldsSeq(string(out)) {
		for _, catalogue := range []string{"i18n", "validation", "fieldname"} {
			require.NotEqual(t, "github.com/getsphericon/sphericon/internal/kernel/"+catalogue, dep, "the bus depends on the catalogue %s", catalogue)
		}
	}
}
