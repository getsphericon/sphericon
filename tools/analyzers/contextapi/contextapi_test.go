package contextapi_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/getsphericon/sphericon/tools/analyzers/contextapi"
)

func TestContextapi(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), contextapi.Analyzer,
		"github.com/getsphericon/sphericon/internal/domain/sending/outbound",
		"github.com/getsphericon/sphericon/internal/domain/orchestration/sends",
		"github.com/getsphericon/sphericon/ee/domain/contacts/audit",
		"github.com/getsphericon/sphericon/internal/domain/identity/accounts",
		"github.com/getsphericon/sphericon/internal/usecase/compose")
}
