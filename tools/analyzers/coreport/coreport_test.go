package coreport_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/getsphericon/sphericon/tools/analyzers/coreport"
)

func TestCoreport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), coreport.Analyzer,
		"github.com/getsphericon/sphericon/internal/app",
		"github.com/getsphericon/sphericon/internal/domain/identity/passkeys",
		"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors",
		"github.com/getsphericon/sphericon/internal/domain/content/brandkits",
		"github.com/getsphericon/sphericon/internal/domain/orchestration/rules",
		"github.com/getsphericon/sphericon/internal/domain/orchestration/automations",
		"github.com/getsphericon/sphericon/internal/usecase/brandkitsaving")
}
