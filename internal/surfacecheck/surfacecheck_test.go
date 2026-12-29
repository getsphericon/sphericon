package surfacecheck_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/surfacecheck"
)

func TestOnlyTheIntakeRecordReadsAnotherSurfacesContract(t *testing.T) {
	source := func(imported string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("package p\n\nimport _ \"github.com/getsphericon/sphericon/" + imported + "\"\n")}
	}
	repo := fstest.MapFS{
		"internal/api/intakerecord/contract.go": source("gen/collect"),
		"internal/api/intakerecord/driver.go":   source("internal/api/collect"),
		"internal/api/external/contract.go":     source("gen/collect"),
		"internal/mcpserver/server.go":          source("gen/external"),
	}

	found, err := surfacecheck.Dependencies(repo)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"internal/api/external/contract.go -> gen/collect",
		"internal/api/intakerecord/driver.go -> internal/api/collect",
	}, found)
}
